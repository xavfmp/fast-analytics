/** First problem with a password-change form, in French, or null when it can be sent. */
export function passwordProblem(current: string, next: string, confirm: string): string | null {
  if (!current) return 'Saisissez votre mot de passe actuel.';
  if (next.length < 10 || next.length > 256) return 'Le nouveau mot de passe doit faire entre 10 et 256 caractères.';
  if (next === current) return 'Le nouveau mot de passe doit être différent de l’actuel.';
  if (confirm !== next) return 'Les deux mots de passe ne correspondent pas.';
  return null;
}

/** What to tell the user for an error status of POST /api/auth/password. */
export function passwordApiError(status: number): string {
  switch (status) {
    case 401: return 'Mot de passe actuel incorrect.';
    case 429: return 'Trop d’essais, réessayez dans une minute.';
    case 400: return 'Le nouveau mot de passe est refusé : 10 à 256 caractères, différent de l’actuel.';
    default: return 'Changement impossible, réessayez.';
  }
}

/** Problem with a new password and its confirmation (no current password), or null. */
export function newPasswordProblem(next: string, confirm: string): string | null {
  if (next.length < 10 || next.length > 256) return 'Le nouveau mot de passe doit faire entre 10 et 256 caractères.';
  if (confirm !== next) return 'Les deux mots de passe ne correspondent pas.';
  return null;
}

/** What to tell the user for an error of POST /api/auth/reset. */
export function resetApiError(status: number, message: string): string {
  if (status === 400 && message.includes('reset link')) return 'Ce lien est invalide ou a expiré. Refaites une demande de réinitialisation.';
  if (status === 400) return 'Le nouveau mot de passe doit faire entre 10 et 256 caractères.';
  return 'Réinitialisation impossible, réessayez.';
}
