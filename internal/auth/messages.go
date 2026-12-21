package auth

// The e-mails the service sends, in French (the default) and English.

func passwordChangedMail(lang string) (subject, body string) {
	if lang == "en" {
		return "Your password has been changed",
			"The password of your fastanalytics account has just been changed.\n\n" +
				"If this was not you, use “Forgot your password?” on the sign-in page right away, " +
				"or contact the administrator of the instance.\n"
	}
	return "Votre mot de passe a été modifié",
		"Le mot de passe de votre compte fastanalytics vient d'être modifié.\n\n" +
			"Si ce n'est pas vous, utilisez « Mot de passe oublié ? » sur la page de connexion sans attendre, " +
			"ou contactez l'administrateur de l'instance.\n"
}

func resetMail(lang, link string) (subject, body string) {
	if lang == "en" {
		return "Reset your password",
			"A password reset was requested for your fastanalytics account.\n\n" +
				"Open this link to choose a new password (valid for 1 hour, usable once):\n" + link + "\n\n" +
				"If you did not make this request, ignore this message: your password stays unchanged.\n"
	}
	return "Réinitialisation de votre mot de passe",
		"Une réinitialisation du mot de passe de votre compte fastanalytics a été demandée.\n\n" +
			"Ouvrez ce lien pour choisir un nouveau mot de passe (valable 1 heure, utilisable une seule fois) :\n" + link + "\n\n" +
			"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message : votre mot de passe reste inchangé.\n"
}

func alreadyRegisteredMail(lang, home string) (subject, body string) {
	if lang == "en" {
		return "You already have a fastanalytics account",
			"Someone asked to create a fastanalytics account with this address, which already has one.\n\n" +
				"To sign in, open " + home + "/ ; if you forgot your password, use “Forgot your password?”.\n" +
				"If you did not make this request, ignore this message.\n"
	}
	return "Vous avez déjà un compte fastanalytics",
		"Quelqu'un a demandé la création d'un compte fastanalytics avec cette adresse, qui en possède déjà un.\n\n" +
			"Pour vous connecter, ouvrez " + home + "/ ; en cas d'oubli, utilisez « Mot de passe oublié ? ».\n" +
			"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message.\n"
}

func confirmMail(lang, link string) (subject, body string) {
	if lang == "en" {
		return "Confirm your e-mail address",
			"Welcome to fastanalytics!\n\nOpen this link to confirm your address and activate your account (valid for 24 hours, usable once):\n" +
				link + "\n\n" +
				"If you did not make this request, ignore this message: no account will be created.\n"
	}
	return "Confirmez votre adresse e-mail",
		"Bienvenue sur fastanalytics !\n\nOuvrez ce lien pour confirmer votre adresse et activer votre compte (valable 24 heures, utilisable une seule fois) :\n" +
			link + "\n\n" +
			"Si vous n'êtes pas à l'origine de cette demande, ignorez ce message : aucun compte ne sera créé.\n"
}
