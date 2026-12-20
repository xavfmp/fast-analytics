/** What to tell the user for a refused POST /api/auth/register (open registration). */
export function registerApiError(status: number, message: string): string {
  if (status === 400 && message.includes('disposable')) return 'Les adresses e-mail jetables ne sont pas acceptées. Utilisez votre adresse habituelle.';
  if (status === 400 && message.includes('email')) return "Cette adresse e-mail n'est pas valide.";
  if (status === 400 && message.includes('password')) return 'Le mot de passe doit faire entre 10 et 256 caractères.';
  if (status === 409) return 'Un compte existe déjà avec cette adresse.';
  if (status === 429) return 'Trop de tentatives : réessayez dans une heure.';
  if (status === 403) return 'Les inscriptions sont fermées sur cette instance.';
  return 'Inscription impossible, réessayez.';
}

/** What to tell the user for a refused POST /api/auth/verify. */
export function verifyApiError(status: number, message: string): string {
  if (status === 400 && message.includes('confirmation link')) return 'Ce lien de confirmation est invalide ou a expiré. Recommencez votre inscription.';
  if (status === 409) return 'Un compte existe déjà avec cette adresse : connectez-vous.';
  return 'Confirmation impossible, réessayez.';
}
