import React, {useState} from 'react';
import {View, Text, StyleSheet, ScrollView, TouchableOpacity, FlatList} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useNavigation} from '@react-navigation/native';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useFriendStore} from '../../../store/friendStore';
import {useFriendsList, usePendingRequests, useAcceptRequest, useRemoveFriend} from '../hooks/useFriends';
import {QRCodeModal} from '../components/QRCodeModal';
import {FriendRequestCard} from '../components/FriendRequestCard';
import {MoodIndicator} from '../components/MoodIndicator';

export const SyncLabScreen: React.FC = () => {
  const {t} = useTranslation();
  const navigation = useNavigation<any>();
  const friends = useFriendStore((s) => s.friends);
  const [qrVisible, setQrVisible] = useState(false);

  // Fetch data
  useFriendsList();
  const {data: pendingRequests} = usePendingRequests();
  const acceptRequest = useAcceptRequest();
  const removeFriend = useRemoveFriend();

  const handleAddFriend = () => {
    setQrVisible(true);
  };

  const handleFriendPress = (friendId: string) => {
    navigation.navigate('DeepSync', {friendId});
  };

  const renderFriend = ({item}: {item: typeof friends[0]}) => (
    <TouchableOpacity
      style={styles.friendCard}
      onPress={() => handleFriendPress(item.id)}
      activeOpacity={0.7}>
      <View style={styles.avatar}>
        <Text style={styles.avatarText}>
          {item.user.display_name.charAt(0).toUpperCase()}
        </Text>
      </View>
      <View style={styles.friendInfo}>
        <View style={styles.friendNameRow}>
          <Text style={styles.friendName}>{item.user.display_name}</Text>
        </View>
        <View style={styles.friendMeta}>
          {item.compatibility_score != null && (
            <View style={styles.compatBadge}>
              <Text style={styles.compatScore}>{item.compatibility_score}%</Text>
            </View>
          )}
        </View>
      </View>
      <Text style={styles.chevron}>›</Text>
    </TouchableOpacity>
  );

  return (
    <Screen>
      <View style={styles.container}>
        <View style={styles.header}>
          <Text style={styles.title}>{t('synclab.title')}</Text>
          <Button
            title={t('synclab.add_friend')}
            onPress={handleAddFriend}
            variant="outline"
            size="sm"
          />
        </View>

        {/* Pending Requests */}
        {pendingRequests && pendingRequests.length > 0 && (
          <View style={styles.pendingSection}>
            <Text style={styles.sectionLabel}>
              Pending Requests ({pendingRequests.length})
            </Text>
            {pendingRequests.map((req: any) => (
              <FriendRequestCard
                key={req.id}
                request={req}
                onAccept={(id) => acceptRequest.mutate(id)}
                onReject={(id) => removeFriend.mutate(id)}
                loading={acceptRequest.isPending}
              />
            ))}
          </View>
        )}

        {friends.length === 0 && (!pendingRequests || pendingRequests.length === 0) ? (
          <View style={styles.emptyState}>
            <Text style={styles.emptyIcon}>⚯</Text>
            <Text style={styles.emptyTitle}>{t('synclab.no_friends')}</Text>
            <Button
              title={t('synclab.scan_qr')}
              onPress={handleAddFriend}
              variant="primary"
              size="md"
              style={styles.emptyButton}
            />
          </View>
        ) : friends.length > 0 ? (
          <>
            <Text style={styles.sectionLabel}>{t('synclab.most_compatible')}</Text>
            <FlatList
              data={[...friends].sort(
                (a, b) => (b.compatibility_score || 0) - (a.compatibility_score || 0),
              )}
              renderItem={renderFriend}
              keyExtractor={(item) => item.id}
              contentContainerStyle={styles.listContent}
              showsVerticalScrollIndicator={false}
            />
          </>
        ) : null}

        {/* QR Code Modal */}
        <QRCodeModal visible={qrVisible} onClose={() => setQrVisible(false)} />
      </View>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
    paddingHorizontal: spacing.base,
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingVertical: spacing.base,
  },
  title: {
    ...typography.h1,
    color: colors.primary,
  },
  sectionLabel: {
    ...typography.label,
    color: colors.text.secondary,
    marginBottom: spacing.md,
    marginTop: spacing.sm,
  },
  listContent: {
    paddingBottom: spacing['4xl'],
  },
  friendCard: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  avatar: {
    width: 48,
    height: 48,
    borderRadius: 24,
    backgroundColor: colors.primary,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: spacing.md,
  },
  avatarText: {
    ...typography.h3,
    color: colors.text.inverse,
  },
  friendInfo: {
    flex: 1,
    justifyContent: 'center',
  },
  friendNameRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.xs,
  },
  friendName: {
    ...typography.bodyMedium,
    color: colors.text.primary,
  },
  signBadge: {
    ...typography.caption,
    color: colors.text.tertiary,
  },
  friendMeta: {
    flexDirection: 'row',
    alignItems: 'center',
    marginTop: 2,
  },
  chevron: {
    fontSize: 22,
    color: colors.text.tertiary,
    marginLeft: spacing.sm,
  },
  pendingSection: {
    marginBottom: spacing.base,
  },
  compatBadge: {
    backgroundColor: colors.background,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: borderRadius.full,
    borderWidth: 1,
    borderColor: colors.secondary,
  },
  compatScore: {
    ...typography.label,
    color: colors.secondary,
  },
  friendLine: {
    position: 'absolute',
    bottom: 0,
    left: 76,
    right: spacing.base,
    height: 1,
    backgroundColor: colors.border,
  },
  emptyState: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  emptyIcon: {
    fontSize: 64,
    color: colors.text.tertiary,
    marginBottom: spacing.xl,
  },
  emptyTitle: {
    ...typography.body,
    color: colors.text.secondary,
    textAlign: 'center',
    marginBottom: spacing.xl,
  },
  emptyButton: {
    minWidth: 200,
  },
});
