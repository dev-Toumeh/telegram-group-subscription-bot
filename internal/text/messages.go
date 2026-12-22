package text

import "strings"

const menuDivider = "\n-----------------------------------------------------------------------\n"

// WithMenuDivider gives user-facing landing captions the same stable width as
// the admin sections without making the divider part of the editable text.
func WithMenuDivider(value string) string {
	return strings.TrimSpace(value) + menuDivider
}

const (
	MessageWelcome                       Key = "message_welcome"
	MessagePromoDescription              Key = "message_promo_description"
	MessageLandingPageTitle              Key = "message_landing_page_title"
	MessageLandingPageDescriptionPrompt  Key = "message_landing_page_description_prompt"
	MessageCurrentLandingPageDescription Key = "message_current_landing_page_description"
	MessageLinkFallback                  Key = "message_link_fallback"
	MessageAdminOnly                     Key = "message_admin_only"
	MessageAdminMenu                     Key = "message_admin_menu"
	MessageOverviewPlaceholder           Key = "message_overview_placeholder"
	MessageRevenuePlaceholder            Key = "message_revenue_placeholder"
	MessagePurchasesPlaceholder          Key = "message_purchases_placeholder"
	MessageVideosPlaceholder             Key = "message_videos_placeholder"
	MessageSubscriptionOptions           Key = "message_subscription_options"
	MessagePlanSubscriptionOptions       Key = "message_plan_subscription_options"
	MessageManualLinksTitle              Key = "message_manual_links_title"
	MessageManualLinkCreated             Key = "message_manual_link_created"
	MessageManualLinkFailed              Key = "message_manual_link_failed"
	MessageLanguagesTitle                Key = "message_languages_title"
	MessageSettingsTitle                 Key = "message_settings_title"
	MessageGuidedImagesTitle             Key = "message_guided_images_title"
	MessageLanguageUpdatedAR             Key = "message_language_updated_ar"
	MessageLanguageUpdatedEN             Key = "message_language_updated_en"
	MessageLanguageUpdated               Key = "message_language_updated"
	MessageDescriptionTranslated         Key = "message_description_translated"
	MessageDescriptionTranslationFailed  Key = "message_description_translation_failed"
	MessageSubscriptionExpired           Key = "message_subscription_expired"
	MessageVisitsTitle                   Key = "message_visits_title"
	MessagePromoVideoMissing             Key = "message_promo_video_missing"
	MessageSendPromoVideo                Key = "message_send_promo_video"
	MessageSendVerificationImage         Key = "message_send_verification_image"
	MessageSendGiftCodeImage             Key = "message_send_gift_code_image"
	MessageSendPlanPrice                 Key = "message_send_plan_price"
	MessageSendPlanStarsPrice            Key = "message_send_plan_stars_price"
	MessageSendPlanGramPrice             Key = "message_send_plan_gram_price"
	MessageSendPlanUSDTPrice             Key = "message_send_plan_usdt_price"
	MessageGiftCardCredentialsRequired   Key = "message_gift_card_credentials_required"
	MessageUSDTCredentialsRequired       Key = "message_usdt_credentials_required"
	MessageSendGiftStoreLink             Key = "message_send_gift_store_link"
	MessageManageGiftStoreLinks          Key = "message_manage_gift_store_links"
	MessageInvalidGiftStoreLinks         Key = "message_invalid_gift_store_links"
	MessageGiftCardDescription           Key = "message_gift_card_description"
	MessageGiftCardPaymentDetails        Key = "message_gift_card_payment_details"
	MessageGiftCardPaymentNoStores       Key = "message_gift_card_payment_no_stores"
	MessageSubscriptionOptionSaved       Key = "message_subscription_option_saved"
	MessageVideoSavedPromo               Key = "message_video_saved_promo"
	MessageImageSavedVerification        Key = "message_image_saved_verification"
	MessageImageSavedGiftCode            Key = "message_image_saved_gift_code"
	MessageExpectedVideo                 Key = "message_expected_video"
	MessageExpectedImage                 Key = "message_expected_image"
	MessageFlowCancelled                 Key = "message_flow_cancelled"
	MessagePlanAmountMissing             Key = "message_plan_amount_missing"
	MessageReferenceInvalid              Key = "message_reference_invalid"
	MessageCodeInvalid                   Key = "message_code_invalid"
	MessageVerificationCodeInvalid       Key = "message_verification_code_invalid"
	MessageGiftCodeInvalid               Key = "message_gift_code_invalid"
	MessageInvalidLimitHit               Key = "message_invalid_limit_hit"
	MessageVerifyLimitHit                Key = "message_verify_limit_hit"
	MessageUnsupportedToken              Key = "message_unsupported_token"
	MessageAmountTooLow                  Key = "message_amount_too_low"
	MessageSendRedeemCode                Key = "message_send_redeem_code"
	MessageRedeemSuccess                 Key = "message_redeem_success"
	MessageActiveSubscriptionLink        Key = "message_active_subscription_link"
	MessageActiveSubscriptionInside      Key = "message_active_subscription_inside"
	MessageManageSubscription            Key = "message_manage_subscription"
	MessageSubscriptionAlreadyInside     Key = "message_subscription_already_inside"
	MessageNoActiveSubscription          Key = "message_no_active_subscription"
	MessageSubscriptionStatusError       Key = "message_subscription_status_error"
	MessageRedeemFailed                  Key = "message_redeem_failed"
	MessageRedeemLimitHit                Key = "message_redeem_limit_hit"
	MessageInviteLinkFailed              Key = "message_invite_link_failed"
	MessagePaymentTryLater               Key = "message_payment_try_later"
	MessageDemoGiftCardInstructions      Key = "message_demo_gift_card_instructions"
	MessageDemoVerificationAccepted      Key = "message_demo_verification_accepted"
	MessageDemoLandingPageDescription    Key = "message_demo_landing_page_description"
	MessageDemoSendReferenceFirst        Key = "message_demo_send_reference_first"
	MessagePaymentNotActivated           Key = "message_payment_not_activated"
	MessageAdminPaymentNotActivated      Key = "message_admin_payment_not_activated"
	MessageStatusOverview                Key = "message_status_overview"
	MessageRevenueOverview               Key = "message_revenue_overview"
	MessagePurchasesOverview             Key = "message_purchases_overview"
	MessagePromptSendCode                Key = "message_prompt_send_code"
	MessageSendReferenceFirst            Key = "message_send_reference_first"
	MessageSendGiftCodeDirect            Key = "message_send_gift_code_direct"
	MessageGiftCodeBeforeVerify          Key = "message_gift_code_before_verify"
	MessageChoosePaymentMethod           Key = "message_choose_payment_method"
	MessageTONPaymentInstructions        Key = "message_ton_payment_instructions"
	MessageTONPaymentMissingConfig       Key = "message_ton_payment_missing_config"
	MessageTONPaymentNotFound            Key = "message_ton_payment_not_found"
	MessageTONPaymentExpired             Key = "message_ton_payment_expired"
	MessageUSDTPaymentInstructions       Key = "message_usdt_payment_instructions"
	MessageUSDTPaymentMissingConfig      Key = "message_usdt_payment_missing_config"
	MessageUSDTPaymentNotFound           Key = "message_usdt_payment_not_found"
	MessageUSDTPaymentExpired            Key = "message_usdt_payment_expired"
	MessageGiftCardPaymentMissingConfig  Key = "message_gift_card_payment_missing_config"
	MessageStarsPaymentMissingConfig     Key = "message_stars_payment_missing_config"
	MessageStarsInvoiceTitle             Key = "message_stars_invoice_title"
	MessageStarsInvoiceDescription       Key = "message_stars_invoice_description"
	MessageStarsPreCheckoutFailed        Key = "message_stars_pre_checkout_failed"
	MessagePaymentMethodComingSoon       Key = "message_payment_method_coming_soon"
)

var messages = map[Key]map[Lang]string{
	MessageWelcome: {
		AR: "أهلاً بك" + menuDivider + "اختر الخطة المناسبة لك.",
		DE: "Willkommen" + menuDivider + "Wähle das passende Abonnement.",
		EN: "Welcome" + menuDivider + "Choose the subscription plan that fits you.",
		ES: "Bienvenido" + menuDivider + "Elige el plan de suscripción adecuado.",
		FR: "Bienvenue" + menuDivider + "Choisissez l'abonnement qui vous convient.",
	},
	MessagePromoDescription: {
		AR: "احصل على وصول كامل إلى أرشيف ضخم يضم مئات الصور والفيديوهات الحصرية والنادرة لأقدام مشاهير العرب، بحر من المحتوى المميز والحصري، لقطات وصور يصعب العثور عليها في أي مكان آخر.",
		DE: "Dieses Werbevideo gibt einen kurzen Überblick über den Dienst.",
		EN: "This promotional video gives a quick overview of the service.",
		ES: "Este vídeo promocional ofrece un resumen rápido del servicio.",
		FR: "Cette vidéo promotionnelle présente rapidement le service.",
	},
	MessageLandingPageTitle: {
		AR: "صفحة البداية" + menuDivider + "اختر ما تريد تحديثه.",
		DE: "Startseite" + menuDivider + "Wähle aus, was du aktualisieren möchtest.",
		EN: "Landing page" + menuDivider + "Choose what you want to update.",
		ES: "Página de inicio" + menuDivider + "Elige lo que quieres actualizar.",
		FR: "Page d'accueil" + menuDivider + "Choisissez ce que vous souhaitez modifier.",
	},
	MessageLandingPageDescriptionPrompt: {
		AR: "أرسل وصف صفحة البداية الذي سيظهر للمستخدمين. سنكتشف لغة النص تلقائيًا ونترجمه إلى جميع اللغات المدعومة.",
		DE: "Sende die Startseitenbeschreibung. Die Sprache wird erkannt und der Text automatisch in alle unterstützten Sprachen übersetzt.",
		EN: "Send the landing page description shown to users. Its language will be detected and translated into every supported language automatically.",
		ES: "Envía la descripción de inicio. Detectaremos el idioma y la traduciremos automáticamente a todos los idiomas compatibles.",
		FR: "Envoyez la description d'accueil. Sa langue sera détectée et le texte traduit automatiquement dans toutes les langues prises en charge.",
	},
	MessageCurrentLandingPageDescription: {
		AR: "وصف صفحة البداية الحالي",
		DE: "Aktuelle Startseitenbeschreibung",
		EN: "Current landing page description",
		ES: "Descripción actual de la página de inicio",
		FR: "Description actuelle de la page d'accueil",
	},
	MessageLinkFallback: {
		AR: "هذا هو الرابط الحالي:\n%s",
		DE: "Hier ist der aktuelle Link:\n%s",
		EN: "Here is the current link:\n%s",
		ES: "Este es el enlace actual:\n%s",
		FR: "Voici le lien actuel :\n%s",
	},
	MessageAdminOnly: {
		AR: "هذا القسم خاص بالإدارة فقط.",
		DE: "Dieser Bereich ist nur für Administratoren.",
		EN: "This section is for admins only.",
		ES: "Esta sección es solo para administradores.",
		FR: "Cette section est réservée aux administrateurs.",
	},
	MessageAdminMenu: {
		AR: "لوحة الإدارة" + menuDivider + "اختر ما تريد إدارته.",
		DE: "Admin-Bereich" + menuDivider + "Wähle aus, was du verwalten möchtest.",
		EN: "Admin panel" + menuDivider + "Choose what you want to manage.",
		ES: "Panel de administración" + menuDivider + "Elige lo que quieres gestionar.",
		FR: "Panneau d'administration" + menuDivider + "Choisissez ce que vous souhaitez gérer.",
	},
	MessageOverviewPlaceholder: {
		AR: "سيتم ربط نظرة الاشتراكات هنا بعد إضافة نظام الاشتراكات.",
		DE: "Die Abonnementübersicht wird hier angezeigt.",
		EN: "Subscription overview will be connected here after the subscription system is added.",
		ES: "El resumen de suscripciones aparecerá aquí.",
		FR: "La vue des abonnements apparaîtra ici.",
	},
	MessageRevenuePlaceholder: {
		AR: "سيتم ربط الإيرادات هنا بعد إضافة الدفع.",
		DE: "Die Einnahmen werden hier angezeigt.",
		EN: "Revenue will be connected here after payment is added.",
		ES: "Los ingresos aparecerán aquí.",
		FR: "Les revenus apparaîtront ici.",
	},
	MessagePurchasesPlaceholder: {
		AR: "سيتم ربط المشتريات هنا بعد إضافة الدفع.",
		DE: "Die Käufe werden hier angezeigt.",
		EN: "Purchases will be connected here after payment is added.",
		ES: "Las compras aparecerán aquí.",
		FR: "Les achats apparaîtront ici.",
	},
	MessageVideosPlaceholder: {
		AR: "إدارة الفيديوهات" + menuDivider + "اختر الفيديو الذي تريد تحديثه.",
		DE: "Videoverwaltung" + menuDivider + "Wähle das zu aktualisierende Video.",
		EN: "Video management" + menuDivider + "Choose the video you want to update.",
		ES: "Gestión de vídeos" + menuDivider + "Elige el vídeo que quieres actualizar.",
		FR: "Gestion des vidéos" + menuDivider + "Choisissez la vidéo à mettre à jour.",
	},
	MessageSubscriptionOptions: {
		AR: "خيارات الاشتراك" + menuDivider + "اختر الخطة التي تريد تعديل خياراتها.",
		DE: "Abonnementoptionen" + menuDivider + "Wähle den zu bearbeitenden Plan.",
		EN: "Subscription options" + menuDivider + "Choose the plan you want to update.",
		ES: "Opciones de suscripción" + menuDivider + "Elige el plan que quieres actualizar.",
		FR: "Options d'abonnement" + menuDivider + "Choisissez l'abonnement à modifier.",
	},
	MessagePlanSubscriptionOptions: {
		AR: "خيارات %s" + menuDivider + "سعر بطاقة الهدية: %s\nالسعر بالنجوم: %s\nسعر عملة USDT: %s\nرابط متجر الهدية:\n%s",
		DE: "%s Optionen" + menuDivider + "Geschenkkartenpreis: %s\nStars-Preis: %s\nUSDT-Kryptopreis: %s\nShop-Link:\n%s",
		EN: "%s options" + menuDivider + "Gift Card Price: %s\nStars Price: %s\nCrypto USDT Price: %s\nGift store link:\n%s",
		ES: "Opciones de %s" + menuDivider + "Precio de tarjeta regalo: %s\nPrecio en Stars: %s\nPrecio cripto USDT: %s\nEnlace de tienda:\n%s",
		FR: "Options %s" + menuDivider + "Prix de la carte cadeau : %s\nPrix en Stars : %s\nPrix crypto USDT : %s\nLien boutique :\n%s",
	},
	MessageManualLinksTitle: {
		AR: "روابط البيع اليدوي" + menuDivider + "اختر مدة الاشتراك لإنشاء رابط بيع يدوي. الرابط صالح لأول مستخدم يدخل منه فقط.",
		DE: "Manuelle Verkaufslinks" + menuDivider + "Wähle eine Laufzeit. Der Link gilt nur für die erste Person, die ihn verwendet.",
		EN: "Manual Sale Links" + menuDivider + "Choose a subscription duration to create a manual sale link. The link is valid for the first user who joins through it only.",
		ES: "Enlaces de venta manual" + menuDivider + "Elige una duración. El enlace solo es válido para la primera persona que lo use.",
		FR: "Liens de vente manuelle" + menuDivider + "Choisissez une durée. Le lien est réservé à la première personne qui l'utilise.",
	},
	MessageManualLinkCreated: {
		AR: "روابط البيع اليدوي" + menuDivider + "رابط بيع يدوي لاشتراك %s:\n<code>%s</code>\n\nعند دخول أول مستخدم من هذا الرابط سيتم تسجيل مدة الاشتراك من وقت دخوله.",
		DE: "Manuelle Verkaufslinks" + menuDivider + "Verkaufslink für %s:\n<code>%s</code>\n\nDie Laufzeit beginnt beim Beitritt der ersten Person.",
		EN: "Manual Sale Links" + menuDivider + "Manual sale link for %s:\n<code>%s</code>\n\nWhen the first user joins through this link, the subscription duration will start from their join time.",
		ES: "Enlaces de venta manual" + menuDivider + "Enlace de venta para %s:\n<code>%s</code>\n\nLa duración comienza cuando entra la primera persona.",
		FR: "Liens de vente manuelle" + menuDivider + "Lien de vente pour %s :\n<code>%s</code>\n\nLa durée commence à l'arrivée de la première personne.",
	},
	MessageManualLinkFailed: {
		AR: "روابط البيع اليدوي" + menuDivider + "تعذر إنشاء رابط البيع اليدوي. حاول مرة أخرى.",
		DE: "Manuelle Verkaufslinks" + menuDivider + "Der Link konnte nicht erstellt werden. Versuche es erneut.",
		EN: "Manual Sale Links" + menuDivider + "Could not create the manual sale link. Try again.",
		ES: "Enlaces de venta manual" + menuDivider + "No se pudo crear el enlace. Inténtalo de nuevo.",
		FR: "Liens de vente manuelle" + menuDivider + "Impossible de créer le lien. Réessayez.",
	},
	MessageLanguagesTitle: {
		AR: "اللغات" + menuDivider + "اختر لغتك.",
		DE: "Sprachen" + menuDivider + "Wähle deine Sprache.",
		EN: "Languages" + menuDivider + "Choose your language.",
		ES: "Idiomas" + menuDivider + "Elige tu idioma.",
		FR: "Langues" + menuDivider + "Choisissez votre langue.",
	},
	MessageSettingsTitle: {
		AR: "الإعدادات" + menuDivider + "اختر ما تريد تحديثه.",
		DE: "Einstellungen" + menuDivider + "Wähle aus, was du ändern möchtest.",
		EN: "Settings" + menuDivider + "Choose what you want to update.",
		ES: "Ajustes" + menuDivider + "Elige lo que quieres actualizar.",
		FR: "Paramètres" + menuDivider + "Choisissez ce que vous souhaitez modifier.",
	},
	MessageGuidedImagesTitle: {
		AR: "الصور الإرشادية" + menuDivider + "اختر الصورة الإرشادية التي تريد تحديثها.",
		DE: "Anleitungsbilder" + menuDivider + "Wähle das zu aktualisierende Bild.",
		EN: "Guided images" + menuDivider + "Choose the guided image you want to update.",
		ES: "Imágenes de guía" + menuDivider + "Elige la imagen que quieres actualizar.",
		FR: "Images d'aide" + menuDivider + "Choisissez l'image à mettre à jour.",
	},
	MessageLanguageUpdatedAR: {
		AR: "تم ضبط اللغة الافتراضية على العربية.",
		DE: "Standardsprache wurde auf Arabisch gesetzt.",
		EN: "Default language was set to Arabic.",
		ES: "El idioma predeterminado se cambió a árabe.",
		FR: "La langue par défaut est maintenant l'arabe.",
	},
	MessageLanguageUpdatedEN: {
		AR: "تم ضبط اللغة الافتراضية على الإنجليزية.",
		DE: "Standardsprache wurde auf Englisch gesetzt.",
		EN: "Default language was set to English.",
		ES: "El idioma predeterminado se cambió a inglés.",
		FR: "La langue par défaut est maintenant l'anglais.",
	},
	MessageLanguageUpdated: {
		AR: "✅ تم تحديث اللغة.",
		DE: "✅ Sprache aktualisiert.",
		EN: "✅ Language updated.",
		ES: "✅ Idioma actualizado.",
		FR: "✅ Langue mise à jour.",
	},
	MessageDescriptionTranslated: {
		AR: "✅ تم حفظ الوصف لجميع اللغات المدعومة.",
		DE: "✅ Beschreibung für alle unterstützten Sprachen gespeichert.",
		EN: "✅ Description saved for every supported language.",
		ES: "✅ Descripción guardada para todos los idiomas compatibles.",
		FR: "✅ Description enregistrée pour toutes les langues prises en charge.",
	},
	MessageDescriptionTranslationFailed: {
		AR: "تعذرت ترجمة الوصف الآن، لذلك لم يتم حفظ أي تغييرات. حاول مرة أخرى لاحقًا.",
		DE: "Die Beschreibung konnte nicht übersetzt werden; es wurden keine Änderungen gespeichert. Versuche es später erneut.",
		EN: "The description could not be translated, so no changes were saved. Please try again later.",
		ES: "No se pudo traducir la descripción, por lo que no se guardó ningún cambio. Inténtalo más tarde.",
		FR: "La description n'a pas pu être traduite; aucune modification n'a été enregistrée. Réessayez plus tard.",
	},
	MessageSubscriptionExpired: {
		AR: "انتهى اشتراكك وتمت إزالتك من القناة. شكرًا لدعمك.",
		DE: "Dein Abonnement ist beendet und du wurdest aus dem Kanal entfernt. Danke für deine Unterstützung.",
		EN: "Your subscription ended and you were removed from the channel. Thank you for your support.",
		ES: "Tu suscripción terminó y fuiste eliminado del canal. Gracias por tu apoyo.",
		FR: "Votre abonnement est terminé et vous avez été retiré du canal. Merci pour votre soutien.",
	},
	MessageVisitsTitle: {
		AR: "إحصائيات الزيارات" + menuDivider + "إجمالي /start: %d\nعدد المستخدمين الفريدين: %d",
		DE: "Besucherstatistik" + menuDivider + "Gesamte /start-Aufrufe: %d\nEindeutige Benutzer: %d",
		EN: "Visits analytics" + menuDivider + "Total /start: %d\nUnique users: %d",
		ES: "Analíticas de visitas" + menuDivider + "Total de /start: %d\nUsuarios únicos: %d",
		FR: "Statistiques de visites" + menuDivider + "Total /start : %d\nUtilisateurs uniques : %d",
	},
	MessagePromoVideoMissing: {
		AR: "لم يتم ضبط الفيديو الترويجي بعد. هذه رسالة تجريبية مكانه.",
		DE: "Das Werbevideo ist noch nicht eingerichtet. Dies ist eine vorübergehende Ersatznachricht.",
		EN: "The promotional video is not configured yet. This is a temporary fallback message.",
		ES: "El vídeo promocional aún no está configurado. Este es un mensaje temporal.",
		FR: "La vidéo promotionnelle n'est pas encore configurée. Ceci est un message temporaire.",
	},
	MessageSendPromoVideo: {
		AR: "أرسل الآن الفيديو الترويجي في هذه المحادثة.",
		DE: "Sende jetzt das Werbevideo in diesem Chat.",
		EN: "Send the promotional video in this chat now.",
		ES: "Envía ahora el vídeo promocional en este chat.",
		FR: "Envoyez maintenant la vidéo promotionnelle dans ce chat.",
	},
	MessageSendVerificationImage: {
		AR: "أرسل الآن صورة توضح كود التحقق في هذه المحادثة.",
		DE: "Sende jetzt das Bild zum Verifizierungscode.",
		EN: "Send the image that explains the verification code in this chat now.",
		ES: "Envía ahora la imagen que explica el código de verificación.",
		FR: "Envoyez maintenant l'image expliquant le code de vérification.",
	},
	MessageSendGiftCodeImage: {
		AR: "أرسل الآن صورة توضح كود الهدية في هذه المحادثة.",
		DE: "Sende jetzt das Bild zum Geschenkcode.",
		EN: "Send the image that explains the gift/redeem code in this chat now.",
		ES: "Envía ahora la imagen que explica el código regalo.",
		FR: "Envoyez maintenant l'image expliquant le code cadeau.",
	},
	MessageSendPlanPrice: {
		AR: "أرسل المبلغ المطلوب الجديد بالدولار لهذه الخطة. مثال: 25",
		DE: "Sende den neuen erforderlichen Dollarbetrag für diesen Plan. Beispiel: 25",
		EN: "Send the new required dollar amount for this plan. Example: 25",
		ES: "Envía el nuevo importe requerido en dólares para este plan. Ejemplo: 25",
		FR: "Envoyez le nouveau montant requis en dollars pour cet abonnement. Exemple : 25",
	},
	MessageSendPlanStarsPrice: {
		AR: "أرسل السعر الجديد بنجوم تيليجرام لهذه الخطة. مثال: 500",
		DE: "Sende den neuen Preis in Telegram Stars. Beispiel: 500",
		EN: "Send the new Telegram Stars price for this plan. Example: 500",
		ES: "Envía el nuevo precio en Telegram Stars. Ejemplo: 500",
		FR: "Envoyez le nouveau prix en Telegram Stars. Exemple : 500",
	},
	MessageSendPlanGramPrice: {
		AR: "أرسل سعر Gram الجديد لهذه الخطة. مثال: 1.5",
		DE: "Sende den neuen Gram-Preis für diesen Plan. Beispiel: 1.5",
		EN: "Send the new Gram price for this plan. Example: 1.5",
		ES: "Envía el nuevo precio en Gram para este plan. Ejemplo: 1.5",
		FR: "Envoyez le nouveau prix en Gram pour cet abonnement. Exemple : 1.5",
	},
	MessageSendPlanUSDTPrice: {
		AR: "أرسل سعر USDT الجديد لهذه الخطة. مثال: 25", DE: "Sende den neuen USDT-Preis für diesen Plan. Beispiel: 25", EN: "Send the new USDT price for this plan. Example: 25", ES: "Envía el nuevo precio USDT para este plan. Ejemplo: 25", FR: "Envoyez le nouveau prix USDT pour cet abonnement. Exemple : 25",
	},
	MessageGiftCardCredentialsRequired: {
		AR: "⚠️ اضبط بيانات اعتماد بطاقة الهدايا، ثم عيّنها إلى هذا البوت ضمن My Bots.", DE: "⚠️ Richte die Geschenkkarten-Zugangsdaten ein und weise sie dann diesem Bot unter My Bots zu.", EN: "⚠️ Set up your Gift Card credentials, then assign them to this bot under My Bots.", ES: "⚠️ Configura las credenciales de tarjetas regalo y asígnalas a este bot en My Bots.", FR: "⚠️ Configurez les identifiants de carte cadeau, puis attribuez-les à ce bot dans My Bots.",
	},
	MessageUSDTCredentialsRequired: {
		AR: "⚠️ اضبط بيانات اعتماد محفظة Telegram، ثم عيّنها إلى هذا البوت ضمن My Bots.", DE: "⚠️ Richte die Telegram-Wallet-Zugangsdaten ein und weise sie dann diesem Bot unter My Bots zu.", EN: "⚠️ Set up your Telegram Wallet credentials, then assign them to this bot under My Bots.", ES: "⚠️ Configura las credenciales de Telegram Wallet y asígnalas a este bot en My Bots.", FR: "⚠️ Configurez les identifiants Telegram Wallet, puis attribuez-les à ce bot dans My Bots.",
	},
	MessageSendGiftStoreLink: {
		AR: "أرسل رابط متجر بطاقة هدايا واحداً. يمكنك استخدام الصيغة: اسم المتجر | https://example.com",
		DE: "Sende einen Geschenkkarten-Shop-Link. Format: Shopname | https://example.com",
		EN: "Send one Gift Card store link. Format: Store name | https://example.com",
		ES: "Envía un enlace de tienda. Formato: Nombre | https://example.com",
		FR: "Envoyez un lien de boutique. Format : Nom | https://example.com",
	},
	MessageManageGiftStoreLinks: {
		AR: "روابط متاجر بطاقات الهدايا لخطة %s\n\n%s\n\nأضف روابط جديدة أو احذف رابطاً محفوظاً.",
		DE: "Geschenkkarten-Shops für %s\n\n%s\n\nFüge Links hinzu oder lösche einen gespeicherten Link.",
		EN: "Gift Card store links for %s\n\n%s\n\nAdd a new link or delete a saved link.",
		ES: "Enlaces de tiendas para %s\n\n%s\n\nAñade un enlace o elimina uno guardado.",
		FR: "Liens des boutiques pour %s\n\n%s\n\nAjoutez un lien ou supprimez un lien enregistré.",
	},
	MessageInvalidGiftStoreLinks: {
		AR: "أرسل من 1 إلى 8 روابط صحيحة تبدأ بـ https:// أو http://، رابطاً واحداً في كل سطر.",
		DE: "Sende 1 bis 8 gültige Links, die mit https:// oder http:// beginnen – einen pro Zeile.",
		EN: "Send 1 to 8 valid links beginning with https:// or http://, one per line.",
		ES: "Envía entre 1 y 8 enlaces válidos que empiecen por https:// o http://, uno por línea.",
		FR: "Envoyez de 1 à 8 liens valides commençant par https:// ou http://, un par ligne.",
	},
	MessageGiftCardDescription: {
		AR: "الدفع ببطاقة الهدية\n\nنقبل فقط بطاقات هدايا Binance بعملة %s.\n\nشاهد الفيديو لتفهم كيف تتم العملية. الأمر سهل جدًا.\n\nبمجرد إرسال كود الهدية بنجاح ستحصل على رابط الانضمام إلى القناة الخاصة.",
		DE: "Zahlung per Geschenkkarte\n\nWir akzeptieren nur Binance-Geschenkkarten in %s.\n\nDas Video erklärt den einfachen Ablauf.\n\nNach erfolgreicher Eingabe erhältst du den Einladungslink zum privaten Kanal.",
		EN: "Gift card payment\n\nWe only accept Binance %s gift cards.\n\nWatch the video to understand how the process works. It is simple.\n\nOnce the gift code is submitted successfully, you will receive the private channel invite link.",
		ES: "Pago con tarjeta regalo\n\nSolo aceptamos tarjetas regalo Binance en %s.\n\nMira el vídeo para entender el sencillo proceso.\n\nTras enviar correctamente el código recibirás el enlace del canal privado.",
		FR: "Paiement par carte cadeau\n\nNous acceptons uniquement les cartes-cadeaux Binance en %s.\n\nRegardez la vidéo pour comprendre la procédure.\n\nAprès l'envoi du code, vous recevrez le lien du canal privé.",
	},
	MessageGiftCardPaymentDetails: {
		AR: "المبلغ المطلوب: %s $\n\nيمكنك شراء بطاقة الهدايا من أحد هذه المتاجر:\n%s",
		DE: "Benötigter Betrag: %s $\n\nDu kannst die Geschenkkarte in einem dieser Shops kaufen:\n%s",
		EN: "Required amount: %s $\n\nYou can buy the Gift Card from one of these stores:\n%s",
		ES: "Importe requerido: %s $\n\nPuedes comprar la tarjeta en una de estas tiendas:\n%s",
		FR: "Montant requis : %s $\n\nVous pouvez acheter la carte dans l'une de ces boutiques :\n%s",
	},
	MessageGiftCardPaymentNoStores: {
		AR: "المبلغ المطلوب: %s $\n\nلم يتم إعداد روابط متاجر بطاقات الهدايا بعد.",
		DE: "Benötigter Betrag: %s $\n\nEs wurden noch keine Geschenkkarten-Shops eingerichtet.",
		EN: "Required amount: %s $\n\nGift Card store links have not been configured yet.",
		ES: "Importe requerido: %s $\n\nAún no se han configurado enlaces de tiendas de tarjetas.",
		FR: "Montant requis : %s $\n\nAucun lien de boutique de cartes n'a encore été configuré.",
	},
	MessageSubscriptionOptionSaved: {
		AR: "تم حفظ خيار الاشتراك.",
		DE: "Abonnementoption gespeichert.",
		EN: "Subscription option saved.",
		ES: "Opción de suscripción guardada.",
		FR: "Option d'abonnement enregistrée.",
	},
	MessageVideoSavedPromo: {
		AR: "تم حفظ الفيديو الترويجي.",
		DE: "Werbevideo gespeichert.",
		EN: "Promotional video saved.",
		ES: "Vídeo promocional guardado.",
		FR: "Vidéo promotionnelle enregistrée.",
	},
	MessageImageSavedVerification: {
		AR: "تم حفظ صورة كود التحقق.",
		DE: "Bild zum Verifizierungscode gespeichert.",
		EN: "Verification code image saved.",
		ES: "Imagen del código de verificación guardada.",
		FR: "Image du code de vérification enregistrée.",
	},
	MessageImageSavedGiftCode: {
		AR: "تم حفظ صورة كود الهدية.",
		DE: "Bild zum Geschenkcode gespeichert.",
		EN: "Gift/redeem code image saved.",
		ES: "Imagen del código regalo guardada.",
		FR: "Image du code cadeau enregistrée.",
	},
	MessageExpectedVideo: {
		AR: "المطلوب الآن إرسال فيديو فقط.",
		DE: "Jetzt wird ein Video erwartet.",
		EN: "A video is expected now.",
		ES: "Ahora se espera un vídeo.",
		FR: "Une vidéo est attendue maintenant.",
	},
	MessageExpectedImage: {
		AR: "المطلوب الآن إرسال صورة فقط. يمكنك الإلغاء أو الرجوع من الأزرار بالأسفل.",
		DE: "Jetzt wird ein Bild erwartet. Du kannst den Vorgang unten abbrechen.",
		EN: "An image is expected now. You can cancel or go back using the buttons below.",
		ES: "Ahora se espera una imagen. Puedes cancelar o volver con los botones.",
		FR: "Une image est attendue. Vous pouvez annuler ou revenir avec les boutons.",
	},
	MessageFlowCancelled: {
		AR: "تم إلغاء العملية.",
		DE: "Vorgang abgebrochen.",
		EN: "Flow cancelled.",
		ES: "Proceso cancelado.",
		FR: "Opération annulée.",
	},
	MessagePlanAmountMissing: {
		AR: "لم يتم ضبط سعر هذه الخطة بعد.",
		DE: "Für diesen Plan wurde noch kein Preis eingerichtet.",
		EN: "This plan price is not configured yet.",
		ES: "El precio de este plan aún no está configurado.",
		FR: "Le prix de cet abonnement n'est pas encore configuré.",
	},
	MessageReferenceInvalid: {
		AR: "⚠️ تعذر التحقق من كود التحقق.\n\n🔢 تأكد من إرسال كود التحقق المكوّن من 16 رقمًا، ثم أرسله هنا مرة أخرى.\n\nمثال:\n1234567890123456\n\n🎁 إذا لم يكن كود التحقق متاحًا لديك، يمكنك الانتقال لإرسال كود الهدية من الزر بالأسفل.",
		DE: "⚠️ Verifizierung fehlgeschlagen.\n\nSende den 16-stelligen Zahlencode erneut.\nBeispiel:\n1234567890123456\n\nOhne Code kannst du unten zum Geschenkcode wechseln.",
		EN: "⚠️ Could not verify the verification code.\n\n🔢 Make sure you sent the 16-digit verification code, then send it here again.\n\nExample:\n1234567890123456\n\n🎁 If you do not have the verification code, you can move to sending the gift code using the button below.",
		ES: "⚠️ No se pudo verificar.\n\nEnvía de nuevo el código de 16 dígitos.\nEjemplo:\n1234567890123456\n\nSin código, usa el botón para enviar el código regalo.",
		FR: "⚠️ Vérification impossible.\n\nRenvoyez le code à 16 chiffres.\nExemple :\n1234567890123456\n\nSans code, utilisez le bouton pour envoyer le code cadeau.",
	},
	MessageCodeInvalid: {
		AR: "الكود الذي أرسلته غير صالح.\n\nكود التحقق يجب أن يتكوّن من 16 رقمًا.\nمثال:\n1234567890123456\n\nكود الهدية يجب أن يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		DE: "Ungültiger Code.\n\nVerifizierung: 16 Ziffern, z. B. 1234567890123456\n\nGeschenkcode: 16 Buchstaben und Zahlen, z. B. A1B2C3D4E5F6G7H8",
		EN: "The code you sent is not valid.\n\nThe verification code must be 16 digits.\nExample:\n1234567890123456\n\nThe gift code must be 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
		ES: "Código no válido.\n\nVerificación: 16 dígitos, p. ej. 1234567890123456\n\nCódigo regalo: 16 letras y números, p. ej. A1B2C3D4E5F6G7H8",
		FR: "Code invalide.\n\nVérification : 16 chiffres, ex. 1234567890123456\n\nCode cadeau : 16 lettres et chiffres, ex. A1B2C3D4E5F6G7H8",
	},
	MessageVerificationCodeInvalid: {
		AR: "⚠️ الكود الذي أرسلته غير صالح.\n\n🔢 يرجى إرسال كود التحقق الصحيح المكوّن من 16 رقمًا هنا مباشرة.\nمثال:\n1234567890123456\n\n🎁 إذا لم يكن كود التحقق متاحًا لديك، يمكنك الانتقال لإرسال كود الهدية من الزر بالأسفل.",
		DE: "⚠️ Ungültiger Code. Sende den korrekten 16-stelligen Zahlencode.\nBeispiel:\n1234567890123456\n\nOhne Code kannst du unten wechseln.",
		EN: "⚠️ The code you sent is not valid.\n\n🔢 Please send the correct 16-digit verification code here directly.\nExample:\n1234567890123456\n\n🎁 If you do not have the verification code, you can move to sending the gift code using the button below.",
		ES: "⚠️ Código no válido. Envía el código correcto de 16 dígitos.\nEjemplo:\n1234567890123456\n\nSin código, usa el botón inferior.",
		FR: "⚠️ Code invalide. Envoyez le bon code à 16 chiffres.\nExemple :\n1234567890123456\n\nSans code, utilisez le bouton ci-dessous.",
	},
	MessageGiftCodeInvalid: {
		AR: "⚠️ الكود الذي أرسلته غير صالح.\n\n🎁 يرجى إرسال كود الهدية المكوّن من 16 خانة من الأحرف والأرقام هنا مباشرة.\nمثال:\nA1B2C3D4E5F6G7H8",
		DE: "⚠️ Ungültiger Code. Sende den 16-stelligen Geschenkcode aus Buchstaben und Zahlen.\nBeispiel:\nA1B2C3D4E5F6G7H8",
		EN: "⚠️ The code you sent is not valid.\n\n🎁 Please send the 16-character gift code here directly.\nExample:\nA1B2C3D4E5F6G7H8",
		ES: "⚠️ Código no válido. Envía el código regalo de 16 caracteres.\nEjemplo:\nA1B2C3D4E5F6G7H8",
		FR: "⚠️ Code invalide. Envoyez le code cadeau de 16 caractères.\nExemple :\nA1B2C3D4E5F6G7H8",
	},
	MessageInvalidLimitHit: {
		AR: "تم تجاوز عدد المحاولات غير الصحيحة. يرجى المحاولة مرة أخرى غدًا أو التواصل معنا برسالة مباشرة.",
		DE: "Zu viele Fehlversuche. Versuche es morgen erneut oder kontaktiere uns.",
		EN: "Too many incorrect attempts. Please try again tomorrow or contact us directly.",
		ES: "Demasiados intentos incorrectos. Inténtalo mañana o contáctanos.",
		FR: "Trop de tentatives incorrectes. Réessayez demain ou contactez-nous.",
	},
	MessageVerifyLimitHit: {
		AR: "تم إيقاف التحقق مؤقتًا بعد محاولتين غير صحيحتين. يمكنك المحاولة مرة أخرى بعد ساعة، أو التواصل معنا برسالة مباشرة.",
		DE: "Die Verifizierung wurde nach zwei Fehlversuchen für eine Stunde pausiert. Du kannst uns auch kontaktieren.",
		EN: "Verification is temporarily paused after two incorrect attempts. You can try again after 1 hour, or contact us directly.",
		ES: "La verificación se pausó una hora tras dos intentos fallidos. También puedes contactarnos.",
		FR: "La vérification est suspendue une heure après deux échecs. Vous pouvez aussi nous contacter.",
	},
	MessageUnsupportedToken: {
		AR: "الكود صالح لكن نوع العملة هو %s. نقبل فقط بطاقات Binance بعملة %s. تواصل معنا برسالة مباشرة لحل المشكلة.",
		DE: "Der Code ist gültig, aber die Währung ist %s. Wir akzeptieren nur Binance-Geschenkkarten in %s. Kontaktiere uns.",
		EN: "The code is valid, but its currency is %s. We only accept Binance %s gift cards. Contact us directly to solve it.",
		ES: "El código es válido, pero la moneda es %s. Solo aceptamos tarjetas regalo Binance en %s. Contáctanos.",
		FR: "Le code est valide, mais la devise est %s. Nous acceptons uniquement les cartes-cadeaux Binance en %s. Contactez-nous.",
	},
	MessageAmountTooLow: {
		AR: "قيمة البطاقة هي %s %s، وهي أقل من المبلغ المطلوب %s $. تواصل معنا برسالة مباشرة لحل المشكلة.",
		DE: "Der Kartenwert von %s %s liegt unter dem erforderlichen Betrag von %s $. Kontaktiere uns.",
		EN: "The card value is %s %s, which is lower than the required amount of %s $. Contact us directly to solve it.",
		ES: "El valor de la tarjeta es %s %s, inferior al importe requerido de %s $. Contáctanos.",
		FR: "La valeur de la carte est de %s %s, inférieure au montant requis de %s $. Contactez-nous.",
	},
	MessageSendRedeemCode: {
		AR: "✅ تم التحقق من كود التحقق بنجاح.\n\nالعملة: %s\nالمبلغ: %s %s\n\nيرجى إرسال كود الهدية المرتبط بهذه البطاقة الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		DE: "✅ Verifizierung bestätigt.\n\nWährung: %s\nBetrag: %s %s\n\nSende jetzt den 16-stelligen Geschenkcode.\nBeispiel:\nA1B2C3D4E5F6G7H8",
		EN: "✅ Verification code confirmed.\n\nCurrency: %s\nAmount: %s %s\n\nPlease send the related gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
		ES: "✅ Verificación confirmada.\n\nMoneda: %s\nImporte: %s %s\n\nEnvía ahora el código regalo de 16 caracteres.\nEjemplo:\nA1B2C3D4E5F6G7H8",
		FR: "✅ Vérification confirmée.\n\nDevise : %s\nMontant : %s %s\n\nEnvoyez le code cadeau de 16 caractères.\nExemple :\nA1B2C3D4E5F6G7H8",
	},
	MessageRedeemSuccess: {
		AR: "✅ تم تأكيد الدفع بنجاح.\n\n🔗 رابط الانضمام إلى القناة الخاصة:\n%s\n\nاضغط على الرابط، ثم اطلب الانضمام إلى القناة. ستتم الموافقة على طلبك فورًا. بعد ذلك، اضغط على الرابط مرة أخرى لفتح القناة.\n\n📅 الاشتراك صالح حتى:\n%s\n\nشكرًا لدعمك.",
		DE: "✅ Zahlung bestätigt.\n\n🔗 Einladungslink zum privaten Kanal:\n%s\n\nÖffne den Link und stelle eine Beitrittsanfrage. Nach der Bestätigung kannst du den Kanal öffnen.\n\n📅 Gültig bis:\n%s\n\nDanke für deine Unterstützung.",
		EN: "✅ Payment confirmed successfully.\n\n🔗 Private channel invite link:\n%s\n\nClick the link, then request to join the channel. Your request will be approved immediately. After that, click the link again to open the channel.\n\n📅 Subscription valid until:\n%s\n\nThank you for your support.",
		ES: "✅ Pago confirmado.\n\n🔗 Enlace al canal privado:\n%s\n\nAbre el enlace y solicita unirte al canal. Tras aprobarse podrás abrirlo.\n\n📅 Válido hasta:\n%s\n\nGracias por tu apoyo.",
		FR: "✅ Paiement confirmé.\n\n🔗 Lien du canal privé :\n%s\n\nOuvrez le lien et demandez à rejoindre le canal. Après validation, vous pourrez l'ouvrir.\n\n📅 Valide jusqu'au :\n%s\n\nMerci pour votre soutien.",
	},
	MessageActiveSubscriptionLink: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ اشتراكك لا يزال فعالاً.\n\n🔗 رابط جديد للانضمام إلى القناة الخاصة:\n%s\n\nاضغط على الرابط، ثم اطلب الانضمام إلى القناة. ستتم الموافقة على طلبك فورًا. بعد ذلك، اضغط على الرابط مرة أخرى لفتح القناة.\n\n📅 الاشتراك صالح حتى:\n%s",
		DE: "👤 Abonnement verwalten" + menuDivider + "✅ Dein Abonnement ist aktiv.\n\n🔗 Neuer Einladungslink:\n%s\n\nStelle über den Link eine Beitrittsanfrage.\n\n📅 Gültig bis:\n%s",
		EN: "👤 Manage Subscription" + menuDivider + "✅ Your subscription is still active.\n\n🔗 New private channel invite link:\n%s\n\nClick the link, then request to join the channel. Your request will be approved immediately. After that, click the link again to open the channel.\n\n📅 Subscription valid until:\n%s",
		ES: "👤 Gestionar suscripción" + menuDivider + "✅ Tu suscripción sigue activa.\n\n🔗 Nuevo enlace al canal privado:\n%s\n\nSolicita unirte usando el enlace.\n\n📅 Válida hasta:\n%s",
		FR: "👤 Gérer l'abonnement" + menuDivider + "✅ Votre abonnement est toujours actif.\n\n🔗 Nouveau lien du canal privé :\n%s\n\nDemandez à rejoindre le canal avec ce lien.\n\n📅 Valide jusqu'au :\n%s",
	},
	MessageActiveSubscriptionInside: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ اشتراكك لا يزال فعالاً وأنت موجود بالفعل داخل القناة الخاصة.\n\n📅 الاشتراك صالح حتى:\n%s",
		DE: "👤 Abonnement verwalten" + menuDivider + "✅ Dein Abonnement ist aktiv und du bist bereits im privaten Kanal.\n\n📅 Gültig bis:\n%s",
		EN: "👤 Manage Subscription" + menuDivider + "✅ Your subscription is still active and you are already inside the private channel.\n\n📅 Subscription valid until:\n%s",
		ES: "👤 Gestionar suscripción" + menuDivider + "✅ Tu suscripción está activa y ya estás dentro del canal privado.\n\n📅 Válida hasta:\n%s",
		FR: "👤 Gérer l'abonnement" + menuDivider + "✅ Votre abonnement est actif et vous êtes déjà dans le canal privé.\n\n📅 Valide jusqu'au :\n%s",
	},
	MessageManageSubscription: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "📅 ينتهي اشتراكك في: %s\n📍 حالة العضوية: %s",
		DE: "👤 Abonnement verwalten" + menuDivider + "📅 Ende: %s\n📍 Kanalstatus: %s",
		EN: "👤 Manage Subscription" + menuDivider + "📅 Subscription ends: %s\n📍 Channel status: %s",
		ES: "👤 Gestionar suscripción" + menuDivider + "📅 Termina: %s\n📍 Estado del canal: %s",
		FR: "👤 Gérer l'abonnement" + menuDivider + "📅 Se termine : %s\n📍 État du canal : %s",
	},
	MessageSubscriptionAlreadyInside: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ أنت موجود بالفعل داخل القناة الخاصة.\n\nإذا كنت تعتقد أن هذه المعلومة غير صحيحة، يرجى التواصل معنا عبر قناتنا العامة.",
		DE: "👤 Abonnement verwalten" + menuDivider + "✅ Du bist bereits im privaten Kanal.\n\nWenn das nicht stimmt, kontaktiere uns über den öffentlichen Kanal.",
		EN: "👤 Manage Subscription" + menuDivider + "✅ You are already inside the private channel.\n\nIf you think this is incorrect, please contact us through our public channel.",
		ES: "👤 Gestionar suscripción" + menuDivider + "✅ Ya estás dentro del canal privado.\n\nSi es incorrecto, contáctanos por el canal público.",
		FR: "👤 Gérer l'abonnement" + menuDivider + "✅ Vous êtes déjà dans le canal privé.\n\nSi cette information est incorrecte, contactez-nous via le canal public.",
	},
	MessageNoActiveSubscription: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "لا يوجد لديك اشتراك فعال حاليًا.",
		DE: "👤 Abonnement verwalten" + menuDivider + "Du hast derzeit kein aktives Abonnement.",
		EN: "👤 Manage Subscription" + menuDivider + "You do not currently have an active subscription.",
		ES: "👤 Gestionar suscripción" + menuDivider + "No tienes una suscripción activa.",
		FR: "👤 Gérer l'abonnement" + menuDivider + "Vous n'avez actuellement aucun abonnement actif.",
	},
	MessageSubscriptionStatusError: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "تعذر التحقق من حالة عضويتك الآن. حاول مرة أخرى لاحقًا.",
		DE: "👤 Abonnement verwalten" + menuDivider + "Der Kanalstatus konnte nicht geprüft werden. Versuche es später erneut.",
		EN: "👤 Manage Subscription" + menuDivider + "Could not check your channel status right now. Please try again later.",
		ES: "👤 Gestionar suscripción" + menuDivider + "No se pudo comprobar tu estado en el canal. Inténtalo más tarde.",
		FR: "👤 Gérer l'abonnement" + menuDivider + "Impossible de vérifier votre état dans le canal. Réessayez plus tard.",
	},
	MessageRedeemFailed: {
		AR: "تعذر التحقق من كود الهدية. تأكد من صحة الكود وأنه لم يتم استخدامه من قبل، ثم أرسل الكود الصحيح مرة أخرى.",
		DE: "Der Geschenkcode konnte nicht eingelöst werden. Prüfe ihn und sende ihn erneut.",
		EN: "Could not redeem the gift code. Make sure the code is correct and has not been used before, then send it again.",
		ES: "No se pudo canjear el código regalo. Compruébalo y envíalo de nuevo.",
		FR: "Le code cadeau n'a pas pu être utilisé. Vérifiez-le et renvoyez-le.",
	},
	MessageRedeemLimitHit: {
		AR: "تم إيقاف محاولات التحقق من كود الهدية مؤقتًا. يرجى المحاولة مرة أخرى غدًا أو التواصل معنا برسالة مباشرة.",
		DE: "Einlöseversuche sind vorübergehend pausiert. Versuche es morgen erneut oder kontaktiere uns.",
		EN: "Gift code redeem attempts are temporarily paused. Please try again tomorrow or contact us directly.",
		ES: "Los intentos de canje están pausados temporalmente. Inténtalo mañana o contáctanos.",
		FR: "Les tentatives d'utilisation du code sont temporairement suspendues. Réessayez demain ou contactez-nous.",
	},
	MessageInviteLinkFailed: {
		AR: "✅ تم تأكيد الدفع بنجاح.\n\nتعذر إنشاء رابط الانضمام تلقائيًا الآن. يرجى التواصل معنا برسالة مباشرة وسنرسل لك رابط القناة الخاصة.\n\n📅 الاشتراك صالح حتى:\n%s",
		DE: "✅ Zahlung bestätigt.\n\nDer Einladungslink konnte nicht erstellt werden. Kontaktiere uns direkt.\n\n📅 Gültig bis:\n%s",
		EN: "✅ Payment confirmed successfully.\n\nCould not create the invite link automatically right now. Please contact us directly and we will send you the private channel link.\n\n📅 Subscription valid until:\n%s",
		ES: "✅ Pago confirmado.\n\nNo se pudo crear el enlace. Contáctanos y te lo enviaremos.\n\n📅 Válida hasta:\n%s",
		FR: "✅ Paiement confirmé.\n\nImpossible de créer le lien. Contactez-nous et nous vous l'enverrons.\n\n📅 Valide jusqu'au :\n%s",
	},
	MessageDemoGiftCardInstructions: {
		AR: "🧪 جرّب كود التحقق التالي لاختبار المسار:\n<code>%s</code>",
		DE: "🧪 Probiere den folgenden Verifizierungscode aus:\n<code>%s</code>",
		EN: "🧪 Try the following verification code to test the flow:\n<code>%s</code>",
		ES: "🧪 Prueba el siguiente código de verificación:\n<code>%s</code>",
		FR: "🧪 Essayez le code de vérification suivant :\n<code>%s</code>",
	},
	MessageDemoVerificationAccepted: {
		AR: "✅ تم قبول كود التحقق التجريبي.\n\nالعملة: USDC\nالمبلغ: %s USDC\n\nجرّب كود الهدية التالي لإكمال المسار:\n<code>%s</code>",
		DE: "✅ Der Demo-Verifizierungscode wurde akzeptiert.\n\nWährung: USDC\nBetrag: %s USDC\n\nProbiere nun diesen Demo-Geschenkcode aus:\n<code>%s</code>",
		EN: "✅ Demo verification code accepted.\n\nCurrency: USDC\nAmount: %s USDC\n\nTry the following demo Gift Card code to complete the flow:\n<code>%s</code>",
		ES: "✅ Código de verificación de prueba aceptado.\n\nMoneda: USDC\nImporte: %s USDC\n\nPrueba este código de tarjeta regalo para completar el flujo:\n<code>%s</code>",
		FR: "✅ Code de vérification de démonstration accepté.\n\nDevise : USDC\nMontant : %s USDC\n\nEssayez ce code de carte cadeau pour terminer le parcours :\n<code>%s</code>",
	},
	MessageDemoLandingPageDescription: {
		AR: "أستبدل هذا النص بالوصف الخاص بالاشتراك الذي تقدمه, يمكنك القيام بذلك عن طريق أرسال /admin ومن ثم تحديث صفحة البداية ⬅️ تحديث وصف صفحة البداية.",
		DE: "Ersetzen Sie diesen Text durch die Beschreibung Ihres Abonnements. Senden Sie dazu /admin und aktualisieren Sie anschließend die Startseite ⬅️ Startseitenbeschreibung aktualisieren.",
		EN: "Replace this text with the description of the subscription you are offering. You can do this by sending /admin and then refreshing the homepage ⬅️ Refresh homepage description.",
		ES: "Reemplaza este texto con la descripción de la suscripción que ofreces. Puedes hacerlo enviando /admin y luego actualizando la página de inicio ⬅️ Actualizar descripción de la página de inicio.",
		FR: "Remplacez ce texte par la description de l'abonnement que vous proposez. Pour ce faire, saisissez /admin puis actualisez la page d'accueil ⬅️ Actualiser la description de la page d'accueil.",
	},
	MessageDemoSendReferenceFirst: {
		AR: "يرجى إرسال كود التحقق الخاص بالبطاقة أولًا إن كان متاحًا.\n\nنطلب كود التحقق لأنه يساعدنا على التأكد من أن البطاقة صالحة، وأن العملة مقبولة، وأن المبلغ مطابق للخطة قبل أن ترسل كود الهدية الحقيقي.\n\nكود التحقق اختياري، وبعض البائعين لا يرسلونه مع كود الهدية. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.\n\nكود التحقق يتكوّن من 16 رقمًا.",
		DE: "Sende zuerst den 16-stelligen Verifizierungscode, falls vorhanden. Er ist optional; ohne ihn kannst du unten zum Geschenkcode wechseln.",
		EN: "Please send the card verification code first if it is available.\n\nWe ask for the verification code because it lets us confirm that the card is valid, the currency is accepted, and the amount matches your plan before you send the real gift code.\n\nThe verification code is optional. Some vendors do not provide it with the gift code. If you do not have it, press the button to move to sending the gift code.\n\nThe verification code is 16 digits.",
		ES: "Envía primero el código de verificación de 16 dígitos si lo tienes. Es opcional; sin él puedes pasar al código regalo.",
		FR: "Envoyez d'abord le code de vérification à 16 chiffres si vous l'avez. Il est facultatif ; sinon passez au code cadeau.",
	},
	MessagePaymentNotActivated: {
		AR: "تم استلام دفعتك، لكن تعذر تفعيل اشتراكك حالياً. لا تدفع مرة أخرى. تم إبلاغ المشرف.",
		DE: "Deine Zahlung ist eingegangen, aber dein Abo konnte noch nicht aktiviert werden. Bitte zahle nicht noch einmal. Der Administrator wurde informiert.",
		EN: "Your payment was received, but your subscription could not be activated yet. Please do not pay again. The administrator has been informed.",
		ES: "Recibimos tu pago, pero aún no se pudo activar tu suscripción. No vuelvas a pagar. Se ha avisado al administrador.",
		FR: "Votre paiement a été reçu, mais votre abonnement n'a pas encore pu être activé. Ne payez pas une seconde fois. L'administrateur a été informé.",
	},
	MessageAdminPaymentNotActivated: {
		AR: "⚠️ تم استلام دفعة لكن لم يتم تفعيل الاشتراك.\n\nمعرّف المستخدم: %d\nالخطة: %s\nالمبلغ: %s %s\nالمرجع: %s\n\nتحقق من الدفعة، وإذا بقي العميل بلا وصول فأرسل له رابط دعوة يدوياً من قائمة المشرف.",
		DE: "⚠️ Zahlung eingegangen, aber das Abo wurde nicht aktiviert.\n\nNutzer-ID: %d\nPlan: %s\nBetrag: %s %s\nReferenz: %s\n\nPrüfe die Zahlung. Hat der Kunde weiterhin keinen Zugang, sende ihm einen manuellen Einladungslink aus dem Admin-Menü.",
		EN: "⚠️ Payment received, but the subscription was not activated.\n\nUser ID: %d\nPlan: %s\nAmount: %s %s\nReference: %s\n\nCheck the payment. If the customer still has no access, send them a manual invite link from the admin menu.",
		ES: "⚠️ Pago recibido, pero la suscripción no se activó.\n\nID de usuario: %d\nPlan: %s\nImporte: %s %s\nReferencia: %s\n\nComprueba el pago. Si el cliente sigue sin acceso, envíale un enlace de invitación manual desde el menú de administración.",
		FR: "⚠️ Paiement reçu, mais l'abonnement n'a pas été activé.\n\nID utilisateur : %d\nAbonnement : %s\nMontant : %s %s\nRéférence : %s\n\nVérifiez le paiement. Si le client n'a toujours pas accès, envoyez-lui un lien d'invitation manuel depuis le menu d'administration.",
	},
	MessagePaymentTryLater: {
		AR: "حدث خطأ في الدفع. حاول لاحقاً.",
		DE: "Bei der Zahlung ist ein Fehler aufgetreten. Versuche es später erneut.",
		EN: "A payment error occurred. Please try again later.",
		ES: "Ocurrió un error de pago. Inténtalo más tarde.",
		FR: "Une erreur de paiement s'est produite. Réessayez plus tard.",
	},
	MessageStatusOverview: {
		AR: "نظرة عامة على الاشتراكات" + menuDivider + "الاشتراكات النشطة: %d\nالاشتراكات المنتهية: %d",
		DE: "Abonnementübersicht" + menuDivider + "Aktive Abonnements: %d\nBeendete Abonnements: %d",
		EN: "Subscription overview" + menuDivider + "Active subscriptions: %d\nExpired subscriptions: %d",
		ES: "Resumen de suscripciones" + menuDivider + "Suscripciones activas: %d\nSuscripciones vencidas: %d",
		FR: "Vue des abonnements" + menuDivider + "Abonnements actifs : %d\nAbonnements expirés : %d",
	},
	MessageRevenueOverview: {
		AR: "الإيرادات" + menuDivider + "إجمالي الإيرادات: $%s\nإجمالي النجوم: %d (%s $)\nعدد المدفوعات الناجحة: %d",
		DE: "Einnahmen" + menuDivider + "Gesamteinnahmen: $%s\nStars insgesamt: %d (%s $)\nErfolgreiche Zahlungen: %d",
		EN: "Revenue" + menuDivider + "Total revenue: $%s\nTotal Stars: %d (%s $)\nSuccessful payments: %d",
		ES: "Ingresos" + menuDivider + "Ingresos totales: $%s\nStars totales: %d (%s $)\nPagos correctos: %d",
		FR: "Revenus" + menuDivider + "Revenus totaux : $%s\nTotal des Stars : %d (%s $)\nPaiements réussis : %d",
	},
	MessagePurchasesOverview: {
		AR: "آخر عمليات الشراء" + menuDivider + "%s",
		DE: "Letzte Käufe" + menuDivider + "%s",
		EN: "Recent purchases" + menuDivider + "%s",
		ES: "Compras recientes" + menuDivider + "%s",
		FR: "Achats récents" + menuDivider + "%s",
	},
	MessagePromptSendCode: {
		AR: "✅ تم التحقق من كود التحقق بنجاح.\n\nالعملة: %s\nالمبلغ: %s %s\n\nيرجى إرسال كود الهدية المرتبط بهذه البطاقة الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		DE: "✅ Verifizierung bestätigt.\n\nWährung: %s\nBetrag: %s %s\n\nSende den Geschenkcode.\nBeispiel:\nA1B2C3D4E5F6G7H8",
		EN: "✅ Verification code confirmed.\n\nCurrency: %s\nAmount: %s %s\n\nPlease send the related gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
		ES: "✅ Verificación confirmada.\n\nMoneda: %s\nImporte: %s %s\n\nEnvía el código regalo.\nEjemplo:\nA1B2C3D4E5F6G7H8",
		FR: "✅ Vérification confirmée.\n\nDevise : %s\nMontant : %s %s\n\nEnvoyez le code cadeau.\nExemple :\nA1B2C3D4E5F6G7H8",
	},
	MessageSendReferenceFirst: {
		AR: "يرجى إرسال كود التحقق الخاص بالبطاقة أولًا إن كان متاحًا.\n\nنطلب كود التحقق لأنه يساعدنا على التأكد من أن البطاقة صالحة، وأن العملة مقبولة، وأن المبلغ مطابق للخطة قبل أن ترسل كود الهدية الحقيقي.\n\nكود التحقق اختياري، وبعض البائعين لا يرسلونه مع كود الهدية. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.\n\nكود التحقق يتكوّن من 16 رقمًا.\nمثال:\n1234567890123456",
		DE: "Sende zuerst den 16-stelligen Verifizierungscode, falls vorhanden. Er ist optional; ohne ihn kannst du unten zum Geschenkcode wechseln.\n\nBeispiel:\n1234567890123456",
		EN: "Please send the card verification code first if it is available.\n\nWe ask for the verification code because it lets us confirm that the card is valid, the currency is accepted, and the amount matches your plan before you send the real gift code.\n\nThe verification code is optional. Some vendors do not provide it with the gift code. If you do not have it, press the button to move to sending the gift code.\n\nThe verification code is 16 digits.\nExample:\n1234567890123456",
		ES: "Envía primero el código de verificación de 16 dígitos si lo tienes. Es opcional; sin él puedes pasar al código regalo.\n\nEjemplo:\n1234567890123456",
		FR: "Envoyez d'abord le code de vérification à 16 chiffres si vous l'avez. Il est facultatif ; sinon passez au code cadeau.\n\nExemple :\n1234567890123456",
	},
	MessageSendGiftCodeDirect: {
		AR: "يرجى إرسال كود الهدية الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		DE: "Sende jetzt den 16-stelligen Geschenkcode aus Buchstaben und Zahlen.\nBeispiel:\nA1B2C3D4E5F6G7H8",
		EN: "Please send the gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
		ES: "Envía ahora el código regalo de 16 letras y números.\nEjemplo:\nA1B2C3D4E5F6G7H8",
		FR: "Envoyez maintenant le code cadeau de 16 lettres et chiffres.\nExemple :\nA1B2C3D4E5F6G7H8",
	},
	MessageGiftCodeBeforeVerify: {
		AR: "يبدو أنك أرسلت كود الهدية، وليس كود التحقق.\n\nنطلب كود التحقق أولًا لأنه يساعدنا على التأكد من صلاحية البطاقة، ونوع العملة، والمبلغ قبل إرسال كود الهدية الحقيقي.\n\nيرجى إرسال كود التحقق المكوّن من 16 رقمًا إن كان متاحًا.\nمثال:\n1234567890123456\n\nكود التحقق اختياري. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.",
		DE: "Du hast offenbar den Geschenkcode statt des Verifizierungscodes gesendet.\n\nSende zuerst den optionalen 16-stelligen Zahlencode.\nBeispiel:\n1234567890123456\n\nOhne ihn kannst du unten zum Geschenkcode wechseln.",
		EN: "It looks like you sent the gift code, not the verification code.\n\nWe ask for the verification code first because it helps us confirm the card validity, currency, and amount before you send the real gift code.\n\nPlease send the 16-digit verification code if it is available.\nExample:\n1234567890123456\n\nThe verification code is optional. If you do not have it, press the button to move to sending the gift code.",
		ES: "Parece que enviaste el código regalo en vez del de verificación.\n\nEnvía primero el código opcional de 16 dígitos.\nEjemplo:\n1234567890123456\n\nSin él puedes pasar al código regalo.",
		FR: "Vous avez envoyé le code cadeau au lieu du code de vérification.\n\nEnvoyez d'abord le code facultatif à 16 chiffres.\nExemple :\n1234567890123456\n\nSinon, passez au code cadeau.",
	},
	MessageChoosePaymentMethod: {
		AR: "خطة %s" + menuDivider + "اختر طريقة الدفع.\n\nالسعر ببطاقة الهدية: %s $\nسعر USDT: %s USDT\nالسعر بنجوم تيليجرام: %s Stars",
		DE: "%s Abonnement" + menuDivider + "Wähle eine Zahlungsmethode.\n\nGeschenkkarte: %s $\nUSDT: %s USDT\nTelegram Stars: %s Stars",
		EN: "%s subscription" + menuDivider + "Choose a payment method.\n\nGift card price: %s $\nUSDT price: %s USDT\nTelegram Stars price: %s Stars",
		ES: "Suscripción %s" + menuDivider + "Elige un método de pago.\n\nTarjeta regalo: %s $\nUSDT: %s USDT\nTelegram Stars: %s Stars",
		FR: "Abonnement %s" + menuDivider + "Choisissez un moyen de paiement.\n\nCarte cadeau : %s $\nUSDT : %s USDT\nTelegram Stars : %s Stars",
	},
	MessageTONPaymentInstructions: {
		AR: "💎 الدفع بمحفظة تيليجرام\n\nالخطة: %s\nالمبلغ: %s GRAM\n\nأرسل المبلغ إلى العنوان:\n<code>%s</code>\n\nتعليق الدفع:\n<code>%s</code>\n\nبعد إتمام الدفع اضغط زر التحقق من الدفع.",
		DE: "💎 Zahlung mit Telegram Wallet\n\nPlan: %s\nBetrag: %s GRAM\n\nSende an:\n<code>%s</code>\n\nZahlungskommentar:\n<code>%s</code>\n\nDrücke danach auf Zahlung prüfen.",
		EN: "💎 Telegram Wallet payment\n\nPlan: %s\nAmount: %s GRAM\n\nSend the amount to:\n<code>%s</code>\n\nPayment comment:\n<code>%s</code>\n\nAfter paying, press Check Payment.",
		ES: "💎 Pago con Telegram Wallet\n\nPlan: %s\nImporte: %s GRAM\n\nEnvía a:\n<code>%s</code>\n\nComentario:\n<code>%s</code>\n\nDespués pulsa Comprobar pago.",
		FR: "💎 Paiement avec Telegram Wallet\n\nFormule : %s\nMontant : %s GRAM\n\nEnvoyez à :\n<code>%s</code>\n\nCommentaire :\n<code>%s</code>\n\nEnsuite, appuyez sur Vérifier le paiement.",
	},
	MessageTONPaymentMissingConfig: {
		AR: "الدفع بمحفظة تيليجرام غير متاح حالياً. حاول طريقة بطاقة الهدية.",
		DE: "Telegram-Wallet-Zahlung ist derzeit nicht verfügbar. Nutze bitte die Geschenkkarte.",
		EN: "Telegram Wallet payment is not available right now. Please use the gift-card method.",
		ES: "El pago con Telegram Wallet no está disponible. Usa la tarjeta regalo.",
		FR: "Le paiement Telegram Wallet n'est pas disponible. Utilisez la carte cadeau.",
	},
	MessageTONPaymentNotFound: {
		AR: "لم يتم العثور على الدفع بعد. تأكد من إرسال نفس المبلغ ونفس تعليق الدفع، ثم حاول مرة أخرى بعد قليل.",
		DE: "Die Zahlung wurde noch nicht gefunden. Prüfe Betrag und Kommentar und versuche es erneut.",
		EN: "Payment was not found yet. Make sure you sent the exact amount with the exact payment comment, then try again shortly.",
		ES: "Aún no se encontró el pago. Comprueba importe y comentario e inténtalo de nuevo.",
		FR: "Le paiement n'a pas encore été trouvé. Vérifiez le montant et le commentaire, puis réessayez.",
	},
	MessageTONPaymentExpired: {
		AR: "انتهت صلاحية طلب الدفع. اختر الخطة مرة أخرى لإنشاء طلب جديد.",
		DE: "Diese Zahlungsanforderung ist abgelaufen. Wähle den Plan erneut.",
		EN: "This payment request expired. Choose the plan again to create a new request.",
		ES: "Esta solicitud de pago venció. Elige el plan de nuevo.",
		FR: "Cette demande de paiement a expiré. Choisissez à nouveau l'abonnement.",
	},
	MessageUSDTPaymentInstructions: {
		AR: "💵 الدفع بـ USDT على TON\n\nالخطة: %s\nالمبلغ: %s USDT\n\nأرسل USDT على شبكة TON إلى:\n<code>%s</code>\n\nتعليق الدفع:\n<code>%s</code>\n\nبعد إتمام الدفع اضغط زر التحقق من الدفع.", DE: "💵 USDT-Zahlung über TON\n\nPlan: %s\nBetrag: %s USDT\n\nSende USDT über TON an:\n<code>%s</code>\n\nZahlungskommentar:\n<code>%s</code>\n\nDrücke danach auf Zahlung prüfen.", EN: "💵 USDT payment on TON\n\nPlan: %s\nAmount: %s USDT\n\nSend USDT on the TON network to:\n<code>%s</code>\n\nPayment comment:\n<code>%s</code>\n\nAfter paying, press Check Payment.", ES: "💵 Pago USDT en TON\n\nPlan: %s\nImporte: %s USDT\n\nEnvía USDT por la red TON a:\n<code>%s</code>\n\nComentario:\n<code>%s</code>\n\nDespués pulsa Comprobar pago.", FR: "💵 Paiement USDT sur TON\n\nFormule : %s\nMontant : %s USDT\n\nEnvoyez USDT sur le réseau TON à :\n<code>%s</code>\n\nCommentaire :\n<code>%s</code>\n\nEnsuite, appuyez sur Vérifier le paiement.",
	},
	MessageUSDTPaymentMissingConfig: {AR: "الدفع بـ USDT غير متاح حالياً.", DE: "USDT-Zahlung ist derzeit nicht verfügbar.", EN: "USDT payment is not available right now.", ES: "El pago con USDT no está disponible.", FR: "Le paiement USDT n'est pas disponible."},
	MessageGiftCardPaymentMissingConfig: {
		AR: "الدفع ببطاقة الهدايا غير متاح حالياً.", DE: "Geschenkkartenzahlung ist derzeit nicht verfügbar.", EN: "Gift Card payment is not available right now.", ES: "El pago con tarjeta regalo no está disponible en este momento.", FR: "Le paiement par carte cadeau n'est pas disponible actuellement.",
	},
	MessageUSDTPaymentNotFound: {AR: "لم يتم العثور على دفع USDT بعد. تأكد من المبلغ والتعليق ثم حاول مجدداً.", DE: "Die USDT-Zahlung wurde noch nicht gefunden. Prüfe Betrag und Kommentar.", EN: "The USDT payment was not found yet. Check the amount and payment comment, then try again.", ES: "Aún no se encontró el pago USDT. Comprueba importe y comentario.", FR: "Le paiement USDT n'a pas encore été trouvé. Vérifiez le montant et le commentaire."},
	MessageUSDTPaymentExpired:  {AR: "انتهت صلاحية طلب الدفع بـ USDT. اختر الخطة مرة أخرى.", DE: "Diese USDT-Zahlungsanforderung ist abgelaufen. Wähle den Plan erneut.", EN: "This USDT payment request expired. Choose the plan again.", ES: "Esta solicitud de pago USDT venció. Elige el plan de nuevo.", FR: "Cette demande de paiement USDT a expiré. Choisissez à nouveau l'abonnement."},
	MessageStarsPaymentMissingConfig: {
		AR: "الدفع بنجوم تيليجرام غير متاح حالياً. حاول طريقة بطاقة الهدية.",
		DE: "Zahlung mit Telegram Stars ist derzeit nicht verfügbar. Nutze bitte die Geschenkkarte.",
		EN: "Telegram Stars payment is not available right now. Please use the gift-card method.",
		ES: "El pago con Telegram Stars no está disponible. Usa la tarjeta regalo.",
		FR: "Le paiement Telegram Stars n'est pas disponible. Utilisez la carte cadeau.",
	},
	MessageStarsInvoiceTitle: {
		AR: "اشتراك %s",
		DE: "%s Abonnement",
		EN: "%s subscription",
		ES: "Suscripción %s",
		FR: "Abonnement %s",
	},
	MessageStarsInvoiceDescription: {
		AR: "ادفع بنجوم تيليجرام لتفعيل الاشتراك والحصول على رابط القناة الخاصة تلقائياً.",
		DE: "Zahle mit Telegram Stars, um das Abonnement und den Kanalzugang automatisch zu aktivieren.",
		EN: "Pay with Telegram Stars to activate the subscription and receive the private channel link automatically.",
		ES: "Paga con Telegram Stars para activar la suscripción y recibir el enlace privado automáticamente.",
		FR: "Payez avec Telegram Stars pour activer l'abonnement et recevoir automatiquement le lien privé.",
	},
	MessageStarsPreCheckoutFailed: {
		AR: "تعذر تأكيد فاتورة نجوم تيليجرام. اختر الخطة مرة أخرى وحاول من جديد.",
		DE: "Die Telegram-Stars-Rechnung konnte nicht bestätigt werden. Wähle den Plan erneut.",
		EN: "Could not confirm the Telegram Stars invoice. Choose the plan again and try again.",
		ES: "No se pudo confirmar la factura de Telegram Stars. Elige el plan e inténtalo de nuevo.",
		FR: "Impossible de confirmer la facture Telegram Stars. Choisissez le plan et réessayez.",
	},
	MessagePaymentMethodComingSoon: {
		AR: "طريقة الدفع هذه قادمة قريباً. يرجى تجربة طريقة دفع أخرى.",
		DE: "Diese Zahlungsmethode ist bald verfügbar. Wähle bitte eine andere.",
		EN: "This payment method is coming soon. Please try a different method.",
		ES: "Este método de pago estará disponible pronto. Prueba otro.",
		FR: "Ce moyen de paiement sera bientôt disponible. Essayez-en un autre.",
	},
}
