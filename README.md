# Stellara

Astroloji mobil uygulamasi. React Native (iOS & Android) + Go backend.
Co-Star benzeri: dogum haritasi, gunluk burc, arkadaslik/uyum, push bildirimler, abonelik, 8 dil.

## Gereksinimler

| Arac | Versiyon |
|------|----------|
| Node.js | 20.x veya 22.x |
| npm | 10+ |
| Xcode | 16+ (iOS build icin) |
| CocoaPods | 1.15+ |
| Android Studio | Hedgehog+ (Android build icin) |
| Go | 1.22+ (backend icin) |
| Docker & Docker Compose | Son surum (backend servisleri icin) |

## Hizli Baslangic (Frontend)

### 1. Bagimliliklari yukle

```bash
npm install
```

### 2. iOS icin pod yukle

```bash
cd ios && pod install && cd ..
```

> **Not:** Pod install sirasinda `NitroModules` hatasi alirsan:
> ```bash
> npm install react-native-nitro-modules
> cd ios && rm -f Podfile.lock && rm -rf Pods && pod install && cd ..
> ```

### 3. iOS Simulator'de calistir

**Yol A - React Native CLI (kolay):**
```bash
# Terminal 1: Metro bundler
npx react-native start

# Terminal 2: build + calistir
npx react-native run-ios
```

**Yol B - Manuel (CLI Ruby hatasi veriyorsa):**
```bash
# Terminal 1: Metro baslat
npx react-native start

# Terminal 2: Xcode ile build
cd ios
xcodebuild -workspace astroAPP.xcworkspace \
  -scheme astroAPP \
  -configuration Debug \
  -destination 'platform=iOS Simulator,name=iPhone 17 Pro' \
  -derivedDataPath build

# Simulator'e yukle ve calistir
xcrun simctl boot "iPhone 17 Pro" 2>/dev/null
open -a Simulator
xcrun simctl install booted build/Build/Products/Debug-iphonesimulator/astroAPP.app
xcrun simctl launch booted org.reactjs.native.example.astroAPP
```

**Mevcut simulator'leri gormek icin:**
```bash
xcrun simctl list devices available
```

### 4. Android'de calistir

```bash
# Emulator'un acik oldugunu kontrol et
adb devices

# Calistir
npx react-native run-android
```

---

## Proje Yapisi

```
src/
├── app/
│   ├── navigation/          # React Navigation yapilandirmasi
│   │   ├── RootNavigator    # Auth | Onboarding | MainTabs yonlendirme
│   │   ├── AuthNavigator    # Login ekrani
│   │   ├── OnboardingNavigator # Dogum bilgileri toplama (3 adim)
│   │   ├── MainTabNavigator # 4 ana tab
│   │   ├── DashboardNavigator # Sky tab + HouseDetail
│   │   ├── SyncLabNavigator   # Sync Lab + DeepSync
│   │   ├── NotificationsNavigator # Whispers + ChaosWhisper
│   │   └── SettingsNavigator  # Ayarlar alt ekranlari
│   └── providers/
│       └── SubscriptionProvider # Premium durum yonetimi
│
├── features/
│   ├── auth/                # Google/Apple giris
│   │   ├── screens/LoginScreen
│   │   ├── hooks/useAuth    # useMutation hooks (Google, Apple, logout, delete)
│   │   └── services/authApi # API cagrilari
│   │
│   ├── onboarding/          # Dogum bilgileri toplama
│   │   ├── screens/         # BirthDate, BirthTime, BirthLocation
│   │   └── components/DateWheel # Custom scroll picker
│   │
│   ├── dashboard/           # Ana sayfa
│   │   ├── screens/DashboardScreen # ScrollView: burc + harita + evler + transitler
│   │   └── components/
│   │       ├── ChartWheel   # SVG dogum haritasi cemberi (zodiac + gezegenler + evler)
│   │       ├── HouseCard    # Ev karti (numara + burc + baslik)
│   │       └── TransitCard  # Transit alert karti (gezegen + aspekt)
│   │
│   ├── synclab/             # Arkadas sistemi
│   │   ├── screens/SyncLabScreen
│   │   └── components/
│   │       ├── QRCodeModal  # QR kod olustur/paylas + kod girisi
│   │       ├── FriendRequestCard # Bekleyen istek karti
│   │       └── MoodIndicator # 8 ruh hali gostergesi
│   │
│   ├── compatibility/       # Uyum analizi
│   │   ├── screens/DeepSyncScreen
│   │   └── components/
│   │       ├── RadarChart   # 4 boyutlu uyum grafigi (SVG)
│   │       └── SynastryWheel # Cift halka sinastri cemberi (SVG)
│   │
│   ├── notifications/       # Bildirimler
│   │   └── screens/
│   │       ├── NotificationsScreen # Bildirim listesi + Chaos Mode butonu
│   │       └── ChaosWhisperScreen  # Premium roast burc yorumu (karanlik tema)
│   │
│   └── settings/            # Ayarlar
│       ├── screens/         # Settings, Subscription, Language, NotificationPrefs
│       └── hooks/useSubscription # IAP hook'lari (stub)
│
├── shared/
│   ├── components/          # Button, Screen, PremiumGate
│   ├── services/
│   │   ├── api.ts           # Axios instance + interceptor'lar (token refresh queue)
│   │   ├── analytics.ts     # Event batching (10 event / 30s flush)
│   │   ├── places.ts        # Google Places autocomplete + debounce hook
│   │   ├── pushNotifications.ts # FCM kayit (mock)
│   │   └── storage.ts       # MMKV sifrelenmis depolama
│   └── utils/zodiac.ts      # 12 burc verisi (sembol, renk, element, isim)
│
├── store/                   # Zustand state management
│   ├── authStore.ts         # Kullanici + token + onboarding durumu
│   ├── chartStore.ts        # Dogum haritasi + onboarding gecici verileri
│   ├── friendStore.ts       # Arkadas listesi + istekler
│   └── notificationStore.ts # Bildirimler + okunmamis sayac
│
├── theme/                   # Tasarim sistemi
│   ├── colors.ts            # Off-white + Navy + Purple
│   ├── typography.ts        # Space Grotesk + Inter
│   └── spacing.ts           # 4px bazli spacing sistemi
│
└── i18n/                    # Coklu dil
    ├── index.ts             # i18next yapilandirmasi
    └── locales/             # 8 dil cevirisi
        ├── tr/common.json
        ├── en/common.json
        ├── es/common.json
        ├── de/common.json
        ├── fr/common.json
        ├── it/common.json
        ├── ar/common.json   # RTL
        └── fa/common.json   # RTL
```

## Navigation Akisi

```
RootNavigator
├── Auth Stack              (giris yapmamis kullanici)
│   └── LoginScreen
├── Onboarding Stack        (giris yapmis, dogum haritasi yok)
│   ├── BirthDateScreen     (1/3)
│   ├── BirthTimeScreen     (2/3)
│   └── BirthLocationScreen (3/3 - Google Places autocomplete)
└── Main Tabs               (tam erisim)
    ├── Sky (Dashboard)
    │   ├── DashboardHome   (gunluk burc + harita + evler + transitler)
    │   └── HouseDetail     (ev detayi, premium gate)
    ├── Sync Lab
    │   ├── SyncLabHome     (arkadas listesi + QR kod)
    │   └── DeepSync        (uyum analizi: radar + sinastri)
    ├── Whispers
    │   ├── NotificationsHome (bildirim listesi)
    │   └── ChaosWhisper    (premium: acimasiz burc yorumu)
    └── Settings
        ├── SettingsHome
        ├── Subscription    (premium plans)
        ├── LanguageSelect  (8 dil)
        └── NotificationPrefs (4 kategori toggle)
```

## Tema

| Oge | Deger |
|-----|-------|
| Arka plan | `#F5F5F7` (off-white) |
| Yuzey | `#FFFFFF` |
| Birincil | `#1A237E` (lacivert) |
| Ikincil | `#4A148C` (mor) |
| Accent | `#7C4DFF` |
| Baslik fontu | Space Grotesk |
| Metin fontu | Inter |

## Desteklenen Diller

| Kod | Dil | RTL |
|-----|-----|-----|
| `tr` | Turkce | Hayir |
| `en` | English | Hayir |
| `es` | Espanol | Hayir |
| `de` | Deutsch | Hayir |
| `fr` | Francais | Hayir |
| `it` | Italiano | Hayir |
| `ar` | العربية | Evet |
| `fa` | فارسی | Evet |

## Henuz Kurulmamis Native Paketler

Kodda referans ediliyor ama native SDK kurulumu gerekiyor:

| Paket | Amac | On Kosul |
|-------|------|----------|
| `@react-native-google-signin/google-signin` | Google giris | Google Cloud Console OAuth client |
| `@invertase/react-native-apple-authentication` | Apple giris | Apple Developer hesabi |
| `@react-native-firebase/messaging` | Push bildirimler | Firebase projesi + GoogleService-Info.plist |
| `react-native-iap` | Uygulama ici satin alma | App Store Connect + Play Console urun tanimlar |
| `react-native-camera-kit` | QR kod tarayici | Kamera izni (Info.plist) |

> Simdilik bu ozellikler mock/placeholder ile calisiyor.

## Fontlar (Opsiyonel)

Space Grotesk ve Inter fontlarini indirip `src/assets/fonts/` klasorune koy:

```bash
# Google Fonts'tan indir:
# https://fonts.google.com/specimen/Space+Grotesk
# https://fonts.google.com/specimen/Inter
cp *.ttf src/assets/fonts/
npx react-native-asset
```

## Backend

Backend dokumantasyonu: **[backend/README.md](backend/README.md)**

## Ortam Degiskenleri

Google Places API anahtarini ayarlamak icin:
`src/shared/services/places.ts` icindeki `PLACES_API_KEY` sabitini degistir.

## Sorun Giderme

```bash
# Pod temizle + yeniden yukle
cd ios && rm -f Podfile.lock && rm -rf Pods && pod install && cd ..

# Metro cache temizle
npx react-native start --reset-cache

# iOS build temizle
cd ios && rm -rf build && cd ..

# Android build temizle
cd android && ./gradlew clean && cd ..

# TypeScript kontrol
npx tsc --noEmit

# Simulator screenshot
xcrun simctl io booted screenshot ~/Desktop/screenshot.png
```
