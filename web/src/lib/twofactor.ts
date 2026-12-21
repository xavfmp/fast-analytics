import { tr } from './i18n';

const msgFormat = () => tr('Le code a 6 chiffres, ou 12 caractères pour un code de secours.');

/** Problem with a typed second-factor code, in French, or null when it can be sent. */
export function codeProblem(raw: string): string | null {
  const s = raw.replace(/[\s-]/g, '');
  if (!s) return tr('Saisissez le code.');
  if (/^\d{6}$/.test(s)) return null;
  if (/^[A-Za-z0-9]{12}$/.test(s) && raw.replace(/\s/g, '').length >= 12) return null;
  return msgFormat();
}

/** Digit codes lose their spaces; recovery codes are normalised by the server. */
export function cleanCode(raw: string): string {
  const t = raw.trim();
  return /^[\d\s]+$/.test(t) ? t.replace(/\s/g, '') : t;
}

export function twoFactorApiError(status: number, message: string): string {
  if (status === 401 && message.includes('expired')) return tr('La connexion a expiré, recommencez depuis le mot de passe.');
  if (status === 401 && message.includes('password')) return tr('Mot de passe incorrect.');
  if (status === 401) return tr('Code incorrect.');
  if (status === 429) return tr('Trop d’essais, réessayez dans une minute.');
  if (status === 409) return tr('Action impossible dans l’état actuel de la double authentification.');
  return tr('Opération impossible, réessayez.');
}

export function recoveryText(codes: string[]): string {
  return `${tr('Codes de secours fastanalytics (à usage unique)')}\n\n${codes.join('\n')}\n`;
}
