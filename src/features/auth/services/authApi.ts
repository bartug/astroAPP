import api from '../../../shared/services/api';
import type {AuthResult, TokenPair} from '../../../shared/types/api';

export const authApi = {
  googleSignIn: (idToken: string, deviceInfo?: string) =>
    api.post<AuthResult>('/auth/google', {id_token: idToken, device_info: deviceInfo}),

  appleSignIn: (identityToken: string, authorizationCode?: string, fullName?: string, deviceInfo?: string) =>
    api.post<AuthResult>('/auth/apple', {
      identity_token: identityToken,
      authorization_code: authorizationCode,
      full_name: fullName,
      device_info: deviceInfo,
    }),

  refreshToken: (refreshToken: string, deviceInfo?: string) =>
    api.post<TokenPair>('/auth/refresh', {refresh_token: refreshToken, device_info: deviceInfo}),

  logout: (refreshToken: string) =>
    api.post('/auth/logout', {refresh_token: refreshToken}),

  deleteAccount: () =>
    api.delete('/auth/account'),
};
