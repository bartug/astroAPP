package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/stellara/backend/internal/adapter/external/ai"
	"github.com/stellara/backend/internal/adapter/external/ephemeris"
	kafkalib "github.com/stellara/backend/internal/adapter/external/kafka"
	"github.com/stellara/backend/internal/adapter/external/push"
	"github.com/stellara/backend/internal/adapter/repository/pgstore"
	"github.com/stellara/backend/internal/adapter/repository/rediscache"
	"github.com/stellara/backend/internal/config"
	"github.com/stellara/backend/internal/domain"
	"github.com/stellara/backend/pkg/i18n"
)

// deps holds all shared dependencies for workers and cron jobs.
type deps struct {
	pool       *pgxpool.Pool
	rdb        *redis.Client
	producer   *kafkalib.Producer
	aiClient   *ai.Client
	pushSender push.Sender
	ephem      *ephemeris.SwissEphemeris
	userRepo   *pgstore.UserRepository
	chartRepo  *pgstore.ChartRepository
	friendRepo *pgstore.FriendshipRepository
	subRepo    *pgstore.SubscriptionRepository
	notifRepo  *pgstore.NotificationRepository
	horoRepo   *pgstore.HoroscopeRepository
	cache      *rediscache.CacheRepository
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---- PostgreSQL ----
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, cfg.DB.SSLMode)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("failed to ping postgres", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to postgres")

	// ---- Redis ----
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Error("failed to ping redis", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to redis")

	// ---- i18n ----
	if err := i18n.Init("en"); err != nil {
		slog.Error("failed to init i18n", "error", err)
		os.Exit(1)
	}

	// ---- Repositories ----
	userRepo := pgstore.NewUserRepository(pool)
	chartRepo := pgstore.NewChartRepository(pool)
	friendRepo := pgstore.NewFriendshipRepository(pool)
	subRepo := pgstore.NewSubscriptionRepository(pool)
	notifRepo := pgstore.NewNotificationRepository(pool)
	horoRepo := pgstore.NewHoroscopeRepository(pool)
	cache := rediscache.NewCacheRepository(rdb)

	// ---- External services ----
	producer := kafkalib.NewProducer(cfg.Kafka.Brokers)
	defer producer.Close()

	aiClient := ai.NewClient(ai.Provider(cfg.AI.Provider), cfg.AI.APIKey, cfg.AI.Model)

	pushSender, err := push.NewFCMSender(cfg.Push.FCMCredentialsPath)
	if err != nil {
		slog.Error("failed to init FCM sender", "error", err)
		os.Exit(1)
	}

	ephem := ephemeris.New(cfg.Ephem.DataPath)
	defer ephem.Close()

	d := &deps{
		pool:       pool,
		rdb:        rdb,
		producer:   producer,
		aiClient:   aiClient,
		pushSender: pushSender,
		ephem:      ephem,
		userRepo:   userRepo,
		chartRepo:  chartRepo,
		friendRepo: friendRepo,
		subRepo:    subRepo,
		notifRepo:  notifRepo,
		horoRepo:   horoRepo,
		cache:      cache,
	}

	slog.Info("starting Stellara worker", "env", os.Getenv("APP_ENV"))

	var wg sync.WaitGroup

	// ---- Kafka Consumers ----

	notifTopics := []string{
		kafkalib.TopicNotifTransit,
		kafkalib.TopicNotifSocial,
		kafkalib.TopicNotifDaily,
		kafkalib.TopicNotifChaos,
	}
	for _, topic := range notifTopics {
		t := topic
		consumer := kafkalib.NewConsumer(cfg.Kafka.Brokers, t, "notification-worker", d.handleNotification)
		wg.Add(1)
		go func() {
			defer wg.Done()
			consumer.Start(ctx)
		}()
	}

	dispatchConsumer := kafkalib.NewConsumer(cfg.Kafka.Brokers, kafkalib.TopicNotifDispatch, "push-dispatcher", d.handlePushDispatch)
	wg.Add(1)
	go func() {
		defer wg.Done()
		dispatchConsumer.Start(ctx)
	}()

	compatConsumer := kafkalib.NewConsumer(cfg.Kafka.Brokers, kafkalib.TopicFriendshipEvents, "compatibility-worker", d.handleFriendshipEvent)
	wg.Add(1)
	go func() {
		defer wg.Done()
		compatConsumer.Start(ctx)
	}()

	// ---- Cron Jobs ----

	wg.Add(1)
	go func() {
		defer wg.Done()
		d.runDailyHoroscopeCron(ctx)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		d.runTransitDetectionCron(ctx)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		d.runDailyNotificationCron(ctx)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		d.runChaosModeCron(ctx)
	}()

	// ---- Graceful Shutdown ----
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigCh
	slog.Info("received shutdown signal", "signal", sig)
	cancel()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		slog.Info("all workers stopped gracefully")
	case <-time.After(30 * time.Second):
		slog.Warn("shutdown timed out, forcing exit")
	}
}

// ---------------------------------------------------------------------------
// Notification Worker
// ---------------------------------------------------------------------------

// notificationPayload is the expected shape inside kafka Event.Payload for
// notification messages arriving on transit / social / daily / chaos topics.
type notificationPayload struct {
	UserID string `json:"user_id"`
	Type   string `json:"type"`
	Sign   string `json:"sign"`
	Data   json.RawMessage `json:"data,omitempty"`
}

func (d *deps) handleNotification(ctx context.Context, event kafkalib.Event) error {
	raw, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	var p notificationPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("unmarshal notification payload: %w", err)
	}

	userID, err := uuid.Parse(p.UserID)
	if err != nil {
		return fmt.Errorf("parse user_id: %w", err)
	}

	user, err := d.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user %s: %w", userID, err)
	}

	locale := user.Locale
	if locale == "" {
		locale = "en"
	}

	titleKey := fmt.Sprintf("notification.%s.title", p.Type)
	bodyKey := fmt.Sprintf("notification.%s.body", p.Type)
	title := i18n.T(locale, titleKey)
	body := i18n.T(locale, bodyKey)

	now := time.Now()
	notif := &domain.Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      domain.NotificationType(p.Type),
		Title:     title,
		Body:      body,
		Data:      p.Data,
		IsRead:    false,
		IsPremium: p.Type == string(domain.NotifChaosMode),
		SentAt:    &now,
		CreatedAt: now,
	}

	if err := d.notifRepo.Create(ctx, notif); err != nil {
		return fmt.Errorf("save notification: %w", err)
	}

	dispatchPayload := map[string]interface{}{
		"notification_id": notif.ID.String(),
		"user_id":         userID.String(),
		"title":           title,
		"body":            body,
		"type":            p.Type,
		"data":            p.Data,
	}
	if err := d.producer.PublishNotification(ctx, kafkalib.TopicNotifDispatch, userID.String(), dispatchPayload); err != nil {
		slog.Error("failed to publish dispatch", "user_id", userID, "error", err)
	}

	slog.Info("notification enriched and dispatched",
		"user_id", userID,
		"type", p.Type,
		"locale", locale,
	)
	return nil
}

// ---------------------------------------------------------------------------
// Push Dispatcher
// ---------------------------------------------------------------------------

type dispatchPayload struct {
	NotificationID string          `json:"notification_id"`
	UserID         string          `json:"user_id"`
	Title          string          `json:"title"`
	Body           string          `json:"body"`
	Type           string          `json:"type"`
	Data           json.RawMessage `json:"data,omitempty"`
}

func (d *deps) handlePushDispatch(ctx context.Context, event kafkalib.Event) error {
	raw, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	var p dispatchPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("unmarshal dispatch payload: %w", err)
	}

	userID, err := uuid.Parse(p.UserID)
	if err != nil {
		return fmt.Errorf("parse user_id: %w", err)
	}

	tokens, err := d.notifRepo.GetPushTokens(ctx, userID)
	if err != nil {
		return fmt.Errorf("get push tokens for %s: %w", userID, err)
	}
	if len(tokens) == 0 {
		slog.Debug("no push tokens for user, skipping", "user_id", userID)
		return nil
	}

	dataMap := map[string]string{
		"type":            p.Type,
		"notification_id": p.NotificationID,
	}

	var msgs []push.PushMessage
	for _, tok := range tokens {
		msgs = append(msgs, push.PushMessage{
			Token:    tok.Token,
			Platform: tok.Platform,
			Title:    p.Title,
			Body:     p.Body,
			Data:     dataMap,
			Sound:    "default",
		})
	}

	results, err := d.pushSender.SendBatch(ctx, msgs)
	if err != nil {
		return fmt.Errorf("send push batch: %w", err)
	}

	for _, r := range results {
		if !r.Success {
			slog.Warn("push send failed", "token", r.Token[:min(10, len(r.Token))], "error", r.Error)
		}
	}

	slog.Info("push dispatched", "user_id", userID, "tokens", len(msgs), "type", p.Type)
	return nil
}

// ---------------------------------------------------------------------------
// Compatibility Worker
// ---------------------------------------------------------------------------

type friendshipEventPayload struct {
	Action      string `json:"action"`
	FriendshipID string `json:"friendship_id"`
	RequesterID  string `json:"requester_id"`
	AddresseeID  string `json:"addressee_id"`
}

func (d *deps) handleFriendshipEvent(ctx context.Context, event kafkalib.Event) error {
	raw, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	var p friendshipEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("unmarshal friendship payload: %w", err)
	}

	if p.Action != "accepted" {
		return nil
	}

	requesterID, err := uuid.Parse(p.RequesterID)
	if err != nil {
		return fmt.Errorf("parse requester_id: %w", err)
	}
	addresseeID, err := uuid.Parse(p.AddresseeID)
	if err != nil {
		return fmt.Errorf("parse addressee_id: %w", err)
	}
	friendshipID, err := uuid.Parse(p.FriendshipID)
	if err != nil {
		return fmt.Errorf("parse friendship_id: %w", err)
	}

	chart1, err := d.chartRepo.GetByUserID(ctx, requesterID)
	if err != nil {
		return fmt.Errorf("get chart for requester %s: %w", requesterID, err)
	}
	chart2, err := d.chartRepo.GetByUserID(ctx, addresseeID)
	if err != nil {
		return fmt.Errorf("get chart for addressee %s: %w", addresseeID, err)
	}

	// Convert domain chart planets to ephemeris positions for synastry.
	ephChart1 := domainChartToEphemeris(chart1)
	ephChart2 := domainChartToEphemeris(chart2)

	synastry := d.ephem.CalculateSynastry(ephChart1, ephChart2)

	aspectsJSON, _ := json.Marshal(synastry.CrossAspects)
	radarJSON, _ := json.Marshal(map[string]int{
		"physical":  synastry.PhysicalScore,
		"emotional": synastry.EmotionalScore,
		"mental":    synastry.MentalScore,
		"spiritual": synastry.SpiritualScore,
	})

	compat := &domain.CompatibilityDetails{
		ID:             uuid.New(),
		FriendshipID:   friendshipID,
		PhysicalScore:  synastry.PhysicalScore,
		EmotionalScore: synastry.EmotionalScore,
		MentalScore:    synastry.MentalScore,
		SpiritualScore: synastry.SpiritualScore,
		OverallScore:   synastry.OverallScore,
		Aspects:        aspectsJSON,
		RadarData:      radarJSON,
		CreatedAt:      time.Now(),
	}

	// Store in DB.
	if err := d.storeCompatibility(ctx, compat); err != nil {
		return fmt.Errorf("store compatibility: %w", err)
	}

	// Update friendship compatibility score.
	_, err = d.pool.Exec(ctx,
		`UPDATE friendships SET compatibility_score = $1 WHERE id = $2`,
		synastry.OverallScore, friendshipID)
	if err != nil {
		slog.Error("failed to update friendship score", "friendship_id", friendshipID, "error", err)
	}

	// Cache result.
	if err := d.cache.SetCompatibility(ctx, requesterID, addresseeID, compat); err != nil {
		slog.Warn("failed to cache compatibility", "error", err)
	}

	slog.Info("compatibility computed",
		"friendship_id", friendshipID,
		"overall_score", synastry.OverallScore,
	)
	return nil
}

func (d *deps) storeCompatibility(ctx context.Context, c *domain.CompatibilityDetails) error {
	query := `
		INSERT INTO compatibility_details
			(id, friendship_id, physical_score, emotional_score, mental_score, spiritual_score, overall_score, aspects, radar_data, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (friendship_id) DO UPDATE SET
			physical_score  = EXCLUDED.physical_score,
			emotional_score = EXCLUDED.emotional_score,
			mental_score    = EXCLUDED.mental_score,
			spiritual_score = EXCLUDED.spiritual_score,
			overall_score   = EXCLUDED.overall_score,
			aspects         = EXCLUDED.aspects,
			radar_data      = EXCLUDED.radar_data`

	_, err := d.pool.Exec(ctx, query,
		c.ID, c.FriendshipID,
		c.PhysicalScore, c.EmotionalScore, c.MentalScore, c.SpiritualScore, c.OverallScore,
		c.Aspects, c.RadarData, c.CreatedAt,
	)
	return err
}

func domainChartToEphemeris(bc *domain.BirthChart) *ephemeris.ChartResult {
	var planets []ephemeris.PlanetPosition
	for _, p := range bc.Planets {
		planets = append(planets, ephemeris.PlanetPosition{
			Planet:     p.Planet,
			Longitude:  float64(p.Sign)*30.0 + p.Degree,
			Sign:       p.Sign,
			Degree:     p.Degree,
			House:      p.House,
			Retrograde: p.Retrograde,
		})
	}

	result := &ephemeris.ChartResult{
		Planets: planets,
		SunSign: bc.SunSign,
	}
	if bc.MoonSign != nil {
		result.MoonSign = bc.MoonSign
	}
	if bc.RisingSign != nil {
		result.RisingSign = bc.RisingSign
	}
	return result
}

// ---------------------------------------------------------------------------
// Daily Horoscope Cron (03:00 UTC)
// ---------------------------------------------------------------------------

var signNames = []string{
	"aries", "taurus", "gemini", "cancer",
	"leo", "virgo", "libra", "scorpio",
	"sagittarius", "capricorn", "aquarius", "pisces",
}

var supportedLocales = []string{"en", "tr", "es", "de", "fr", "it", "ar", "fa"}

func (d *deps) runDailyHoroscopeCron(ctx context.Context) {
	slog.Info("starting daily horoscope cron (03:00 UTC)")

	for {
		now := time.Now().UTC()
		next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, time.UTC)
		if now.After(next) {
			next = next.Add(24 * time.Hour)
		}

		slog.Info("next horoscope generation", "at", next, "in", time.Until(next))

		select {
		case <-ctx.Done():
			slog.Info("daily horoscope cron stopped")
			return
		case <-time.After(time.Until(next)):
			d.generateDailyHoroscopes(ctx)
		}
	}
}

func (d *deps) generateDailyHoroscopes(ctx context.Context) {
	slog.Info("generating daily horoscopes")
	today := time.Now().UTC().Format("2006-01-02")

	tiers := []string{"free", "premium"}

	for signIdx, signName := range signNames {
		for _, tier := range tiers {
			// Generate English content first via AI.
			resp, err := d.aiClient.GenerateHoroscope(ctx, ai.GenerateRequest{
				Sign:   signName,
				Tier:   tier,
				Locale: "en",
				Type:   "daily",
			})
			if err != nil {
				slog.Error("failed to generate horoscope",
					"sign", signName, "tier", tier, "error", err)
				continue
			}

			content := domain.HoroscopeContent{Summary: resp.Content}

			// Store English version.
			h := &domain.DailyHoroscope{
				Sign:    signIdx,
				Date:    parseDate(today),
				Tier:    tier,
				Locale:  "en",
				Content: content,
			}
			if err := d.horoRepo.Create(ctx, h); err != nil {
				slog.Error("failed to store horoscope", "sign", signName, "tier", tier, "locale", "en", "error", err)
			}
			_ = d.cache.SetHoroscope(ctx, signIdx, today, tier, "en", content, 24*time.Hour)

			// Generate translated versions for non-English locales.
			for _, loc := range supportedLocales {
				if loc == "en" {
					continue
				}
				locResp, err := d.aiClient.GenerateHoroscope(ctx, ai.GenerateRequest{
					Sign:   signName,
					Tier:   tier,
					Locale: loc,
					Type:   "daily",
				})
				if err != nil {
					slog.Error("failed to generate translated horoscope",
						"sign", signName, "tier", tier, "locale", loc, "error", err)
					continue
				}

				locContent := domain.HoroscopeContent{Summary: locResp.Content}
				locH := &domain.DailyHoroscope{
					Sign:    signIdx,
					Date:    parseDate(today),
					Tier:    tier,
					Locale:  loc,
					Content: locContent,
				}
				if err := d.horoRepo.Create(ctx, locH); err != nil {
					slog.Error("failed to store translated horoscope",
						"sign", signName, "locale", loc, "error", err)
				}
				_ = d.cache.SetHoroscope(ctx, signIdx, today, tier, loc, locContent, 24*time.Hour)
			}
		}

		// Generate chaos mode content (premium only).
		chaosResp, err := d.aiClient.GenerateHoroscope(ctx, ai.GenerateRequest{
			Sign:   signName,
			Tier:   "premium",
			Locale: "en",
			Type:   "chaos",
		})
		if err != nil {
			slog.Error("failed to generate chaos horoscope", "sign", signName, "error", err)
			continue
		}

		chaosContent := domain.HoroscopeContent{Summary: chaosResp.Content}
		chaosH := &domain.DailyHoroscope{
			Sign:    signIdx,
			Date:    parseDate(today),
			Tier:    "chaos",
			Locale:  "en",
			Content: chaosContent,
		}
		if err := d.horoRepo.Create(ctx, chaosH); err != nil {
			slog.Error("failed to store chaos horoscope", "sign", signName, "error", err)
		}
		_ = d.cache.SetHoroscope(ctx, signIdx, today, "chaos", "en", chaosContent, 24*time.Hour)

		// Translated chaos content for each locale.
		for _, loc := range supportedLocales {
			if loc == "en" {
				continue
			}
			locChaos, err := d.aiClient.GenerateHoroscope(ctx, ai.GenerateRequest{
				Sign:   signName,
				Tier:   "premium",
				Locale: loc,
				Type:   "chaos",
			})
			if err != nil {
				slog.Error("failed to generate translated chaos", "sign", signName, "locale", loc, "error", err)
				continue
			}
			locChaosContent := domain.HoroscopeContent{Summary: locChaos.Content}
			locChaosH := &domain.DailyHoroscope{
				Sign:    signIdx,
				Date:    parseDate(today),
				Tier:    "chaos",
				Locale:  loc,
				Content: locChaosContent,
			}
			if err := d.horoRepo.Create(ctx, locChaosH); err != nil {
				slog.Error("failed to store translated chaos", "sign", signName, "locale", loc, "error", err)
			}
			_ = d.cache.SetHoroscope(ctx, signIdx, today, "chaos", loc, locChaosContent, 24*time.Hour)
		}
	}

	slog.Info("daily horoscope generation complete")
}

// ---------------------------------------------------------------------------
// Transit Detection Cron (every 6h)
// ---------------------------------------------------------------------------

func (d *deps) runTransitDetectionCron(ctx context.Context) {
	slog.Info("starting transit detection cron (every 6h)")
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()

	// Run immediately on start.
	d.detectTransits(ctx)

	for {
		select {
		case <-ctx.Done():
			slog.Info("transit detection cron stopped")
			return
		case <-ticker.C:
			d.detectTransits(ctx)
		}
	}
}

func (d *deps) detectTransits(ctx context.Context) {
	slog.Info("detecting active transits")

	now := time.Now().UTC()
	jd := ephemeris.DateToJulianDay(now)

	// Calculate current transit planet positions.
	var transitPlanets []ephemeris.PlanetPosition
	planetIDs := []int{
		ephemeris.SE_SUN, ephemeris.SE_MOON, ephemeris.SE_MERCURY,
		ephemeris.SE_VENUS, ephemeris.SE_MARS, ephemeris.SE_JUPITER,
		ephemeris.SE_SATURN, ephemeris.SE_URANUS, ephemeris.SE_NEPTUNE, ephemeris.SE_PLUTO,
	}

	ephChart, err := d.ephem.CalculateChart(now, &now, 0, 0)
	if err != nil {
		slog.Error("failed to calculate current positions", "error", err)
		return
	}
	transitPlanets = ephChart.Planets
	_ = planetIDs // used via CalculateChart

	// Query all users with birth charts (paginated).
	const batchSize = 500
	offset := 0

	for {
		rows, err := d.pool.Query(ctx,
			`SELECT bc.user_id, bc.planets_json
			 FROM birth_charts bc
			 JOIN users u ON u.id = bc.user_id AND u.is_active = true
			 ORDER BY bc.user_id
			 LIMIT $1 OFFSET $2`, batchSize, offset)
		if err != nil {
			slog.Error("failed to query birth charts", "error", err)
			return
		}

		count := 0
		for rows.Next() {
			count++
			var userID uuid.UUID
			var planetsJSON []byte
			if err := rows.Scan(&userID, &planetsJSON); err != nil {
				slog.Error("failed to scan chart row", "error", err)
				continue
			}

			var natalPlanets []domain.PlanetPosition
			if err := json.Unmarshal(planetsJSON, &natalPlanets); err != nil {
				slog.Error("failed to unmarshal natal planets", "user_id", userID, "error", err)
				continue
			}

			transits := findSignificantTransits(transitPlanets, natalPlanets)
			if len(transits) == 0 {
				continue
			}

			// Cache transits for this user.
			_ = d.cache.SetTransits(ctx, userID, transits)

			// Publish transit notification for the most significant one.
			best := transits[0]
			payload := map[string]interface{}{
				"user_id":        userID.String(),
				"type":           string(domain.NotifTransitAlert),
				"sign":           domain.SignName(natalPlanets[0].Sign),
				"transit_planet": best.TransitPlanet,
				"natal_planet":   best.NatalPlanet,
				"aspect_type":    best.AspectType,
				"data":           transits,
			}
			if err := d.producer.PublishNotification(ctx, kafkalib.TopicNotifTransit, userID.String(), payload); err != nil {
				slog.Error("failed to publish transit notification", "user_id", userID, "error", err)
			}
		}
		rows.Close()

		if count < batchSize {
			break
		}
		offset += batchSize
	}

	slog.Info("transit detection complete")
}

// findSignificantTransits checks current transiting planets against natal positions
// for conjunctions, oppositions, trines, and squares within defined orbs.
func findSignificantTransits(transit []ephemeris.PlanetPosition, natal []domain.PlanetPosition) []domain.Transit {
	var results []domain.Transit

	significantAspects := map[string]float64{
		"conjunction": 0,
		"opposition":  180,
		"trine":       120,
		"square":      90,
	}
	orbLimit := 3.0 // Tighter orb for transit detection

	for _, tp := range transit {
		for _, np := range natal {
			natalLong := float64(np.Sign)*30.0 + np.Degree
			diff := math.Abs(tp.Longitude - natalLong)
			if diff > 180 {
				diff = 360 - diff
			}

			for aspectName, angle := range significantAspects {
				orb := math.Abs(diff - angle)
				if orb <= orbLimit {
					results = append(results, domain.Transit{
						TransitPlanet: tp.Planet,
						NatalPlanet:   np.Planet,
						AspectType:    aspectName,
						Orb:           math.Round(orb*100) / 100,
						IsApplying:    tp.Speed > 0,
					})
				}
			}
		}
	}

	return results
}

// ---------------------------------------------------------------------------
// Daily Notification Scheduler (every hour)
// ---------------------------------------------------------------------------

func (d *deps) runDailyNotificationCron(ctx context.Context) {
	slog.Info("starting daily notification cron (every hour)")
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("daily notification cron stopped")
			return
		case <-ticker.C:
			d.scheduleDailyNotifications(ctx)
		}
	}
}

func (d *deps) scheduleDailyNotifications(ctx context.Context) {
	slog.Info("scheduling daily notifications")

	// Find users whose local time is approximately 7:00 AM.
	// We query users whose timezone offset places them in the 07:00 hour right now.
	nowUTC := time.Now().UTC()
	targetHour := 7

	// For each possible timezone offset (-12 to +14), check if the local hour equals 7.
	// The offset where localHour == 7 means: offset = 7 - utcHour (mod 24).
	neededOffset := targetHour - nowUTC.Hour()
	if neededOffset > 14 {
		neededOffset -= 24
	}
	if neededOffset < -12 {
		neededOffset += 24
	}

	// Query users whose timezone results in ~7am local time with daily_horoscope enabled.
	rows, err := d.pool.Query(ctx, `
		SELECT u.id, u.timezone, bc.sun_sign
		FROM users u
		JOIN notification_preferences np ON np.user_id = u.id
		JOIN birth_charts bc ON bc.user_id = u.id
		WHERE u.is_active = true
		  AND np.daily_horoscope = true
		  AND EXTRACT(HOUR FROM NOW() AT TIME ZONE u.timezone) BETWEEN 6.5 AND 7.5
		LIMIT 10000`)
	if err != nil {
		slog.Error("failed to query users for daily notifications", "error", err)
		return
	}
	defer rows.Close()

	published := 0
	for rows.Next() {
		var userID uuid.UUID
		var tz string
		var sunSign int
		if err := rows.Scan(&userID, &tz, &sunSign); err != nil {
			slog.Error("failed to scan daily notif row", "error", err)
			continue
		}

		payload := map[string]interface{}{
			"user_id": userID.String(),
			"type":    string(domain.NotifDailyMessage),
			"sign":    domain.SignName(sunSign),
		}
		if err := d.producer.PublishNotification(ctx, kafkalib.TopicNotifDaily, userID.String(), payload); err != nil {
			slog.Error("failed to publish daily notification", "user_id", userID, "error", err)
			continue
		}
		published++
	}

	slog.Info("daily notification scheduling complete", "published", published)
}

// ---------------------------------------------------------------------------
// Chaos Mode Scheduler (every hour)
// ---------------------------------------------------------------------------

func (d *deps) runChaosModeCron(ctx context.Context) {
	slog.Info("starting chaos mode cron (every hour)")
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("chaos mode cron stopped")
			return
		case <-ticker.C:
			d.scheduleChaosNotifications(ctx)
		}
	}
}

func (d *deps) scheduleChaosNotifications(ctx context.Context) {
	slog.Info("scheduling chaos mode notifications")

	// Query premium users with chaos_mode enabled whose local time is 10:00-22:00.
	rows, err := d.pool.Query(ctx, `
		SELECT u.id, u.timezone, bc.sun_sign
		FROM users u
		JOIN notification_preferences np ON np.user_id = u.id
		JOIN subscriptions s ON s.user_id = u.id AND s.tier = 'premium' AND s.status = 'active'
		JOIN birth_charts bc ON bc.user_id = u.id
		WHERE u.is_active = true
		  AND np.chaos_mode = true
		  AND EXTRACT(HOUR FROM NOW() AT TIME ZONE u.timezone) BETWEEN 10 AND 22
		LIMIT 10000`)
	if err != nil {
		slog.Error("failed to query chaos mode users", "error", err)
		return
	}
	defer rows.Close()

	type chaosCandidate struct {
		userID  uuid.UUID
		sunSign int
	}
	var candidates []chaosCandidate
	for rows.Next() {
		var userID uuid.UUID
		var tz string
		var sunSign int
		if err := rows.Scan(&userID, &tz, &sunSign); err != nil {
			slog.Error("failed to scan chaos candidate", "error", err)
			continue
		}
		candidates = append(candidates, chaosCandidate{userID: userID, sunSign: sunSign})
	}

	if len(candidates) == 0 {
		slog.Info("no chaos mode candidates this hour")
		return
	}

	// Randomly select ~8% of candidates (roughly 1-2 messages per day across 12 eligible hours).
	published := 0
	for _, c := range candidates {
		if rand.Float64() > 0.08 {
			continue
		}

		payload := map[string]interface{}{
			"user_id": c.userID.String(),
			"type":    string(domain.NotifChaosMode),
			"sign":    domain.SignName(c.sunSign),
		}
		if err := d.producer.PublishNotification(ctx, kafkalib.TopicNotifChaos, c.userID.String(), payload); err != nil {
			slog.Error("failed to publish chaos notification", "user_id", c.userID, "error", err)
			continue
		}
		published++
	}

	slog.Info("chaos mode scheduling complete", "candidates", len(candidates), "published", published)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func parseDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
