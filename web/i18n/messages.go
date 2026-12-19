package i18n

// Messages holds every message the server writes in the visitor's language.
// English (en) is the source; each other language fills every field, which
// TestEveryLanguageHasEveryMessage checks.
type Messages struct {
	NameRequired     string
	NameTooLong      string
	EmailRequired    string
	EmailInvalid     string
	EmailTooLong     string
	EmailTaken       string
	PasswordRequired string
	// PasswordTooShort may use :min, the minimum length.
	PasswordTooShort string
	PasswordTooLong  string

	Credentials           string
	TooManyAttempts       string
	SocialEmailMissing    string
	DiscordConnected      string
	DiscordDisconnected   string
	DiscordTaken          string
	PasswordIncorrect     string
	PasswordSaved         string
	AppSignInFailed       string
	AccountSuspended      string
	SentenceRequired      string
	SentenceMissingPhrase string
	SentenceMined         string
	AdminPromoted         string
	AdminDemoted          string
	AdminSuspended        string
	AdminUnsuspended      string
	AdminDeleted          string
	AdminNotYourself      string
	RegistrationClosed    string

	TitleRequired      string
	TitleTooLong       string
	TextRequired       string
	TextTooLong        string
	LanguageRequired   string
	URLInvalid         string
	YouTubeInvalid     string
	BookRequired       string
	BookInvalid        string
	AudioRequired      string
	AudioInvalid       string
	TranscriptInvalid  string
	TokenNameRequired  string
	BillingUnavailable string

	// Guided courses.
	GuidedLessonLocked     string
	GuidedReadingLocked    string
	GuidedAttemptFinished  string
	GuidedAnswerEverything string
	GuidedFinishedAt       string
	GuidedNotInLesson      string
	GuidedGoalInvalid      string
	GuidedLessonRequired   string
	// The usual names of the CEFR levels, over the sections of a course's
	// path.
	GuidedLevelA1 string
	GuidedLevelA2 string
	GuidedLevelB1 string
	GuidedLevelB2 string
	GuidedLevelC1 string

	// The titles and descriptions search engines and link previews show.
	// SEOLearnTitle and SEOLearnDescription use :language.
	SEOHome               string
	SEOHomeTitle          string
	SEOHomeDescription    string
	SEOPricingTitle       string
	SEOPricingDescription string
	SEOLearnTitle         string
	SEOLearnDescription   string
	// SEOLanguages stands for :language in SEOLearnTitle on the page listing
	// every language.
	SEOLanguages            string
	SEOLanguagesDescription string
}

var en = Messages{
	NameRequired:     "Please enter your name.",
	NameTooLong:      "Your name must be at most 255 characters.",
	EmailRequired:    "Please enter your email address.",
	EmailInvalid:     "Please enter a valid email address.",
	EmailTooLong:     "Your email address must be at most 255 characters.",
	EmailTaken:       "An account already uses this email address.",
	PasswordRequired: "Please enter your password.",
	PasswordTooShort: "Your password must be at least :min characters.",
	PasswordTooLong:  "Your password is too long.",

	Credentials:           "This email and password don't match an account.",
	TooManyAttempts:       "Too many sign-in attempts. Please try again in a minute.",
	SocialEmailMissing:    "We couldn't confirm your email address with that account.",
	DiscordConnected:      "Your Discord account is connected.",
	DiscordDisconnected:   "Your Discord account is disconnected.",
	DiscordTaken:          "That Discord account is already connected to another OpenLingQ account.",
	PasswordIncorrect:     "That password is not right.",
	PasswordSaved:         "Password saved.",
	AppSignInFailed:       "That sign-in didn't work. Try again from the app.",
	AccountSuspended:      "This account is suspended. Contact the server's administrator.",
	SentenceRequired:      "Write a sentence.",
	SentenceMissingPhrase: "Use “{phrase}” in the sentence.",
	SentenceMined:         "Sentence saved. It comes back in your reviews.",
	AdminPromoted:         "{name} is now an administrator.",
	AdminDemoted:          "{name} is no longer an administrator.",
	AdminSuspended:        "{name} is suspended and signed out everywhere.",
	AdminUnsuspended:      "{name} can sign in again.",
	AdminDeleted:          "{email}'s account and data are deleted.",
	AdminNotYourself:      "You can't do that to your own account.",
	RegistrationClosed:    "Sign-ups are closed on this server. Ask its administrator for an account.",

	TitleRequired:      "Please give the lesson a title.",
	TitleTooLong:       "The title must be at most 255 characters.",
	TextRequired:       "Please paste the text you'd like to read.",
	TextTooLong:        "This text is too long for one lesson. Split it into a few.",
	LanguageRequired:   "Please choose a language.",
	URLInvalid:         "Please enter a web address starting with http:// or https://.",
	YouTubeInvalid:     "Please enter a YouTube video link.",
	BookRequired:       "Please choose an EPUB file.",
	BookInvalid:        "This file isn't an EPUB book.",
	AudioRequired:      "Please choose an audio file.",
	AudioInvalid:       "This file must be an audio recording of at most 100 MB.",
	TranscriptInvalid:  "The transcript made on your device couldn't be read. Try again, or let the server transcribe it.",
	TokenNameRequired:  "Please name the token, so you know where it's used.",
	BillingUnavailable: "We couldn't reach Stripe. Please try again in a moment.",

	GuidedLessonLocked:     "Finish the lessons before this one first, or pass the unit test to skip ahead.",
	GuidedReadingLocked:    "Finish the unit's lessons to open its reading.",
	GuidedAttemptFinished:  "This lesson is already finished. Start it again to practise.",
	GuidedAnswerEverything: "Answer every exercise before finishing the lesson.",
	GuidedFinishedAt:       "Give the time the lesson was finished as an RFC 3339 date and time, such as 2026-12-18T21:30:00+01:00.",
	GuidedNotInLesson:      "This exercise isn't part of the lesson.",
	GuidedGoalInvalid:      "Choose a daily goal of 10, 20, 30 or 50 XP.",
	GuidedLessonRequired:   "Choose a lesson, or a unit for its test.",
	GuidedLevelA1:          "Beginner",
	GuidedLevelA2:          "Elementary",
	GuidedLevelB1:          "Intermediate",
	GuidedLevelB2:          "Upper intermediate",
	GuidedLevelC1:          "Advanced",

	SEOHome:                 "Home",
	SEOHomeTitle:            "OpenLingQ: the free, open source LingQ alternative",
	SEOHomeDescription:      "Learn languages through comprehensible input: read and listen to what you love. Import articles, YouTube videos and books, tap the words you don't know, and review them. Free and open source.",
	SEOPricingTitle:         "Pricing: free to self-host",
	SEOPricingDescription:   "OpenLingQ is free to self-host, forever, with every feature. A hosted version is on the way for people who would rather not run a server.",
	SEOLearnTitle:           "Learn :language by reading",
	SEOLearnDescription:     "Learn :language with texts, articles, YouTube videos and books you choose. Tap a word for its meaning, save it, and review it with spaced repetition. Free and open source.",
	SEOLanguages:            "languages",
	SEOLanguagesDescription: "Learn any of 28 languages, from Spanish and French to Japanese, Arabic and Thai, by reading and listening to real content. Free and open source.",
}

var fr = Messages{
	NameRequired:     "Veuillez saisir votre nom.",
	NameTooLong:      "Votre nom doit comporter au plus 255 caractères.",
	EmailRequired:    "Veuillez saisir votre adresse électronique.",
	EmailInvalid:     "Veuillez saisir une adresse électronique valide.",
	EmailTooLong:     "Votre adresse électronique doit comporter au plus 255 caractères.",
	EmailTaken:       "Un compte utilise déjà cette adresse électronique.",
	PasswordRequired: "Veuillez saisir votre mot de passe.",
	PasswordTooShort: "Votre mot de passe doit comporter au moins :min caractères.",
	PasswordTooLong:  "Votre mot de passe est trop long.",

	Credentials:           "Cette adresse électronique et ce mot de passe ne correspondent à aucun compte.",
	TooManyAttempts:       "Trop de tentatives de connexion. Réessayez dans une minute.",
	SocialEmailMissing:    "Nous n’avons pas pu confirmer votre adresse électronique avec ce compte.",
	DiscordConnected:      "Votre compte Discord est connecté.",
	DiscordDisconnected:   "Votre compte Discord est déconnecté.",
	DiscordTaken:          "Ce compte Discord est déjà relié à un autre compte OpenLingQ.",
	PasswordIncorrect:     "Ce mot de passe n’est pas le bon.",
	PasswordSaved:         "Mot de passe enregistré.",
	AppSignInFailed:       "La connexion n’a pas abouti. Réessayez depuis l’appli.",
	AccountSuspended:      "Ce compte est suspendu. Contactez l’administrateur du serveur.",
	SentenceRequired:      "Écrivez une phrase.",
	SentenceMissingPhrase: "Utilisez « {phrase} » dans la phrase.",
	SentenceMined:         "Phrase enregistrée. Elle reviendra dans vos révisions.",
	AdminPromoted:         "{name} est maintenant administrateur.",
	AdminDemoted:          "{name} n’est plus administrateur.",
	AdminSuspended:        "{name} est suspendu et déconnecté partout.",
	AdminUnsuspended:      "{name} peut de nouveau se connecter.",
	AdminDeleted:          "Le compte de {email} et ses données sont supprimés.",
	AdminNotYourself:      "Vous ne pouvez pas faire cela sur votre propre compte.",
	RegistrationClosed:    "Les inscriptions sont fermées sur ce serveur. Demandez un compte à son administrateur.",

	TitleRequired:      "Veuillez donner un titre à la leçon.",
	TitleTooLong:       "Le titre doit comporter au plus 255 caractères.",
	TextRequired:       "Veuillez coller le texte que vous voulez lire.",
	TextTooLong:        "Ce texte est trop long pour une seule leçon. Découpez-le en plusieurs.",
	LanguageRequired:   "Veuillez choisir une langue.",
	URLInvalid:         "Veuillez saisir une adresse web commençant par http:// ou https://.",
	YouTubeInvalid:     "Veuillez saisir le lien d’une vidéo YouTube.",
	BookRequired:       "Veuillez choisir un fichier EPUB.",
	BookInvalid:        "Ce fichier n’est pas un livre EPUB.",
	AudioRequired:      "Veuillez choisir un fichier audio.",
	AudioInvalid:       "Ce fichier doit être un enregistrement audio de 100 Mo au plus.",
	TranscriptInvalid:  "La transcription faite sur votre appareil est illisible. Réessayez, ou laissez le serveur la transcrire.",
	TokenNameRequired:  "Veuillez nommer le jeton, pour savoir où il sert.",
	BillingUnavailable: "Impossible de joindre Stripe. Réessayez dans un instant.",

	GuidedLessonLocked:     "Terminez d'abord les leçons précédentes, ou réussissez le test de l'unité pour avancer plus vite.",
	GuidedReadingLocked:    "Terminez les leçons de l'unité pour ouvrir sa lecture.",
	GuidedAttemptFinished:  "Cette leçon est déjà terminée. Recommencez-la pour vous entraîner.",
	GuidedAnswerEverything: "Répondez à tous les exercices avant de terminer la leçon.",
	GuidedFinishedAt:       "Indiquez l’heure de fin de la leçon en date et heure RFC 3339, par exemple 2026-12-18T21:30:00+01:00.",
	GuidedNotInLesson:      "Cet exercice ne fait pas partie de la leçon.",
	GuidedGoalInvalid:      "Choisissez un objectif quotidien de 10, 20, 30 ou 50 XP.",
	GuidedLessonRequired:   "Choisissez une leçon, ou une unité pour passer son test.",
	GuidedLevelA1:          "Débutant",
	GuidedLevelA2:          "Élémentaire",
	GuidedLevelB1:          "Intermédiaire",
	GuidedLevelB2:          "Intermédiaire avancé",
	GuidedLevelC1:          "Avancé",

	SEOHome:                 "Accueil",
	SEOHomeTitle:            "OpenLingQ : l’alternative gratuite et open source à LingQ",
	SEOHomeDescription:      "Apprenez une langue par l’input compréhensible : lisez et écoutez ce que vous aimez. Importez des articles, des vidéos YouTube et des livres, touchez les mots inconnus et révisez-les. Gratuit et open source.",
	SEOPricingTitle:         "Tarifs : gratuit en auto-hébergement",
	SEOPricingDescription:   "OpenLingQ est gratuit à auto-héberger, pour toujours, avec toutes ses fonctionnalités. Une version hébergée arrive pour ceux qui préfèrent ne pas gérer de serveur.",
	SEOLearnTitle:           "Apprendre :language en lisant",
	SEOLearnDescription:     "Apprenez :language avec les textes, articles, vidéos YouTube et livres de votre choix. Touchez un mot pour son sens, gardez-le et révisez-le en répétition espacée. Gratuit et open source.",
	SEOLanguages:            "les langues",
	SEOLanguagesDescription: "Apprenez l’une des 28 langues, de l’espagnol et de l’anglais au japonais, à l’arabe et au thaï, en lisant et en écoutant de vrais contenus. Gratuit et open source.",
}

var es = Messages{
	NameRequired:     "Introduce tu nombre.",
	NameTooLong:      "Tu nombre debe tener como máximo 255 caracteres.",
	EmailRequired:    "Introduce tu correo electrónico.",
	EmailInvalid:     "Introduce un correo electrónico válido.",
	EmailTooLong:     "Tu correo electrónico debe tener como máximo 255 caracteres.",
	EmailTaken:       "Ya hay una cuenta con este correo electrónico.",
	PasswordRequired: "Introduce tu contraseña.",
	PasswordTooShort: "Tu contraseña debe tener al menos :min caracteres.",
	PasswordTooLong:  "Tu contraseña es demasiado larga.",

	Credentials:           "Este correo y esta contraseña no coinciden con ninguna cuenta.",
	TooManyAttempts:       "Demasiados intentos de inicio de sesión. Vuelve a intentarlo en un minuto.",
	SocialEmailMissing:    "No hemos podido confirmar tu correo electrónico con esa cuenta.",
	DiscordConnected:      "Tu cuenta de Discord está conectada.",
	DiscordDisconnected:   "Tu cuenta de Discord está desconectada.",
	DiscordTaken:          "Esa cuenta de Discord ya está conectada a otra cuenta de OpenLingQ.",
	PasswordIncorrect:     "Esa contraseña no es correcta.",
	PasswordSaved:         "Contraseña guardada.",
	AppSignInFailed:       "No se pudo iniciar sesión. Vuelve a intentarlo desde la app.",
	AccountSuspended:      "Esta cuenta está suspendida. Contacta con el administrador del servidor.",
	SentenceRequired:      "Escribe una frase.",
	SentenceMissingPhrase: "Usa «{phrase}» en la frase.",
	SentenceMined:         "Frase guardada. Volverá en tus repasos.",
	AdminPromoted:         "{name} ahora es administrador.",
	AdminDemoted:          "{name} ya no es administrador.",
	AdminSuspended:        "{name} está suspendido y se ha cerrado su sesión en todas partes.",
	AdminUnsuspended:      "{name} puede volver a iniciar sesión.",
	AdminDeleted:          "La cuenta de {email} y sus datos se han eliminado.",
	AdminNotYourself:      "No puedes hacer eso con tu propia cuenta.",
	RegistrationClosed:    "El registro está cerrado en este servidor. Pide una cuenta a su administrador.",

	TitleRequired:      "Ponle un título a la lección.",
	TitleTooLong:       "El título debe tener como máximo 255 caracteres.",
	TextRequired:       "Pega el texto que quieres leer.",
	TextTooLong:        "Este texto es demasiado largo para una lección. Divídelo en varias.",
	LanguageRequired:   "Elige un idioma.",
	URLInvalid:         "Introduce una dirección web que empiece por http:// o https://.",
	YouTubeInvalid:     "Introduce el enlace de un vídeo de YouTube.",
	BookRequired:       "Elige un archivo EPUB.",
	BookInvalid:        "Este archivo no es un libro EPUB.",
	AudioRequired:      "Elige un archivo de audio.",
	AudioInvalid:       "Este archivo debe ser una grabación de audio de 100 MB como máximo.",
	TranscriptInvalid:  "No se pudo leer la transcripción hecha en tu dispositivo. Inténtalo de nuevo o deja que el servidor la transcriba.",
	TokenNameRequired:  "Ponle un nombre al token, para saber dónde se usa.",
	BillingUnavailable: "No hemos podido contactar con Stripe. Inténtalo de nuevo en un momento.",

	GuidedLessonLocked:     "Termina antes las lecciones anteriores, o aprueba el test de la unidad para saltar adelante.",
	GuidedReadingLocked:    "Termina las lecciones de la unidad para abrir su lectura.",
	GuidedAttemptFinished:  "Esta lección ya está terminada. Empiézala otra vez para practicar.",
	GuidedAnswerEverything: "Responde a todos los ejercicios antes de terminar la lección.",
	GuidedFinishedAt:       "Indica la hora en que terminó la lección como fecha y hora RFC 3339, por ejemplo 2026-12-18T21:30:00+01:00.",
	GuidedNotInLesson:      "Este ejercicio no forma parte de la lección.",
	GuidedGoalInvalid:      "Elige un objetivo diario de 10, 20, 30 o 50 XP.",
	GuidedLessonRequired:   "Elige una lección, o una unidad para hacer su test.",
	GuidedLevelA1:          "Principiante",
	GuidedLevelA2:          "Elemental",
	GuidedLevelB1:          "Intermedio",
	GuidedLevelB2:          "Intermedio alto",
	GuidedLevelC1:          "Avanzado",

	SEOHome:                 "Inicio",
	SEOHomeTitle:            "OpenLingQ: la alternativa gratuita y de código abierto a LingQ",
	SEOHomeDescription:      "Aprende idiomas con input comprensible: lee y escucha lo que te gusta. Importa artículos, vídeos de YouTube y libros, toca las palabras que no conoces y repásalas. Gratis y de código abierto.",
	SEOPricingTitle:         "Precios: gratis si lo alojas tú",
	SEOPricingDescription:   "OpenLingQ es gratis si lo alojas tú, para siempre, con todas sus funciones. Una versión alojada está en camino para quien prefiera no mantener un servidor.",
	SEOLearnTitle:           "Aprender :language leyendo",
	SEOLearnDescription:     "Aprende :language con los textos, artículos, vídeos de YouTube y libros que elijas. Toca una palabra para ver su significado, guárdala y repásala con repetición espaciada. Gratis y de código abierto.",
	SEOLanguages:            "idiomas",
	SEOLanguagesDescription: "Aprende cualquiera de los 28 idiomas, del inglés y el francés al japonés, el árabe y el tailandés, leyendo y escuchando contenido real. Gratis y de código abierto.",
}

// GuidedLevel is the usual name of a CEFR level (A1 is Beginner), or "".
func (m *Messages) GuidedLevel(level string) string {
	return map[string]string{
		"A1": m.GuidedLevelA1, "A2": m.GuidedLevelA2, "B1": m.GuidedLevelB1, "B2": m.GuidedLevelB2, "C1": m.GuidedLevelC1,
	}[level]
}
