package text

const (
	ButtonUser                   Key = "button_user"
	ButtonAdmin                  Key = "button_admin"
	ButtonSubscribeOneMonth      Key = "button_subscribe_one_month"
	ButtonSubscribeThreeMonths   Key = "button_subscribe_three_months"
	ButtonSubscribeSixMonths     Key = "button_subscribe_six_months"
	ButtonManageSubscription     Key = "button_manage_subscription"
	ButtonRequestJoinLink        Key = "button_request_join_link"
	ButtonOpenPrivateChannel     Key = "button_open_private_channel"
	ButtonBack                   Key = "button_back"
	ButtonSubscriptionOverview   Key = "button_subscription_overview"
	ButtonRevenue                Key = "button_revenue"
	ButtonPurchases              Key = "button_purchases"
	ButtonVisitsAnalytics        Key = "button_visits_analytics"
	ButtonSettings               Key = "button_settings"
	ButtonVideos                 Key = "button_videos"
	ButtonSubscriptionOptions    Key = "button_subscription_options"
	ButtonManualLinks            Key = "button_manual_links"
	ButtonLanguages              Key = "button_languages"
	ButtonGuidedImages           Key = "button_guided_images"
	ButtonArabic                 Key = "button_arabic"
	ButtonEnglish                Key = "button_english"
	ButtonVerificationImage      Key = "button_verification_image"
	ButtonGiftCodeImage          Key = "button_gift_code_image"
	ButtonPromotionalVideo       Key = "button_promotional_video"
	ButtonPurchaseVideo          Key = "button_purchase_video"
	ButtonPriceOneMonth          Key = "button_price_one_month"
	ButtonPriceStars             Key = "button_price_stars"
	ButtonPriceGram              Key = "button_price_gram"
	ButtonPriceUSDT              Key = "button_price_usdt"
	ButtonPriceThreeMonths       Key = "button_price_three_months"
	ButtonPriceSixMonths         Key = "button_price_six_months"
	ButtonGiftStoreLink          Key = "button_gift_store_link"
	ButtonGiftCardDescription    Key = "button_gift_card_description"
	ButtonUpdateLandingPage      Key = "button_update_landing_page"
	ButtonLandingPageDescription Key = "button_landing_page_description"
	ButtonMainMenu               Key = "button_main_menu"
	ButtonAdminMenu              Key = "button_admin_menu"
	ButtonCancel                 Key = "button_cancel"
	ButtonSendCode               Key = "button_send_code"
	ButtonSkipVerification       Key = "button_skip_verification"
	ButtonPayGiftCard            Key = "button_pay_gift_card"
	ButtonPayStars               Key = "button_pay_stars"
	ButtonPayTelegramWallet      Key = "button_pay_telegram_wallet"
	ButtonPayUSDT                Key = "button_pay_usdt"
	ButtonOpenWallet             Key = "button_open_wallet"
	ButtonCheckPayment           Key = "button_check_payment"
	ButtonSetPaymentCredentials  Key = "button_set_payment_credentials"
)

var buttons = map[Key]map[Lang]string{
	ButtonUser:                   {AR: "👤 المستخدم", DE: "👤 Benutzer", EN: "👤 User", ES: "👤 Usuario", FR: "👤 Utilisateur"},
	ButtonAdmin:                  {AR: "🛠️ الادمن", DE: "🛠️ Admin", EN: "🛠️ Admin", ES: "🛠️ Administrador", FR: "🛠️ Administrateur"},
	ButtonSubscribeOneMonth:      {AR: "📅 اشتراك شهر", DE: "📅 1 Monat abonnieren", EN: "📅 Subscribe 1 Month", ES: "📅 Suscribirse 1 mes", FR: "📅 S'abonner 1 mois"},
	ButtonSubscribeThreeMonths:   {AR: "🗓️ اشتراك 3 أشهر", DE: "🗓️ 3 Monate abonnieren", EN: "🗓️ Subscribe 3 Months", ES: "🗓️ Suscribirse 3 meses", FR: "🗓️ S'abonner 3 mois"},
	ButtonSubscribeSixMonths:     {AR: "📆 اشتراك 6 أشهر", DE: "📆 6 Monate abonnieren", EN: "📆 Subscribe 6 Months", ES: "📆 Suscribirse 6 meses", FR: "📆 S'abonner 6 mois"},
	ButtonManageSubscription:     {AR: "👤 إدارة اشتراكي", DE: "👤 Abonnement verwalten", EN: "👤 Manage Subscription", ES: "👤 Gestionar suscripción", FR: "👤 Gérer l'abonnement"},
	ButtonRequestJoinLink:        {AR: "🔗 طلب رابط انضمام", DE: "🔗 Beitrittslink anfordern", EN: "🔗 Request Join Link", ES: "🔗 Solicitar enlace", FR: "🔗 Demander un lien"},
	ButtonOpenPrivateChannel:     {AR: "📢 فتح القناة الخاصة", DE: "📢 Privaten Kanal öffnen", EN: "📢 Open Private Channel", ES: "📢 Abrir canal privado", FR: "📢 Ouvrir le canal privé"},
	ButtonBack:                   {AR: "↩️ رجوع", DE: "↩️ Zurück", EN: "↩️ Back", ES: "↩️ Atrás", FR: "↩️ Retour"},
	ButtonSubscriptionOverview:   {AR: "📋 نظرة الاشتراكات", DE: "📋 Abonnementübersicht", EN: "📋 Subscription Overview", ES: "📋 Resumen de suscripciones", FR: "📋 Vue des abonnements"},
	ButtonRevenue:                {AR: "💰 الإيرادات", DE: "💰 Einnahmen", EN: "💰 Revenue", ES: "💰 Ingresos", FR: "💰 Revenus"},
	ButtonPurchases:              {AR: "🧾 المشتريات", DE: "🧾 Käufe", EN: "🧾 Purchases", ES: "🧾 Compras", FR: "🧾 Achats"},
	ButtonVisitsAnalytics:        {AR: "📊 تحليلات الزيارات", DE: "📊 Besucherstatistik", EN: "📊 Visits Analytics", ES: "📊 Analíticas de visitas", FR: "📊 Statistiques de visites"},
	ButtonSettings:               {AR: "⚙️ الإعدادات", DE: "⚙️ Einstellungen", EN: "⚙️ Settings", ES: "⚙️ Ajustes", FR: "⚙️ Paramètres"},
	ButtonVideos:                 {AR: "🎬 تحديث فيديوهات الشرح", DE: "🎬 Anleitungsvideos aktualisieren", EN: "🎬 Update Guide Videos", ES: "🎬 Actualizar vídeos de guía", FR: "🎬 Mettre à jour les vidéos d'aide"},
	ButtonSubscriptionOptions:    {AR: "🔄 تحديث خيارات الاشتراك", DE: "🔄 Abonnementoptionen aktualisieren", EN: "🔄 Update Subscription Options", ES: "🔄 Actualizar opciones de suscripción", FR: "🔄 Mettre à jour les abonnements"},
	ButtonManualLinks:            {AR: "🔗 روابط البيع اليدوي", DE: "🔗 Manuelle Verkaufslinks", EN: "🔗 Manual Sale Links", ES: "🔗 Enlaces de venta manual", FR: "🔗 Liens de vente manuelle"},
	ButtonLanguages:              {AR: "🌐 اللغات", DE: "🌐 Sprachen", EN: "🌐 Languages", ES: "🌐 Idiomas", FR: "🌐 Langues"},
	ButtonGuidedImages:           {AR: "🖼️ الصور الإرشادية", DE: "🖼️ Anleitungsbilder", EN: "🖼️ Guided Images", ES: "🖼️ Imágenes de guía", FR: "🖼️ Images d'aide"},
	ButtonArabic:                 {AR: "🇸🇦 العربية", DE: "🇸🇦 Arabisch", EN: "🇸🇦 Arabic", ES: "🇸🇦 Árabe", FR: "🇸🇦 Arabe"},
	ButtonEnglish:                {AR: "🇬🇧 الإنجليزية", DE: "🇬🇧 Englisch", EN: "🇬🇧 English", ES: "🇬🇧 Inglés", FR: "🇬🇧 Anglais"},
	ButtonVerificationImage:      {AR: "🔢 إضافة صورة كود التحقق", DE: "🔢 Verifizierungsbild hinzufügen", EN: "🔢 Add Verification Image", ES: "🔢 Añadir imagen de verificación", FR: "🔢 Ajouter l'image de vérification"},
	ButtonGiftCodeImage:          {AR: "🎁 إضافة صورة كود الهدية", DE: "🎁 Geschenkcode-Bild hinzufügen", EN: "🎁 Add Gift/Redeem Image", ES: "🎁 Añadir imagen del código regalo", FR: "🎁 Ajouter l'image du code cadeau"},
	ButtonPromotionalVideo:       {AR: "📣 تحديث الفيديو الترويجي", DE: "📣 Werbevideo aktualisieren", EN: "📣 Update Promotional Video", ES: "📣 Actualizar vídeo promocional", FR: "📣 Mettre à jour la vidéo promotionnelle"},
	ButtonPurchaseVideo:          {AR: "🛒 تحديث فيديو وصف بطاقة الهدية", DE: "🛒 Geschenkkarten-Video aktualisieren", EN: "🛒 Update Gift Card Description Video", ES: "🛒 Actualizar vídeo de tarjeta regalo", FR: "🛒 Mettre à jour la vidéo de la carte cadeau"},
	ButtonPriceOneMonth:          {AR: "🎁 تحديث تكلفة بطاقة الهدية", DE: "🎁 Geschenkkartenpreis aktualisieren", EN: "🎁 Update Gift Card Cost", ES: "🎁 Actualizar coste de tarjeta", FR: "🎁 Mettre à jour le coût de la carte"},
	ButtonPriceStars:             {AR: "⭐ تحديث السعر بالنجوم", DE: "⭐ Preis in Stars aktualisieren", EN: "⭐ Update Price in Stars", ES: "⭐ Actualizar precio en Stars", FR: "⭐ Mettre à jour le prix en Stars"},
	ButtonPriceGram:              {AR: "💎 تحديث سعر Gram", DE: "💎 Gram-Preis aktualisieren", EN: "💎 Update Gram Price", ES: "💎 Actualizar precio en Gram", FR: "💎 Mettre à jour le prix Gram"},
	ButtonPriceUSDT:              {AR: "💵 تحديث سعر عملة USDT", DE: "💵 USDT-Kryptopreis aktualisieren", EN: "💵 Update USDT Crypto Price", ES: "💵 Actualizar precio cripto USDT", FR: "💵 Mettre à jour le prix crypto USDT"},
	ButtonPriceThreeMonths:       {AR: "💵 سعر 3 أشهر", DE: "💵 Preis für 3 Monate", EN: "💵 3 Months Price", ES: "💵 Precio de 3 meses", FR: "💵 Prix pour 3 mois"},
	ButtonPriceSixMonths:         {AR: "💵 سعر 6 أشهر", DE: "💵 Preis für 6 Monate", EN: "💵 6 Months Price", ES: "💵 Precio de 6 meses", FR: "💵 Prix pour 6 mois"},
	ButtonGiftStoreLink:          {AR: "🔗 رابط متجر الهدية", DE: "🔗 Link zum Geschenkkarten-Shop", EN: "🔗 Gift Store Link", ES: "🔗 Enlace de tienda", FR: "🔗 Lien vers la boutique"},
	ButtonGiftCardDescription:    {AR: "📝 وصف الدفع ببطاقة الهدية", DE: "📝 Geschenkkartenbeschreibung aktualisieren", EN: "📝 Update Gift Card Description", ES: "📝 Actualizar descripción de tarjeta", FR: "📝 Mettre à jour la description de la carte"},
	ButtonUpdateLandingPage:      {AR: "🏠 تحديث صفحة البداية", DE: "🏠 Startseite aktualisieren", EN: "🏠 Update Landing Page", ES: "🏠 Actualizar página de inicio", FR: "🏠 Mettre à jour la page d'accueil"},
	ButtonLandingPageDescription: {AR: "📝 تحديث وصف صفحة البداية", DE: "📝 Startseitenbeschreibung aktualisieren", EN: "📝 Update Landing Page Description", ES: "📝 Actualizar descripción de inicio", FR: "📝 Mettre à jour la description d'accueil"},
	ButtonMainMenu:               {AR: "🏠 العودة إلى القائمة الرئيسية", DE: "🏠 Zurück zum Hauptmenü", EN: "🏠 Back to Main Menu", ES: "🏠 Volver al menú principal", FR: "🏠 Retour au menu principal"},
	ButtonAdminMenu:              {AR: "🛠️ العودة إلى لوحة الإدارة", DE: "🛠️ Zurück zum Admin-Menü", EN: "🛠️ Back to Admin Menu", ES: "🛠️ Volver al menú de administrador", FR: "🛠️ Retour au menu administrateur"},
	ButtonCancel:                 {AR: "❌ إلغاء", DE: "❌ Abbrechen", EN: "❌ Cancel", ES: "❌ Cancelar", FR: "❌ Annuler"},
	ButtonSendCode:               {AR: "➡️ الانتقال لإرسال الكود", DE: "➡️ Weiter zur Code-Eingabe", EN: "➡️ Go to Code Step", ES: "➡️ Ir al paso del código", FR: "➡️ Passer à l'étape du code"},
	ButtonSkipVerification:       {AR: "🎁 لا أملك كود التحقق، الانتقال لإرسال كود الهدية", DE: "🎁 Kein Verifizierungscode – Geschenkcode senden", EN: "🎁 I don't have a verification code, send gift code", ES: "🎁 No tengo código de verificación; enviar código regalo", FR: "🎁 Je n'ai pas de code de vérification; envoyer le code cadeau"},
	ButtonPayGiftCard:            {AR: "🎁 الدفع ببطاقة الهدية (أرخص)", DE: "🎁 Mit Geschenkkarte zahlen (günstiger)", EN: "🎁 Pay using Gift Card (cheaper)", ES: "🎁 Pagar con tarjeta regalo (más barato)", FR: "🎁 Payer par carte cadeau (moins cher)"},
	ButtonPayStars:               {AR: "⭐ الدفع بنجوم تيليجرام", DE: "⭐ Mit Telegram Stars zahlen", EN: "⭐ Pay with Telegram Stars", ES: "⭐ Pagar con Telegram Stars", FR: "⭐ Payer avec Telegram Stars"},
	ButtonPayTelegramWallet:      {AR: "💎 الدفع بمحفظة تيليجرام", DE: "💎 Mit Telegram Wallet zahlen", EN: "💎 Pay with Telegram Wallet", ES: "💎 Pagar con Telegram Wallet", FR: "💎 Payer avec Telegram Wallet"},
	ButtonPayUSDT:                {AR: "💵 الدفع بـ USDT", DE: "💵 Mit USDT zahlen", EN: "💵 Pay with USDT", ES: "💵 Pagar con USDT", FR: "💵 Payer avec USDT"},
	ButtonOpenWallet:             {AR: "💎 فتح المحفظة", DE: "💎 Wallet öffnen", EN: "💎 Open Wallet", ES: "💎 Abrir Wallet", FR: "💎 Ouvrir Wallet"},
	ButtonCheckPayment:           {AR: "✅ التحقق من الدفع", DE: "✅ Zahlung prüfen", EN: "✅ Check Payment", ES: "✅ Comprobar pago", FR: "✅ Vérifier le paiement"},
	ButtonSetPaymentCredentials:  {AR: "🔐 إعداد بيانات الاعتماد", DE: "🔐 Zugangsdaten einrichten", EN: "🔐 Set Credentials", ES: "🔐 Configurar credenciales", FR: "🔐 Configurer les identifiants"},
}
