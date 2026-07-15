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
	ButtonOpenWallet             Key = "button_open_wallet"
	ButtonCheckPayment           Key = "button_check_payment"
)

var buttons = map[Key]map[Lang]string{
	ButtonUser:                   {AR: "👤 المستخدم", EN: "👤 User"},
	ButtonAdmin:                  {AR: "🛠️ الادمن", EN: "🛠️ Admin"},
	ButtonSubscribeOneMonth:      {AR: "📅 اشتراك شهر", EN: "📅 Subscribe 1 Month"},
	ButtonSubscribeThreeMonths:   {AR: "🗓️ اشتراك 3 أشهر", EN: "🗓️ Subscribe 3 Months"},
	ButtonSubscribeSixMonths:     {AR: "📆 اشتراك 6 أشهر", EN: "📆 Subscribe 6 Months"},
	ButtonManageSubscription:     {AR: "👤 إدارة اشتراكي", EN: "👤 Manage Subscription"},
	ButtonRequestJoinLink:        {AR: "🔗 طلب رابط انضمام", EN: "🔗 Request Join Link"},
	ButtonOpenPrivateChannel:     {AR: "📢 فتح القناة الخاصة", EN: "📢 Open Private Channel"},
	ButtonBack:                   {AR: "↩️ رجوع", EN: "↩️ Back"},
	ButtonSubscriptionOverview:   {AR: "📋 نظرة الاشتراكات", EN: "📋 Subscription Overview"},
	ButtonRevenue:                {AR: "💰 الإيرادات", EN: "💰 Revenue"},
	ButtonPurchases:              {AR: "🧾 المشتريات", EN: "🧾 Purchases"},
	ButtonVisitsAnalytics:        {AR: "📊 تحليلات الزيارات", EN: "📊 Visits Analytics"},
	ButtonSettings:               {AR: "⚙️ الإعدادات", EN: "⚙️ Settings"},
	ButtonVideos:                 {AR: "🎬 تحديث فيديوهات الشرح", EN: "🎬 Update Guide Videos"},
	ButtonSubscriptionOptions:    {AR: "🔄 تحديث خيارات الاشتراك", EN: "🔄 Update Subscription Options"},
	ButtonManualLinks:            {AR: "🔗 روابط البيع اليدوي", EN: "🔗 Manual Sale Links"},
	ButtonLanguages:              {AR: "🌐 اللغات", EN: "🌐 Languages"},
	ButtonGuidedImages:           {AR: "🖼️ الصور الإرشادية", EN: "🖼️ Guided Images"},
	ButtonArabic:                 {AR: "🇸🇦 العربية", EN: "🇸🇦 Arabic"},
	ButtonEnglish:                {AR: "🇬🇧 الإنجليزية", EN: "🇬🇧 English"},
	ButtonVerificationImage:      {AR: "🔢 إضافة صورة كود التحقق", EN: "🔢 Add Verification Image"},
	ButtonGiftCodeImage:          {AR: "🎁 إضافة صورة كود الهدية", EN: "🎁 Add Gift/Redeem Image"},
	ButtonPromotionalVideo:       {AR: "📣 تحديث الفيديو الترويجي", EN: "📣 Update Promotional Video"},
	ButtonPurchaseVideo:          {AR: "🛒 تحديث فيديو وصف بطاقة الهدية", EN: "🛒 Update Gift Card Description Video"},
	ButtonPriceOneMonth:          {AR: "💵 تحديث تكلفة بطاقة الهدية", EN: "💵 Update Gift Card Cost"},
	ButtonPriceStars:             {AR: "⭐ تحديث السعر بالنجوم", EN: "⭐ Update Price in Stars"},
	ButtonPriceThreeMonths:       {AR: "💵 سعر 3 أشهر", EN: "💵 3 Months Price"},
	ButtonPriceSixMonths:         {AR: "💵 سعر 6 أشهر", EN: "💵 6 Months Price"},
	ButtonGiftStoreLink:          {AR: "🔗 رابط متجر الهدية", EN: "🔗 Gift Store Link"},
	ButtonGiftCardDescription:    {AR: "📝 وصف الدفع ببطاقة الهدية", EN: "📝 Update Gift Card Description"},
	ButtonUpdateLandingPage:      {AR: "🏠 تحديث صفحة البداية", EN: "🏠 Update Landing Page"},
	ButtonLandingPageDescription: {AR: "📝 تحديث وصف صفحة البداية", EN: "📝 Update Landing Page Description"},
	ButtonMainMenu:               {AR: "🏠 العودة إلى القائمة الرئيسية", EN: "🏠 Back to Main Menu"},
	ButtonAdminMenu:              {AR: "🛠️ العودة إلى لوحة الإدارة", EN: "🛠️ Back to Admin Menu"},
	ButtonCancel:                 {AR: "❌ إلغاء", EN: "❌ Cancel"},
	ButtonSendCode:               {AR: "➡️ الانتقال لإرسال الكود", EN: "➡️ Go to Code Step"},
	ButtonSkipVerification:       {AR: "🎁 لا أملك كود التحقق، الانتقال لإرسال كود الهدية", EN: "🎁 I don't have a verification code, send gift code"},
	ButtonPayGiftCard:            {AR: "🎁 الدفع ببطاقة الهدية (أرخص)", EN: "🎁 Pay using Gift Card (cheaper)"},
	ButtonPayStars:               {AR: "⭐ الدفع بنجوم تيليجرام", EN: "⭐ Pay with Telegram Stars"},
	ButtonPayTelegramWallet:      {AR: "💎 الدفع بمحفظة تيليجرام", EN: "💎 Pay with Telegram Wallet"},
	ButtonOpenWallet:             {AR: "💎 فتح المحفظة", EN: "💎 Open Wallet"},
	ButtonCheckPayment:           {AR: "✅ التحقق من الدفع", EN: "✅ Check Payment"},
}
