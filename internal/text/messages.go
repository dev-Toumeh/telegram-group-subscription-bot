package text

const menuDivider = "\n-----------------------------------------------------------------------\n"

const (
	MessageWelcome                       Key = "message_welcome"
	MessagePromoDescription              Key = "message_promo_description"
	MessageLandingPageTitle              Key = "message_landing_page_title"
	MessageLandingPageDescriptionPrompt  Key = "message_landing_page_description_prompt"
	MessageCurrentLandingPageDescription Key = "message_current_landing_page_description"
	MessagePurchaseInfo                  Key = "message_purchase_info"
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
	MessageVisitsTitle                   Key = "message_visits_title"
	MessagePromoVideoMissing             Key = "message_promo_video_missing"
	MessagePurchaseVideoMissing          Key = "message_purchase_video_missing"
	MessageSendPromoVideo                Key = "message_send_promo_video"
	MessageSendPurchaseVideo             Key = "message_send_purchase_video"
	MessageSendVerificationImage         Key = "message_send_verification_image"
	MessageSendGiftCodeImage             Key = "message_send_gift_code_image"
	MessageSendPlanPrice                 Key = "message_send_plan_price"
	MessageSendPlanStarsPrice            Key = "message_send_plan_stars_price"
	MessageSendGiftStoreLink             Key = "message_send_gift_store_link"
	MessageGiftCardDescriptionPrompt     Key = "message_gift_card_description_prompt"
	MessageCurrentGiftCardDescription    Key = "message_current_gift_card_description"
	MessageGiftCardDescription           Key = "message_gift_card_description"
	MessageGiftCardPaymentDetails        Key = "message_gift_card_payment_details"
	MessageSubscriptionOptionSaved       Key = "message_subscription_option_saved"
	MessageVideoSavedPromo               Key = "message_video_saved_promo"
	MessageVideoSavedPurchase            Key = "message_video_saved_purchase"
	MessageImageSavedVerification        Key = "message_image_saved_verification"
	MessageImageSavedGiftCode            Key = "message_image_saved_gift_code"
	MessageExpectedVideo                 Key = "message_expected_video"
	MessageExpectedImage                 Key = "message_expected_image"
	MessageFlowCancelled                 Key = "message_flow_cancelled"
	MessagePlanAmountMissing             Key = "message_plan_amount_missing"
	MessageSendReference                 Key = "message_send_reference"
	MessageReferenceVerified             Key = "message_reference_verified"
	MessageReferenceInvalid              Key = "message_reference_invalid"
	MessageCodeInvalid                   Key = "message_code_invalid"
	MessageVerificationCodeInvalid       Key = "message_verification_code_invalid"
	MessageGiftCodeInvalid               Key = "message_gift_code_invalid"
	MessageInvalidLimitHit               Key = "message_invalid_limit_hit"
	MessageVerifyLimitHit                Key = "message_verify_limit_hit"
	MessageAmountMismatch                Key = "message_amount_mismatch"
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
	MessageStatusOverview                Key = "message_status_overview"
	MessageRevenueOverview               Key = "message_revenue_overview"
	MessagePurchasesOverview             Key = "message_purchases_overview"
	MessagePromptSendCode                Key = "message_prompt_send_code"
	MessageSendVerificationCode          Key = "message_send_verification_code"
	MessageSendReferenceFirst            Key = "message_send_reference_first"
	MessageSendGiftCodeDirect            Key = "message_send_gift_code_direct"
	MessageGiftCodeBeforeVerify          Key = "message_gift_code_before_verify"
	MessageChoosePaymentMethod           Key = "message_choose_payment_method"
	MessageTONPaymentInstructions        Key = "message_ton_payment_instructions"
	MessageTONPaymentMissingConfig       Key = "message_ton_payment_missing_config"
	MessageTONPaymentNotFound            Key = "message_ton_payment_not_found"
	MessageTONPaymentExpired             Key = "message_ton_payment_expired"
	MessageStarsPaymentMissingConfig     Key = "message_stars_payment_missing_config"
	MessageStarsInvoiceTitle             Key = "message_stars_invoice_title"
	MessageStarsInvoiceDescription       Key = "message_stars_invoice_description"
	MessageStarsPreCheckoutFailed        Key = "message_stars_pre_checkout_failed"
	MessagePaymentMethodComingSoon       Key = "message_payment_method_coming_soon"
)

var messages = map[Key]map[Lang]string{
	MessageWelcome: {
		AR: "أهلاً بك" + menuDivider + "اختر الخطة المناسبة لك.",
		EN: "Welcome" + menuDivider + "Choose the subscription plan that fits you.",
	},
	MessagePromoDescription: {
		AR: "احصل على وصول كامل إلى أرشيف ضخم يضم مئات الصور والفيديوهات الحصرية والنادرة لأقدام مشاهير العرب، بحر من المحتوى المميز والحصري، لقطات وصور يصعب العثور عليها في أي مكان آخر.",
		EN: "This promotional video gives a quick overview of the service.",
	},
	MessageLandingPageTitle: {
		AR: "صفحة البداية" + menuDivider + "اختر ما تريد تحديثه.",
		EN: "Landing page" + menuDivider + "Choose what you want to update.",
	},
	MessageLandingPageDescriptionPrompt: {
		AR: "أرسل وصف صفحة البداية الذي سيظهر للمستخدمين.",
		EN: "Send the landing page description that will be shown to users.",
	},
	MessageCurrentLandingPageDescription: {
		AR: "وصف صفحة البداية الحالي",
		EN: "Current landing page description",
	},
	MessagePurchaseInfo: {
		AR: "الدفع ببطاقة الهدية\n\nنقبل فقط بطاقات هدايا Binance USDC.\n\nشاهد الفيديو لتفهم كيف تتم العملية. الأمر سهل جدًا.",
		EN: "Watch this video to understand the purchase flow. For now, clicking any plan will send you the link directly.",
	},
	MessageLinkFallback: {
		AR: "هذا هو الرابط الحالي:\n%s",
		EN: "Here is the current link:\n%s",
	},
	MessageAdminOnly: {
		AR: "هذا القسم خاص بالإدارة فقط.",
		EN: "This section is for admins only.",
	},
	MessageAdminMenu: {
		AR: "لوحة الإدارة" + menuDivider + "اختر ما تريد إدارته.",
		EN: "Admin panel" + menuDivider + "Choose what you want to manage.",
	},
	MessageOverviewPlaceholder: {
		AR: "سيتم ربط نظرة الاشتراكات هنا بعد إضافة نظام الاشتراكات.",
		EN: "Subscription overview will be connected here after the subscription system is added.",
	},
	MessageRevenuePlaceholder: {
		AR: "سيتم ربط الإيرادات هنا بعد إضافة الدفع.",
		EN: "Revenue will be connected here after payment is added.",
	},
	MessagePurchasesPlaceholder: {
		AR: "سيتم ربط المشتريات هنا بعد إضافة الدفع.",
		EN: "Purchases will be connected here after payment is added.",
	},
	MessageVideosPlaceholder: {
		AR: "إدارة الفيديوهات" + menuDivider + "اختر الفيديو الذي تريد تحديثه.",
		EN: "Video management" + menuDivider + "Choose the video you want to update.",
	},
	MessageSubscriptionOptions: {
		AR: "خيارات الاشتراك" + menuDivider + "اختر الخطة التي تريد تعديل خياراتها.",
		EN: "Subscription options" + menuDivider + "Choose the plan you want to update.",
	},
	MessagePlanSubscriptionOptions: {
		AR: "خيارات %s" + menuDivider + "السعر: %s USDC\nالسعر بالنجوم: %s Stars\nفيديو الشراء: %s\nرابط متجر الهدية:\n%s",
		EN: "%s options" + menuDivider + "Price: %s USDC\nStars price: %s Stars\nPurchase video: %s\nGift store link:\n%s",
	},
	MessageManualLinksTitle: {
		AR: "روابط البيع اليدوي" + menuDivider + "اختر مدة الاشتراك لإنشاء رابط بيع يدوي. الرابط صالح لأول مستخدم يدخل منه فقط.",
		EN: "Manual Sale Links" + menuDivider + "Choose a subscription duration to create a manual sale link. The link is valid for the first user who joins through it only.",
	},
	MessageManualLinkCreated: {
		AR: "روابط البيع اليدوي" + menuDivider + "رابط بيع يدوي لاشتراك %s:\n<code>%s</code>\n\nعند دخول أول مستخدم من هذا الرابط سيتم تسجيل مدة الاشتراك من وقت دخوله.",
		EN: "Manual Sale Links" + menuDivider + "Manual sale link for %s:\n<code>%s</code>\n\nWhen the first user joins through this link, the subscription duration will start from their join time.",
	},
	MessageManualLinkFailed: {
		AR: "روابط البيع اليدوي" + menuDivider + "تعذر إنشاء رابط البيع اليدوي. حاول مرة أخرى.",
		EN: "Manual Sale Links" + menuDivider + "Could not create the manual sale link. Try again.",
	},
	MessageLanguagesTitle: {
		AR: "اللغات" + menuDivider + "اختر اللغة الافتراضية.",
		EN: "Languages" + menuDivider + "Choose the default language.",
	},
	MessageSettingsTitle: {
		AR: "الإعدادات" + menuDivider + "اختر ما تريد تحديثه.",
		EN: "Settings" + menuDivider + "Choose what you want to update.",
	},
	MessageGuidedImagesTitle: {
		AR: "الصور الإرشادية" + menuDivider + "اختر الصورة الإرشادية التي تريد تحديثها.",
		EN: "Guided images" + menuDivider + "Choose the guided image you want to update.",
	},
	MessageLanguageUpdatedAR: {
		AR: "تم ضبط اللغة الافتراضية على العربية.",
		EN: "Default language was set to Arabic.",
	},
	MessageLanguageUpdatedEN: {
		AR: "تم ضبط اللغة الافتراضية على الإنجليزية.",
		EN: "Default language was set to English.",
	},
	MessageVisitsTitle: {
		AR: "إحصائيات الزيارات" + menuDivider + "إجمالي /start: %d\nعدد المستخدمين الفريدين: %d",
		EN: "Visits analytics" + menuDivider + "Total /start: %d\nUnique users: %d",
	},
	MessagePromoVideoMissing: {
		AR: "لم يتم ضبط الفيديو الترويجي بعد. هذه رسالة تجريبية مكانه.",
		EN: "The promotional video is not configured yet. This is a temporary fallback message.",
	},
	MessagePurchaseVideoMissing: {
		AR: "لم يتم ضبط فيديو الشراء بعد. هذه رسالة تجريبية مكانه.",
		EN: "The purchase video is not configured yet. This is a temporary fallback message.",
	},
	MessageSendPromoVideo: {
		AR: "أرسل الآن الفيديو الترويجي في هذه المحادثة.",
		EN: "Send the promotional video in this chat now.",
	},
	MessageSendPurchaseVideo: {
		AR: "أرسل الآن فيديو الشراء في هذه المحادثة.",
		EN: "Send the purchase video in this chat now.",
	},
	MessageSendVerificationImage: {
		AR: "أرسل الآن صورة توضح كود التحقق في هذه المحادثة.",
		EN: "Send the image that explains the verification code in this chat now.",
	},
	MessageSendGiftCodeImage: {
		AR: "أرسل الآن صورة توضح كود الهدية في هذه المحادثة.",
		EN: "Send the image that explains the gift/redeem code in this chat now.",
	},
	MessageSendPlanPrice: {
		AR: "أرسل السعر الجديد بالدولار USDC لهذه الخطة. مثال: 25",
		EN: "Send the new USDC price for this plan. Example: 25",
	},
	MessageSendPlanStarsPrice: {
		AR: "أرسل السعر الجديد بنجوم تيليجرام لهذه الخطة. مثال: 500",
		EN: "Send the new Telegram Stars price for this plan. Example: 500",
	},
	MessageSendGiftStoreLink: {
		AR: "أرسل رابط المتجر الذي يمكن للمستخدم شراء بطاقة الهدية منه.",
		EN: "Send the store link where the user can buy the gift card.",
	},
	MessageGiftCardDescriptionPrompt: {
		AR: "أرسل وصف الدفع ببطاقة الهدية الذي سيظهر للمستخدمين.",
		EN: "Send the Gift Card payment description that will be shown to users.",
	},
	MessageCurrentGiftCardDescription: {
		AR: "وصف الدفع ببطاقة الهدية الحالي",
		EN: "Current Gift Card payment description",
	},
	MessageGiftCardDescription: {
		AR: "الدفع ببطاقة الهدية\n\nنقبل فقط بطاقات هدايا Binance USDC أو USDT.\n\nشاهد الفيديو لتفهم كيف تتم العملية. الأمر سهل جدًا.\n\nبمجرد إرسال كود الهدية بنجاح ستحصل على رابط الانضمام إلى القناة الخاصة.",
		EN: "Gift card payment\n\nWe only accept Binance USDC/USDT gift cards.\n\nWatch the video to understand how the process works. It is simple.\n\nOnce the gift code is submitted successfully, you will receive the private channel invite link.",
	},
	MessageGiftCardPaymentDetails: {
		AR: "المبلغ المطلوب: %s USDC\n\nيمكنك شراء بطاقة الهدية من هنا:\n%s",
		EN: "Required amount: %s USDC\n\nYou can buy the gift card here:\n%s",
	},
	MessageSubscriptionOptionSaved: {
		AR: "تم حفظ خيار الاشتراك.",
		EN: "Subscription option saved.",
	},
	MessageVideoSavedPromo: {
		AR: "تم حفظ الفيديو الترويجي.",
		EN: "Promotional video saved.",
	},
	MessageVideoSavedPurchase: {
		AR: "تم حفظ فيديو الشراء.",
		EN: "Purchase video saved.",
	},
	MessageImageSavedVerification: {
		AR: "تم حفظ صورة كود التحقق.",
		EN: "Verification code image saved.",
	},
	MessageImageSavedGiftCode: {
		AR: "تم حفظ صورة كود الهدية.",
		EN: "Gift/redeem code image saved.",
	},
	MessageExpectedVideo: {
		AR: "المطلوب الآن إرسال فيديو فقط.",
		EN: "A video is expected now.",
	},
	MessageExpectedImage: {
		AR: "المطلوب الآن إرسال صورة فقط. يمكنك الإلغاء أو الرجوع من الأزرار بالأسفل.",
		EN: "An image is expected now. You can cancel or go back using the buttons below.",
	},
	MessageFlowCancelled: {
		AR: "تم إلغاء العملية.",
		EN: "Flow cancelled.",
	},
	MessagePlanAmountMissing: {
		AR: "لم يتم ضبط سعر هذه الخطة بعد.",
		EN: "This plan price is not configured yet.",
	},
	MessageSendReference: {
		AR: "الدفع ببطاقة الهدية\n\nالمبلغ المطلوب: %s دولار\n\nنقبل فقط بطاقات هدايا Binance USDC.\n\nيمكنك شراء بطاقة الهدية من هنا:\n%s\n\nشاهد الفيديو لتفهم كيف تتم العملية. الأمر سهل جدًا.\n\nبمجرد إرسال كود الهدية بنجاح ستحصل على رابط الانضمام إلى القناة الخاصة.",
		EN: "Gift card payment\n\nRequired amount: %s USDC\n\nWe only accept Binance USDC gift cards.\n\nYou can buy the gift card here:\n%s\n\nWatch the video to understand how the process works. It is simple.\n\nOnce the gift code is submitted successfully, you will receive the private channel invite link.",
	},
	MessageReferenceVerified: {
		AR: "✅ تم التحقق من كود التحقق بنجاح.\n\nالعملة: %s\nالمبلغ: %s دولار\n\nيرجى إرسال كود الهدية المرتبط بهذه البطاقة الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "✅ Verification code confirmed.\n\nCurrency: %s\nAmount: %s USDC\n\nPlease send the related gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageReferenceInvalid: {
		AR: "⚠️ تعذر التحقق من كود التحقق.\n\n🔢 تأكد من إرسال كود التحقق المكوّن من 16 رقمًا، ثم أرسله هنا مرة أخرى.\n\nمثال:\n1234567890123456\n\n🎁 إذا لم يكن كود التحقق متاحًا لديك، يمكنك الانتقال لإرسال كود الهدية من الزر بالأسفل.",
		EN: "⚠️ Could not verify the verification code.\n\n🔢 Make sure you sent the 16-digit verification code, then send it here again.\n\nExample:\n1234567890123456\n\n🎁 If you do not have the verification code, you can move to sending the gift code using the button below.",
	},
	MessageCodeInvalid: {
		AR: "الكود الذي أرسلته غير صالح.\n\nكود التحقق يجب أن يتكوّن من 16 رقمًا.\nمثال:\n1234567890123456\n\nكود الهدية يجب أن يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "The code you sent is not valid.\n\nThe verification code must be 16 digits.\nExample:\n1234567890123456\n\nThe gift code must be 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageVerificationCodeInvalid: {
		AR: "⚠️ الكود الذي أرسلته غير صالح.\n\n🔢 يرجى إرسال كود التحقق الصحيح المكوّن من 16 رقمًا هنا مباشرة.\nمثال:\n1234567890123456\n\n🎁 إذا لم يكن كود التحقق متاحًا لديك، يمكنك الانتقال لإرسال كود الهدية من الزر بالأسفل.",
		EN: "⚠️ The code you sent is not valid.\n\n🔢 Please send the correct 16-digit verification code here directly.\nExample:\n1234567890123456\n\n🎁 If you do not have the verification code, you can move to sending the gift code using the button below.",
	},
	MessageGiftCodeInvalid: {
		AR: "⚠️ الكود الذي أرسلته غير صالح.\n\n🎁 يرجى إرسال كود الهدية المكوّن من 16 خانة من الأحرف والأرقام هنا مباشرة.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "⚠️ The code you sent is not valid.\n\n🎁 Please send the 16-character gift code here directly.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageInvalidLimitHit: {
		AR: "تم تجاوز عدد المحاولات غير الصحيحة. يرجى المحاولة مرة أخرى غدًا أو التواصل معنا برسالة مباشرة.",
		EN: "Too many incorrect attempts. Please try again tomorrow or contact us directly.",
	},
	MessageVerifyLimitHit: {
		AR: "تم إيقاف التحقق مؤقتًا بعد محاولتين غير صحيحتين. يمكنك المحاولة مرة أخرى بعد ساعة، أو التواصل معنا برسالة مباشرة.",
		EN: "Verification is temporarily paused after two incorrect attempts. You can try again after 1 hour, or contact us directly.",
	},
	MessageAmountMismatch: {
		AR: "هذه البطاقة لا تطابق المبلغ المطلوب. نقبل فقط بطاقات USDC بمبلغ لا يقل عن %s USDC.",
		EN: "The gift card does not match the selected plan.\nRequired: %s USDC\nFound: %s %s",
	},
	MessageUnsupportedToken: {
		AR: "الكود صالح لكن نوع العملة هو %s. نحن نقبل USDC فقط هنا. تواصل معنا برسالة مباشرة لحل المشكلة.",
		EN: "The code is valid, but the currency is %s. We only accept USDC here. Contact us directly to solve it.",
	},
	MessageAmountTooLow: {
		AR: "المبلغ الموجود هو %s USDC، وهو أقل من المبلغ المطلوب %s USDC. تواصل معنا برسالة مباشرة لحل المشكلة.",
		EN: "The amount is %s USDC, which is lower than the required %s USDC. Contact us directly to solve it.",
	},
	MessageSendRedeemCode: {
		AR: "✅ تم التحقق من كود التحقق بنجاح.\n\nالعملة: %s\nالمبلغ: %s دولار\n\nيرجى إرسال كود الهدية المرتبط بهذه البطاقة الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "✅ Verification code confirmed.\n\nCurrency: %s\nAmount: %s USDC\n\nPlease send the related gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageRedeemSuccess: {
		AR: "✅ تم تأكيد الدفع بنجاح.\n\n🔗 رابط الانضمام إلى القناة الخاصة:\n%s\n\nاضغط على الرابط، ثم اطلب الانضمام إلى القناة. ستتم الموافقة على طلبك فورًا. بعد ذلك، اضغط على الرابط مرة أخرى لفتح القناة.\n\n📅 الاشتراك صالح حتى:\n%s\n\nشكرًا لدعمك.",
		EN: "✅ Payment confirmed successfully.\n\n🔗 Private channel invite link:\n%s\n\nClick the link, then request to join the channel. Your request will be approved immediately. After that, click the link again to open the channel.\n\n📅 Subscription valid until:\n%s\n\nThank you for your support.",
	},
	MessageActiveSubscriptionLink: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ اشتراكك لا يزال فعالاً.\n\n🔗 رابط جديد للانضمام إلى القناة الخاصة:\n%s\n\nاضغط على الرابط، ثم اطلب الانضمام إلى القناة. ستتم الموافقة على طلبك فورًا. بعد ذلك، اضغط على الرابط مرة أخرى لفتح القناة.\n\n📅 الاشتراك صالح حتى:\n%s",
		EN: "👤 Manage Subscription" + menuDivider + "✅ Your subscription is still active.\n\n🔗 New private channel invite link:\n%s\n\nClick the link, then request to join the channel. Your request will be approved immediately. After that, click the link again to open the channel.\n\n📅 Subscription valid until:\n%s",
	},
	MessageActiveSubscriptionInside: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ اشتراكك لا يزال فعالاً وأنت موجود بالفعل داخل القناة الخاصة.\n\n📅 الاشتراك صالح حتى:\n%s",
		EN: "👤 Manage Subscription" + menuDivider + "✅ Your subscription is still active and you are already inside the private channel.\n\n📅 Subscription valid until:\n%s",
	},
	MessageManageSubscription: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "📅 ينتهي اشتراكك في: %s\n📍 حالة العضوية: %s",
		EN: "👤 Manage Subscription" + menuDivider + "📅 Subscription ends: %s\n📍 Channel status: %s",
	},
	MessageSubscriptionAlreadyInside: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "✅ أنت موجود بالفعل داخل القناة الخاصة.\n\nإذا كنت تعتقد أن هذه المعلومة غير صحيحة، يرجى التواصل معنا عبر قناتنا العامة.",
		EN: "👤 Manage Subscription" + menuDivider + "✅ You are already inside the private channel.\n\nIf you think this is incorrect, please contact us through our public channel.",
	},
	MessageNoActiveSubscription: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "لا يوجد لديك اشتراك فعال حاليًا.",
		EN: "👤 Manage Subscription" + menuDivider + "You do not currently have an active subscription.",
	},
	MessageSubscriptionStatusError: {
		AR: "👤 إدارة الاشتراك" + menuDivider + "تعذر التحقق من حالة عضويتك الآن. حاول مرة أخرى لاحقًا.",
		EN: "👤 Manage Subscription" + menuDivider + "Could not check your channel status right now. Please try again later.",
	},
	MessageRedeemFailed: {
		AR: "تعذر التحقق من كود الهدية. تأكد من صحة الكود وأنه لم يتم استخدامه من قبل، ثم أرسل الكود الصحيح مرة أخرى.",
		EN: "Could not redeem the gift code. Make sure the code is correct and has not been used before, then send it again.",
	},
	MessageRedeemLimitHit: {
		AR: "تم إيقاف محاولات التحقق من كود الهدية مؤقتًا. يرجى المحاولة مرة أخرى غدًا أو التواصل معنا برسالة مباشرة.",
		EN: "Gift code redeem attempts are temporarily paused. Please try again tomorrow or contact us directly.",
	},
	MessageInviteLinkFailed: {
		AR: "✅ تم تأكيد الدفع بنجاح.\n\nتعذر إنشاء رابط الانضمام تلقائيًا الآن. يرجى التواصل معنا برسالة مباشرة وسنرسل لك رابط القناة الخاصة.\n\n📅 الاشتراك صالح حتى:\n%s",
		EN: "✅ Payment confirmed successfully.\n\nCould not create the invite link automatically right now. Please contact us directly and we will send you the private channel link.\n\n📅 Subscription valid until:\n%s",
	},
	MessagePaymentTryLater: {
		AR: "حدث خطأ في الدفع. حاول لاحقاً.",
		EN: "A payment error occurred. Please try again later.",
	},
	MessageStatusOverview: {
		AR: "نظرة عامة على الاشتراكات" + menuDivider + "الاشتراكات النشطة: %d\nالاشتراكات المنتهية: %d",
		EN: "Subscription overview" + menuDivider + "Active subscriptions: %d\nExpired subscriptions: %d",
	},
	MessageRevenueOverview: {
		AR: "الإيرادات" + menuDivider + "إجمالي الإيرادات: %s USDC\nعدد المدفوعات الناجحة: %d",
		EN: "Revenue" + menuDivider + "Total revenue: %s USDC\nSuccessful payments: %d",
	},
	MessagePurchasesOverview: {
		AR: "آخر عمليات الشراء" + menuDivider + "%s",
		EN: "Recent purchases" + menuDivider + "%s",
	},
	MessagePromptSendCode: {
		AR: "✅ تم التحقق من كود التحقق بنجاح.\n\nالعملة: %s\nالمبلغ: %s دولار\n\nيرجى إرسال كود الهدية المرتبط بهذه البطاقة الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "✅ Verification code confirmed.\n\nCurrency: %s\nAmount: %s USDC\n\nPlease send the related gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageSendVerificationCode: {
		AR: "يرجى إرسال كود التحقق الخاص بالبطاقة إن كان متاحًا.\n\nنطلب كود التحقق لأنه يساعدنا على التأكد من أن البطاقة صالحة، وأن العملة USDC، وأن المبلغ مطابق للخطة قبل أن ترسل كود الهدية الحقيقي.\n\nكود التحقق اختياري، وبعض البائعين لا يرسلونه مع كود الهدية. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.\n\nكود التحقق يتكوّن من 16 رقمًا.\nمثال:\n1234567890123456",
		EN: "Please send the card verification code if it is available.\n\nWe ask for the verification code because it lets us confirm that the card is valid, the currency is USDC, and the amount matches your plan before you send the real gift code.\n\nThe verification code is optional. Some vendors do not provide it with the gift code. If you do not have it, press the button to move to sending the gift code.\n\nThe verification code is 16 digits.\nExample:\n1234567890123456",
	},
	MessageSendReferenceFirst: {
		AR: "يرجى إرسال كود التحقق الخاص بالبطاقة أولًا إن كان متاحًا.\n\nنطلب كود التحقق لأنه يساعدنا على التأكد من أن البطاقة صالحة، وأن العملة USDC، وأن المبلغ مطابق للخطة قبل أن ترسل كود الهدية الحقيقي.\n\nكود التحقق اختياري، وبعض البائعين لا يرسلونه مع كود الهدية. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.\n\nكود التحقق يتكوّن من 16 رقمًا.\nمثال:\n1234567890123456",
		EN: "Please send the card verification code first if it is available.\n\nWe ask for the verification code because it lets us confirm that the card is valid, the currency is USDC, and the amount matches your plan before you send the real gift code.\n\nThe verification code is optional. Some vendors do not provide it with the gift code. If you do not have it, press the button to move to sending the gift code.\n\nThe verification code is 16 digits.\nExample:\n1234567890123456",
	},
	MessageSendGiftCodeDirect: {
		AR: "يرجى إرسال كود الهدية الآن.\n\nكود الهدية يتكوّن من 16 خانة من الأحرف والأرقام.\nمثال:\nA1B2C3D4E5F6G7H8",
		EN: "Please send the gift code now.\n\nThe gift code is 16 letters and numbers.\nExample:\nA1B2C3D4E5F6G7H8",
	},
	MessageGiftCodeBeforeVerify: {
		AR: "يبدو أنك أرسلت كود الهدية، وليس كود التحقق.\n\nنطلب كود التحقق أولًا لأنه يساعدنا على التأكد من صلاحية البطاقة، ونوع العملة، والمبلغ قبل إرسال كود الهدية الحقيقي.\n\nيرجى إرسال كود التحقق المكوّن من 16 رقمًا إن كان متاحًا.\nمثال:\n1234567890123456\n\nكود التحقق اختياري. إذا لم يكن متاحًا لديك، اضغط على زر الانتقال لإرسال كود الهدية.",
		EN: "It looks like you sent the gift code, not the verification code.\n\nWe ask for the verification code first because it helps us confirm the card validity, currency, and amount before you send the real gift code.\n\nPlease send the 16-digit verification code if it is available.\nExample:\n1234567890123456\n\nThe verification code is optional. If you do not have it, press the button to move to sending the gift code.",
	},
	MessageChoosePaymentMethod: {
		AR: "خطة %s" + menuDivider + "اختر طريقة الدفع.\n\nالسعر ببطاقة الهدية: %s USDC\nالسعر بنجوم تيليجرام: %s Stars",
		EN: "%s subscription" + menuDivider + "Choose a payment method.\n\nGift card price: %s USDC\nTelegram Stars price: %s Stars",
	},
	MessageTONPaymentInstructions: {
		AR: "💎 الدفع بمحفظة تيليجرام\n\nالخطة: %s\nالمبلغ: %s TON\n\nأرسل المبلغ إلى العنوان:\n%s\n\nتعليق الدفع:\n%s\n\nبعد إتمام الدفع اضغط زر التحقق من الدفع.",
		EN: "💎 Telegram Wallet payment\n\nPlan: %s\nAmount: %s TON\n\nSend the amount to:\n%s\n\nPayment comment:\n%s\n\nAfter paying, press Check Payment.",
	},
	MessageTONPaymentMissingConfig: {
		AR: "الدفع بمحفظة تيليجرام غير متاح حالياً. حاول طريقة بطاقة الهدية.",
		EN: "Telegram Wallet payment is not available right now. Please use the gift-card method.",
	},
	MessageTONPaymentNotFound: {
		AR: "لم يتم العثور على الدفع بعد. تأكد من إرسال نفس المبلغ ونفس تعليق الدفع، ثم حاول مرة أخرى بعد قليل.",
		EN: "Payment was not found yet. Make sure you sent the exact amount with the exact payment comment, then try again shortly.",
	},
	MessageTONPaymentExpired: {
		AR: "انتهت صلاحية طلب الدفع. اختر الخطة مرة أخرى لإنشاء طلب جديد.",
		EN: "This payment request expired. Choose the plan again to create a new request.",
	},
	MessageStarsPaymentMissingConfig: {
		AR: "الدفع بنجوم تيليجرام غير متاح حالياً. حاول طريقة بطاقة الهدية.",
		EN: "Telegram Stars payment is not available right now. Please use the gift-card method.",
	},
	MessageStarsInvoiceTitle: {
		AR: "اشتراك %s",
		EN: "%s subscription",
	},
	MessageStarsInvoiceDescription: {
		AR: "ادفع بنجوم تيليجرام لتفعيل الاشتراك والحصول على رابط القناة الخاصة تلقائياً.",
		EN: "Pay with Telegram Stars to activate the subscription and receive the private channel link automatically.",
	},
	MessageStarsPreCheckoutFailed: {
		AR: "تعذر تأكيد فاتورة نجوم تيليجرام. اختر الخطة مرة أخرى وحاول من جديد.",
		EN: "Could not confirm the Telegram Stars invoice. Choose the plan again and try again.",
	},
	MessagePaymentMethodComingSoon: {
		AR: "طريقة الدفع هذه قادمة قريباً. يرجى تجربة طريقة دفع أخرى.",
		EN: "This payment method is coming soon. Please try a different method.",
	},
}
