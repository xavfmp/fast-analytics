import { tr } from './i18n';

/** What to tell the user for a refused POST /api/auth/register (open registration). */
export function registerApiError(status: number, message: string): string {
  if (status === 400 && message.includes('disposable')) return tr('Les adresses e-mail jetables ne sont pas acceptées. Utilisez votre adresse habituelle.');
  if (status === 400 && message.includes('email')) return tr("Cette adresse e-mail n'est pas valide.");
  if (status === 400 && message.includes('password')) return tr('Le mot de passe doit faire entre 10 et 256 caractères.');
  if (status === 409) return tr('Un compte existe déjà avec cette adresse.');
  if (status === 429) return tr('Trop de tentatives : réessayez dans une heure.');
  if (status === 403) return tr('Les inscriptions sont fermées sur cette instance.');
  return tr('Inscription impossible, réessayez.');
}

/** What to tell the user for a refused POST /api/auth/verify. */
export function verifyApiError(status: number, message: string): string {
  if (status === 400 && message.includes('confirmation link')) return tr('Ce lien de confirmation est invalide ou a expiré. Recommencez votre inscription.');
  if (status === 409) return tr('Un compte existe déjà avec cette adresse : connectez-vous.');
  return tr('Confirmation impossible, réessayez.');
}
