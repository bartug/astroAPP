import React, {useState, useEffect} from 'react';
import {
  View,
  Text,
  StyleSheet,
  Modal,
  TouchableOpacity,
  TextInput,
  ActivityIndicator,
  Dimensions,
} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useGenerateFriendCode, useSendFriendRequest} from '../hooks/useFriends';

interface QRCodeModalProps {
  visible: boolean;
  onClose: () => void;
}

type Tab = 'myCode' | 'enterCode';

export const QRCodeModal: React.FC<QRCodeModalProps> = ({visible, onClose}) => {
  const {t} = useTranslation();
  const [activeTab, setActiveTab] = useState<Tab>('myCode');
  const [friendCode, setFriendCode] = useState('');
  const [codeSent, setCodeSent] = useState(false);

  const generateCode = useGenerateFriendCode();
  const sendRequest = useSendFriendRequest();

  useEffect(() => {
    if (visible && activeTab === 'myCode' && !generateCode.data) {
      generateCode.mutate();
    }
  }, [visible, activeTab]);

  const handleSendRequest = () => {
    if (!friendCode.trim()) return;
    sendRequest.mutate(
      {code: friendCode.trim()},
      {
        onSuccess: () => {
          setCodeSent(true);
          setFriendCode('');
          setTimeout(() => {
            setCodeSent(false);
            onClose();
          }, 2000);
        },
      },
    );
  };

  return (
    <Modal
      visible={visible}
      animationType="slide"
      presentationStyle="pageSheet"
      onRequestClose={onClose}>
      <View style={styles.container}>
        {/* Header */}
        <View style={styles.header}>
          <TouchableOpacity onPress={onClose}>
            <Text style={styles.closeButton}>✕</Text>
          </TouchableOpacity>
          <Text style={styles.headerTitle}>{t('synclab.add_friend')}</Text>
          <View style={{width: 32}} />
        </View>

        {/* Tabs */}
        <View style={styles.tabs}>
          <TouchableOpacity
            style={[styles.tab, activeTab === 'myCode' && styles.tabActive]}
            onPress={() => setActiveTab('myCode')}>
            <Text
              style={[
                styles.tabText,
                activeTab === 'myCode' && styles.tabTextActive,
              ]}>
              {t('synclab.my_code')}
            </Text>
          </TouchableOpacity>
          <TouchableOpacity
            style={[styles.tab, activeTab === 'enterCode' && styles.tabActive]}
            onPress={() => setActiveTab('enterCode')}>
            <Text
              style={[
                styles.tabText,
                activeTab === 'enterCode' && styles.tabTextActive,
              ]}>
              {t('synclab.scan_qr')}
            </Text>
          </TouchableOpacity>
        </View>

        {/* Content */}
        {activeTab === 'myCode' ? (
          <View style={styles.codeContent}>
            {generateCode.isPending ? (
              <ActivityIndicator size="large" color={colors.primary} />
            ) : (
              <>
                {/* QR Code placeholder - will use react-native-qrcode-svg */}
                <View style={styles.qrPlaceholder}>
                  <Text style={styles.qrIcon}>⚯</Text>
                  <Text style={styles.qrCode}>
                    {generateCode.data?.code || '------'}
                  </Text>
                </View>
                <Text style={styles.codeLabel}>Share your cosmic link</Text>
                <View style={styles.codeDisplay}>
                  <Text style={styles.codeText}>
                    {generateCode.data?.code || '------'}
                  </Text>
                </View>
                <Button
                  title="Generate New Code"
                  onPress={() => generateCode.mutate()}
                  variant="outline"
                  size="sm"
                  style={styles.refreshButton}
                  loading={generateCode.isPending}
                />
                <Text style={styles.expiryText}>
                  Code expires in 24 hours
                </Text>
              </>
            )}
          </View>
        ) : (
          <View style={styles.enterContent}>
            <Text style={styles.enterTitle}>Enter Friend Code</Text>
            <Text style={styles.enterSubtitle}>
              Ask your friend for their cosmic code
            </Text>
            <TextInput
              style={styles.codeInput}
              value={friendCode}
              onChangeText={setFriendCode}
              placeholder="XXXXXX"
              placeholderTextColor={colors.text.tertiary}
              autoCapitalize="characters"
              maxLength={8}
              textAlign="center"
            />

            {codeSent ? (
              <View style={styles.successBadge}>
                <Text style={styles.successText}>✓ Request Sent!</Text>
              </View>
            ) : (
              <Button
                title="Send Friend Request"
                onPress={handleSendRequest}
                variant="primary"
                size="lg"
                style={styles.sendButton}
                loading={sendRequest.isPending}
                disabled={!friendCode.trim()}
              />
            )}

            {sendRequest.isError && (
              <Text style={styles.errorText}>
                Invalid code or user not found
              </Text>
            )}
          </View>
        )}
      </View>
    </Modal>
  );
};

const {width} = Dimensions.get('window');

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.background,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: spacing.base,
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderBottomColor: colors.border,
  },
  closeButton: {
    fontSize: 20,
    color: colors.text.secondary,
    padding: spacing.xs,
  },
  headerTitle: {
    ...typography.h3,
    color: colors.primary,
  },
  tabs: {
    flexDirection: 'row',
    marginHorizontal: spacing.base,
    marginTop: spacing.base,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: 4,
    borderWidth: 1,
    borderColor: colors.border,
  },
  tab: {
    flex: 1,
    paddingVertical: spacing.md,
    alignItems: 'center',
    borderRadius: borderRadius.md,
  },
  tabActive: {
    backgroundColor: colors.primary,
  },
  tabText: {
    ...typography.label,
    color: colors.text.secondary,
  },
  tabTextActive: {
    color: colors.text.inverse,
  },
  codeContent: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: spacing.xl,
  },
  qrPlaceholder: {
    width: width * 0.55,
    height: width * 0.55,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 2,
    borderColor: colors.border,
    marginBottom: spacing.xl,
  },
  qrIcon: {
    fontSize: 48,
    color: colors.primary,
    marginBottom: spacing.md,
  },
  qrCode: {
    ...typography.h3,
    color: colors.text.tertiary,
    letterSpacing: 4,
  },
  codeLabel: {
    ...typography.label,
    color: colors.text.secondary,
    marginBottom: spacing.md,
  },
  codeDisplay: {
    backgroundColor: colors.surface,
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.md,
    borderRadius: borderRadius.lg,
    borderWidth: 1,
    borderColor: colors.secondary,
    marginBottom: spacing.base,
  },
  codeText: {
    ...typography.h2,
    color: colors.primary,
    letterSpacing: 6,
  },
  refreshButton: {
    marginBottom: spacing.md,
  },
  expiryText: {
    ...typography.caption,
    color: colors.text.tertiary,
  },
  enterContent: {
    flex: 1,
    alignItems: 'center',
    paddingTop: spacing['3xl'],
    paddingHorizontal: spacing.xl,
  },
  enterTitle: {
    ...typography.h2,
    color: colors.primary,
    marginBottom: spacing.sm,
  },
  enterSubtitle: {
    ...typography.body,
    color: colors.text.secondary,
    marginBottom: spacing['2xl'],
  },
  codeInput: {
    width: '100%',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    paddingVertical: spacing.base,
    paddingHorizontal: spacing.xl,
    borderWidth: 2,
    borderColor: colors.border,
    ...typography.h2,
    color: colors.primary,
    letterSpacing: 6,
    marginBottom: spacing.xl,
  },
  sendButton: {
    width: '100%',
  },
  successBadge: {
    backgroundColor: '#F0FFF4',
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.md,
    borderRadius: borderRadius.lg,
    borderWidth: 1,
    borderColor: colors.success,
  },
  successText: {
    ...typography.bodyMedium,
    color: colors.success,
  },
  errorText: {
    ...typography.bodySmall,
    color: colors.error,
    marginTop: spacing.md,
  },
});
