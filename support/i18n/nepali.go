package i18n

// nepali holds the Nepali of every message the server sends people, keyed
// by the exact English the handlers write. Keep an entry in step when you
// change a message's English (TestCatalogueMessagesAreStillSent checks that
// each English message here is still in the code).
var nepali = catalogue([][2]string{
	// Order page (customers).
	{"Enter a 10-digit mobile number that starts with 98 or 97, or leave it empty.", "९८ वा ९७ बाट सुरु हुने १० अङ्कको मोबाइल नम्बर लेख्नुहोस्, वा खाली छोड्नुहोस्।"},
	{"This shop isn't taking online orders right now. Please ask at the counter.", "यो पसलले अहिले अनलाइन अर्डर लिइरहेको छैन। कृपया काउन्टरमा सोध्नुहोस्।"},
	{"This shop isn't taking online orders right now.", "यो पसलले अहिले अनलाइन अर्डर लिइरहेको छैन।"},
	{"Add at least one file to print.", "प्रिन्ट गर्न कम्तीमा एउटा फाइल थप्नुहोस्।"},
	{"This shop doesn't offer one of the paper, colour, sides or binding options you picked. Please choose another.", "तपाईंले छान्नुभएको कागज, रङ, पाना वा बाइन्डिङमध्ये एउटा यो पसलमा छैन। कृपया अर्को छान्नुहोस्।"},
	{"This order is too large to price. Please lower the number of copies.", "यो अर्डर मूल्य निकाल्न धेरै ठूलो भयो। कृपया कपी घटाउनुहोस्।"},
	{"Add the photo for your passport-size photos.", "पासपोर्ट साइज फोटोका लागि फोटो थप्नुहोस्।"},
	{"Choose 8 or 16 photos on a sheet.", "एउटा पानामा ८ वा १६ फोटो छान्नुहोस्।"},
	{"One of your files is still being converted. Please wait until it shows its page count, then send again.", "तपाईंको एउटा फाइल अझै बदलिँदै छ। पाना सङ्ख्या नदेखाएसम्म पर्खनुहोस्, अनि फेरि पठाउनुहोस्।"},
	{"This shop doesn't print passport-size photo sheets. Please remove them or ask at the counter.", "यो पसलले पासपोर्ट साइज फोटो छाप्दैन। कृपया हटाउनुहोस् वा काउन्टरमा सोध्नुहोस्।"},
	{"This order has no files.", "यो अर्डरमा कुनै फाइल छैन।"},

	// Uploads.
	{"The shop can't take more files right now. Please try again later or bring the file to the counter.", "पसलले अहिले थप फाइल लिन सक्दैन। केही बेरपछि फेरि प्रयास गर्नुहोस् वा फाइल काउन्टरमा ल्याउनुहोस्।"},
	{"Too many files have been sent today. Please bring the rest to the counter, or try again tomorrow.", "आज धेरै फाइल पठाइसकियो। बाँकी काउन्टरमा ल्याउनुहोस्, वा भोलि फेरि प्रयास गर्नुहोस्।"},
	{"The shop is busy reading other files. Please tap Retry in a few seconds.", "पसलले अरू फाइल पढिरहेको छ। केही सेकेन्डपछि फेरि प्रयास थिच्नुहोस्।"},
	{"This file holds too much to print here. Please save it as a PDF and upload that.", "यो फाइल यहाँ प्रिन्ट गर्न धेरै ठूलो छ। कृपया PDF बनाएर त्यो अपलोड गर्नुहोस्।"},
	{"We couldn't read this file. Please upload a PDF, JPG, PNG or WebP that isn't password protected.", "यो फाइल पढ्न सकिएन। पासवर्ड नभएको PDF, JPG, PNG वा WebP अपलोड गर्नुहोस्।"},
	{"This shop can't open Word or PowerPoint files. Please save the file as a PDF and upload that.", "यो पसलले Word वा PowerPoint फाइल खोल्न सक्दैन। कृपया PDF बनाएर त्यो अपलोड गर्नुहोस्।"},
	{"This type of file can't be printed here. Please choose a PDF, Word or PowerPoint file, or a JPG, PNG or WebP photo.", "यस्तो फाइल यहाँ प्रिन्ट हुँदैन। PDF, Word वा PowerPoint फाइल, वा JPG, PNG वा WebP फोटो छान्नुहोस्।"},
	{"This type of file can't be printed here. Please choose a PDF, JPG, PNG or WebP.", "यस्तो फाइल यहाँ प्रिन्ट हुँदैन। PDF, JPG, PNG वा WebP छान्नुहोस्।"},
	{"This shop can't open Word or PowerPoint files right now. Please save the file as a PDF and upload that.", "यो पसलले अहिले Word वा PowerPoint फाइल खोल्न सक्दैन। कृपया PDF बनाएर त्यो अपलोड गर्नुहोस्।"},
	{"This file took too long to convert. Please save it as a PDF and upload that.", "यो फाइल बदल्न धेरै समय लाग्यो। कृपया PDF बनाएर त्यो अपलोड गर्नुहोस्।"},
	{"We couldn't open this file. Check that it opens on your phone or computer and isn't password protected, or save it as a PDF and upload that.", "यो फाइल खोल्न सकिएन। तपाईंको फोन वा कम्प्युटरमा खुल्छ र पासवर्ड छैन भनी जाँच्नुहोस्, वा PDF बनाएर अपलोड गर्नुहोस्।"},
	{"The converted file couldn't be read. Please save it as a PDF and upload that.", "बदलिएको फाइल पढ्न सकिएन। कृपया PDF बनाएर त्यो अपलोड गर्नुहोस्।"},
	{"Uploads must come from this site.", "फाइल यही साइटबाट मात्र पठाउन सकिन्छ।"},

	// Page ranges.
	{"This file has no pages to print.", "यो फाइलमा प्रिन्ट गर्ने पाना छैन।"},
	{"That page range is too long. Use ranges such as 1-5, 8.", "पाना दायरा धेरै लामो भयो। 1-5, 8 जस्तो लेख्नुहोस्।"},
	{"Enter pages such as 1-5, 8, or leave it empty for all pages.", "1-5, 8 जस्तो पाना लेख्नुहोस्, वा सबै पानाका लागि खाली छोड्नुहोस्।"},
	{"Page numbers start at 1.", "पाना नम्बर 1 बाट सुरु हुन्छ।"},
	{"This file has only 1 page.", "यो फाइलमा 1 पाना मात्र छ।"},

	// Payments (customers).
	{"This shop doesn't take QR payments here. Please pay at the counter.", "यो पसलले यहाँ QR भुक्तानी लिँदैन। कृपया काउन्टरमा तिर्नुहोस्।"},
	{"This order doesn't need paying now. Reload to see where it is.", "यो अर्डर अहिले तिर्नुपर्दैन। अवस्था हेर्न पेज रिलोड गर्नुहोस्।"},
	{"This way of paying isn't available. Please pay at the counter.", "यो भुक्तानी तरिका उपलब्ध छैन। कृपया काउन्टरमा तिर्नुहोस्।"},
	{"Online payment isn't available right now. Please pay at the counter.", "अहिले अनलाइन भुक्तानी उपलब्ध छैन। कृपया काउन्टरमा तिर्नुहोस्।"},
	{"Khalti takes payments of Rs 10 or more. Please pay at the counter.", "Khalti ले रु. १० वा बढीको भुक्तानी मात्र लिन्छ। कृपया काउन्टरमा तिर्नुहोस्।"},
	{"Khalti isn't answering right now. Please try again in a minute, or pay at the counter.", "Khalti ले अहिले जवाफ दिइरहेको छैन। एक मिनेटपछि फेरि प्रयास गर्नुहोस्, वा काउन्टरमा तिर्नुहोस्।"},

	// Receipts and files.
	{"A cancelled order has no bill.", "रद्द भएको अर्डरको बिल हुँदैन।"},
	{"This order's receipt is ready once it's paid.", "भुक्तानी भएपछि यो अर्डरको रसिद तयार हुन्छ।"},
	{"This file was deleted after the order was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send it again.", "अर्डर सकिएपछि यो फाइल मेटियो, किनकि Chhapo ले ग्राहकका फाइल केही दिन मात्र राख्छ। ग्राहकलाई फेरि पठाउन भन्नुहोस्।"},
	{"This photo was deleted after the order was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send it again.", "अर्डर सकिएपछि यो फोटो मेटियो, किनकि Chhapo ले ग्राहकका फाइल केही दिन मात्र राख्छ। ग्राहकलाई फेरि पठाउन भन्नुहोस्।"},
	{"This order's files were deleted after it was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send them again.", "अर्डर सकिएपछि यसका फाइल मेटिए, किनकि Chhapo ले ग्राहकका फाइल केही दिन मात्र राख्छ। ग्राहकलाई फेरि पठाउन भन्नुहोस्।"},
	{"This photo is too large to lay out on a sheet. Download the photo itself and print it another way.", "यो फोटो पानामा मिलाउन धेरै ठूलो छ। फोटो आफैं डाउनलोड गरेर अर्को तरिकाले प्रिन्ट गर्नुहोस्।"},

	// Sign-up and accounts.
	{"The web address may only use lowercase letters, numbers and single dashes.", "वेब ठेगानामा साना अङ्ग्रेजी अक्षर, अङ्क र एकल ड्यास मात्र हुन सक्छ।"},
	{"Another shop already uses this web address.", "यो वेब ठेगाना अर्को पसलले प्रयोग गरिसकेको छ।"},
	{"Someone already has an account with this email. Log in instead.", "यो इमेलमा पहिल्यै खाता छ। बरु लग इन गर्नुहोस्।"},
	{"Someone already has an account with this email.", "यो इमेलमा पहिल्यै खाता छ।"},
	{"Please agree to use Chhapo fairly.", "कृपया Chhapo उचित तरिकाले प्रयोग गर्ने सहमति दिनुहोस्।"},
	{"Thanks! We'll be in touch once your shop is approved.", "धन्यवाद! तपाईंको पसल स्वीकृत भएपछि हामी सम्पर्क गर्नेछौं।"},
	{"This web address is reserved. Please choose another.", "यो वेब ठेगाना आरक्षित छ। कृपया अर्को छान्नुहोस्।"},
	{"Welcome to Chhapo! Set your prices while we check your shop.", "Chhapo मा स्वागत छ! हामीले पसल जाँच्दा तपाईं आफ्ना मूल्य मिलाउनुहोस्।"},
	{"These credentials do not match our records.", "इमेल वा पासवर्ड मिलेन।"},
	{"Too many login attempts. Please try again in a minute.", "धेरै पटक लग इन प्रयास भयो। एक मिनेटपछि फेरि प्रयास गर्नुहोस्।"},
	{"That took too long. Please sign in again.", "धेरै समय लाग्यो। कृपया फेरि लग इन गर्नुहोस्।"},
	{"Too many wrong codes. Please sign in again.", "धेरै गलत कोड भए। कृपया फेरि लग इन गर्नुहोस्।"},
	{"Type the 6-digit code from your authenticator app.", "प्रमाणीकरण एपको ६ अङ्कको कोड लेख्नुहोस्।"},
	{"That recovery code didn't match, or it was already used.", "त्यो रिकभरी कोड मिलेन, वा पहिल्यै प्रयोग भइसकेको छ।"},
	{"That code didn't match. Type the newest code from your authenticator app.", "कोड मिलेन। प्रमाणीकरण एपको सबैभन्दा नयाँ कोड लेख्नुहोस्।"},
	{"Too many tries. Please wait a minute and try again.", "धेरै पटक प्रयास भयो। एक मिनेट पर्खेर फेरि प्रयास गर्नुहोस्।"},
	{"Your account isn't linked to a shop yet.", "तपाईंको खाता अझै कुनै पसलसँग जोडिएको छैन।"},
	{"This email can't be used for a new account. Please use another one.", "यो इमेल नयाँ खाताका लागि प्रयोग गर्न मिल्दैन। अर्को इमेल प्रयोग गर्नुहोस्।"},
	{"This email can't be used for this account. Please use another one.", "यो इमेल यो खाताका लागि प्रयोग गर्न मिल्दैन। अर्को इमेल प्रयोग गर्नुहोस्।"},
	{"Enter your current password to change your email.", "इमेल बदल्न हालको पासवर्ड लेख्नुहोस्।"},
	{"Account details saved.", "खाताको विवरण सेभ भयो।"},
	{"Password changed.", "पासवर्ड बदलियो।"},
	{"The shop needs at least one owner.", "पसलमा कम्तीमा एक जना मालिक चाहिन्छ।"},
	{"Only the shop's owners can manage its team.", "पसलका मालिकले मात्र टिम मिलाउन सक्छन्।"},
	{"You can't change your own access here. Use your account page, or ask another owner.", "आफ्नै पहुँच यहाँ बदल्न मिल्दैन। खाता पेज प्रयोग गर्नुहोस्, वा अर्को मालिकलाई भन्नुहोस्।"},
	{"Two-factor login is already on.", "दुई-चरण लग इन पहिल्यै खुला छ।"},
	{"That code didn't match. Check the time on your phone and type the newest code from the app.", "कोड मिलेन। फोनको समय जाँचेर एपको सबैभन्दा नयाँ कोड लेख्नुहोस्।"},
	{"Two-factor login is on.", "दुई-चरण लग इन खुला भयो।"},
	{"Two-factor login is off.", "दुई-चरण लग इन बन्द भयो।"},
	{"Turn on two-factor login first.", "पहिले दुई-चरण लग इन खोल्नुहोस्।"},
	{"New recovery codes made. The old ones no longer work.", "नयाँ रिकभरी कोड बने। पुराना कोड अब चल्दैनन्।"},
	{"No account with this email has two-factor login on.", "यो इमेलको कुनै खातामा दुई-चरण लग इन खुला छैन।"},

	// Staff work.
	{"Settings saved.", "सेटिङ सेभ भयो।"},
	{"Discounts saved.", "छुट सेभ भयो।"},
	{"Payment settings saved.", "भुक्तानी सेटिङ सेभ भयो।"},
	{"Receipt details saved.", "रसिदको विवरण सेभ भयो।"},
	{"Payment QR saved. Customers now see it on their order page.", "भुक्तानी QR सेभ भयो। अब ग्राहकले अर्डर पेजमा देख्छन्।"},
	{"Payment QR removed.", "भुक्तानी QR हटाइयो।"},
	{"Expense saved.", "खर्च सेभ भयो।"},
	{"Expense deleted.", "खर्च मेटियो।"},
	{"Account saved.", "खाता सेभ भयो।"},
	{"A PAN or VAT number has 9 digits.", "PAN वा VAT नम्बरमा ९ अङ्क हुन्छ।"},
	{"Enter the shop's VAT number to show VAT on bills.", "बिलमा VAT देखाउन पसलको VAT नम्बर लेख्नुहोस्।"},
	{"We couldn't read this image. Upload a clear photo or screenshot of the QR as JPG, PNG or WebP.", "यो फोटो पढ्न सकिएन। QR को स्पष्ट फोटो वा स्क्रिनसट JPG, PNG वा WebP मा अपलोड गर्नुहोस्।"},
	{"Pick the date the money was spent.", "पैसा खर्च भएको मिति छान्नुहोस्।"},
	{"The date can't be in the future.", "मिति भविष्यको हुन सक्दैन।"},
	{"The date is too far in the past.", "मिति धेरै पुरानो भयो।"},
	{"Add at least one service or file.", "कम्तीमा एउटा सेवा वा फाइल थप्नुहोस्।"},
	{"This order's total is too large. Check the quantities.", "यो अर्डरको जम्मा धेरै ठूलो भयो। सङ्ख्या जाँच्नुहोस्।"},
	{"The shop has no price for one of the paper, colour, sides or binding options picked. Choose another, or set the price in Prices & QR.", "छानिएको कागज, रङ, पाना वा बाइन्डिङमध्ये एउटाको मूल्य पसलमा छैन। अर्को छान्नुहोस्, वा मूल्य र QR मा मूल्य राख्नुहोस्।"},
	{"A shop can have up to 100 services. Switch off or delete one you no longer offer.", "एउटा पसलमा बढीमा १०० सेवा हुन सक्छन्। अब नदिने सेवा बन्द गर्नुहोस् वा मेटाउनुहोस्।"},
	{"Each page price needs a known paper size, colour mode and sides, and can't be negative.", "हरेक पाना मूल्यमा चिनिएको कागज साइज, रङ र पाना चाहिन्छ, र ऋणात्मक हुन सक्दैन।"},
	{"Binding prices need a known binding, can't be negative and can't be more than Rs 10,000.", "बाइन्डिङ मूल्यमा चिनिएको बाइन्डिङ चाहिन्छ, ऋणात्मक हुन सक्दैन र रु. १०,००० भन्दा बढी हुन सक्दैन।"},
	{"Each bulk discount needs its own number of pages (2 or more) and a discount from 1% to 90%.", "हरेक थोक छुटमा आफ्नै पाना सङ्ख्या (२ वा बढी) र १% देखि ९०% सम्मको छुट चाहिन्छ।"},
	{"Paste a Google Maps link to your shop, starting with https://maps.app.goo.gl/ or https://www.google.com/maps/.", "https://maps.app.goo.gl/ वा https://www.google.com/maps/ बाट सुरु हुने पसलको Google Maps लिङ्क टाँस्नुहोस्।"},
	{"Give each day of the week once.", "हप्ताको हरेक दिन एक पटक मात्र दिनुहोस्।"},
	{"Enter an opening time such as 09:00.", "09:00 जस्तो खुल्ने समय लेख्नुहोस्।"},
	{"Enter a closing time such as 19:00.", "19:00 जस्तो बन्द हुने समय लेख्नुहोस्।"},
	{"The closing time must be after the opening time.", "बन्द हुने समय खुल्ने समयभन्दा पछि हुनुपर्छ।"},
	{"The last day can't be before the first day.", "अन्तिम दिन पहिलो दिनभन्दा अघि हुन सक्दैन।"},
	{"This closure is already over.", "यो बिदा सकिइसक्यो।"},
	{"A closure can be at most 90 days long.", "बिदा बढीमा ९० दिनको हुन सक्छ।"},
	{"Add closures up to two years ahead.", "बिदा बढीमा दुई वर्षअगाडिसम्म थप्नुहोस्।"},
	{"A cancelled order's payment can't be changed.", "रद्द भएको अर्डरको भुक्तानी बदल्न मिल्दैन।"},
	{"This order was paid online. Refund it in the eSewa or Khalti merchant portal instead.", "यो अर्डर अनलाइन तिरिएको हो। बरु eSewa वा Khalti मर्चेन्ट पोर्टलबाट फिर्ता गर्नुहोस्।"},
	{"This order is on a credit account. Take it off the account first.", "यो अर्डर उधारो खातामा छ। पहिले खाताबाट हटाउनुहोस्।"},
	{"This would take the account over its credit limit. Ask the owner to raise the limit, or take a payment first.", "यसले खाताको उधारो सीमा नाघ्छ। मालिकलाई सीमा बढाउन भन्नुहोस्, वा पहिले भुक्तानी लिनुहोस्।"},
	{"This account is closed. Ask the owner to reopen it.", "यो खाता बन्द छ। मालिकलाई फेरि खोल्न भन्नुहोस्।"},
	{"Only an unpaid order that isn't cancelled can go on an account. Someone may have just changed it; reload to see.", "रद्द नभएको, नतिरिएको अर्डर मात्र खातामा राख्न मिल्छ। कसैले भर्खर बदलेको हुन सक्छ; रिलोड गरेर हेर्नुहोस्।"},
	{"Pick one of the shop's accounts.", "पसलको कुनै एउटा खाता छान्नुहोस्।"},
	{"This order isn't on an account.", "यो अर्डर कुनै खातामा छैन।"},
	{"A cancelled order stays as it is.", "रद्द भएको अर्डर जस्ताको तस्तै रहन्छ।"},
	{"This is a shared demo login, so its email and password can't be changed. The demo resets every night.", "यो साझा डेमो लग इन हो, त्यसैले यसको इमेल र पासवर्ड बदल्न मिल्दैन। डेमो हरेक रात फेरि सुरु हुन्छ।"},
	{"This is a shared demo login, so two-factor login can't be turned on for it.", "यो साझा डेमो लग इन हो, त्यसैले यसमा दुई-चरण लग इन खोल्न मिल्दैन।"},
	{"The password is incorrect.", "पासवर्ड मिलेन।"},
})

// nepaliPatterns translates messages with parts that change. Placeholders
// match any text; {attribute} is a field name, translated through
// attributes.
var nepaliPatterns = catalogue([][2]string{
	// Customers.
	{"Too many orders from this connection. Please wait {s} seconds and try again.", "यो इन्टरनेटबाट धेरै अर्डर आए। {s} सेकेन्ड पर्खेर फेरि प्रयास गर्नुहोस्।"},
	{"Too many tries. Please wait {s} seconds and try again.", "धेरै पटक प्रयास भयो। {s} सेकेन्ड पर्खेर फेरि प्रयास गर्नुहोस्।"},
	{"Too many tries for this order. Please wait {s} seconds, or pay at the counter.", "यो अर्डरका लागि धेरै पटक प्रयास भयो। {s} सेकेन्ड पर्खनुहोस्, वा काउन्टरमा तिर्नुहोस्।"},
	{"Choose from 1 to {n} sheets.", "१ देखि {n} पानासम्म छान्नुहोस्।"},
	{"Use at most {n} parts in a page range.", "पाना दायरामा बढीमा {n} भाग राख्नुहोस्।"},
	{"Write {part} with the lower page first, such as {a}-{b}.", "{part} मा सानो पाना पहिले लेख्नुहोस्, जस्तै {a}-{b}।"},
	{"This file has only {total} pages, so there's no page {page}.", "यो फाइलमा {total} पाना मात्र छन्, त्यसैले पाना {page} छैन।"},
	{"{range} isn't a page range. Write ranges such as 2-5.", "{range} पाना दायरा होइन। 2-5 जस्तो लेख्नुहोस्।"},
	{"{range} isn't a page number. Use ranges such as 1-5, 8.", "{range} पाना नम्बर होइन। 1-5, 8 जस्तो लेख्नुहोस्।"},

	// Staff.
	{"This order can't move from {from} to {to}. Someone may have just changed it; reload to see where it is now.", "यो अर्डर {from} बाट {to} मा सार्न मिल्दैन। कसैले भर्खर बदलेको हुन सक्छ; अहिलेको अवस्था हेर्न रिलोड गर्नुहोस्।"},
	{"Order {code} updated.", "अर्डर {code} अपडेट भयो।"},
	{"Counter order {code} saved.", "काउन्टर अर्डर {code} सेभ भयो।"},
	{"Order {code} put on account.", "अर्डर {code} उधारो खातामा राखियो।"},
	{"Order {code} taken off the account. It is unpaid again.", "अर्डर {code} खाताबाट हटाइयो। यो फेरि नतिरिएको भयो।"},
	{"Account for {name} opened.", "{name} को खाता खोलियो।"},
	{"Payment recorded for {name}.", "{name} को भुक्तानी लेखियो।"},
	{"{name} can now log in.", "{name} अब लग इन गर्न सक्नुहुन्छ।"},
	{"{name} is now an owner.", "{name} अब मालिक हुनुहुन्छ।"},
	{"{name} is now staff.", "{name} अब कर्मचारी हुनुहुन्छ।"},
	{"{name} was removed from the team.", "{name} लाई टिमबाट हटाइयो।"},
	{"Password changed for {name}.", "{name} को पासवर्ड बदलियो।"},
	{"Two-factor login is off for {email}.", "{email} को दुई-चरण लग इन बन्द भयो।"},
	{"{name} added.", "{name} थपियो।"},
	{"{name} saved.", "{name} सेभ भयो।"},
	{"{name} deleted.", "{name} मेटियो।"},
	{"You can plan at most {n} closures. Remove one first.", "बढीमा {n} बिदा राख्न सकिन्छ। पहिले एउटा हटाउनुहोस्।"},
	{"Signed in with a recovery code. You have {n} left; make new ones on your account page.", "रिकभरी कोडले लग इन भयो। {n} कोड बाँकी छन्; खाता पेजमा नयाँ बनाउनुहोस्।"},
	{"{name} is open. Its owner can log in now.", "{name} खुला भयो। यसका मालिक अब लग इन गर्न सक्नुहुन्छ।"},
	{"{name} is suspended. Customers can't order there.", "{name} निलम्बित भयो। ग्राहकले त्यहाँ अर्डर गर्न सक्दैनन्।"},
	{"{name} is approved and taking online orders.", "{name} स्वीकृत भयो र अनलाइन अर्डर लिँदैछ।"},
	{"{name} is active again.", "{name} फेरि सक्रिय भयो।"},
	{"{name} is paused.", "{name} रोकियो।"},
	{"{name} is taking orders again.", "{name} ले फेरि अर्डर लिँदैछ।"},

	// The framework's own validation messages, for fields without a
	// message of their own.
	{"The {attribute} field is required.", "{attribute} चाहिन्छ।"},
	{"The {attribute} field must not be greater than {n} characters.", "{attribute} बढीमा {n} अक्षरको हुनुपर्छ।"},
	{"The {attribute} field must be at least {n} characters.", "{attribute} कम्तीमा {n} अक्षरको हुनुपर्छ।"},
	{"The {attribute} field must be between {min} and {max}.", "{attribute} {min} देखि {max} सम्म हुनुपर्छ।"},
	{"The {attribute} field must not be greater than {n}.", "{attribute} {n} भन्दा बढी हुनु हुँदैन।"},
	{"The {attribute} field must be at least {n}.", "{attribute} कम्तीमा {n} हुनुपर्छ।"},
	{"The {attribute} field must be a valid email address.", "{attribute} मा सही इमेल ठेगाना लेख्नुहोस्।"},
	{"The {attribute} field must be accepted.", "{attribute} स्वीकार गर्नुपर्छ।"},
	{"The {attribute} field confirmation does not match.", "{attribute} पुष्टि मिलेन।"},
	{"The {attribute} field must be an integer.", "{attribute} पूर्ण अङ्क हुनुपर्छ।"},
	{"The {attribute} field is invalid.", "{attribute} मिलेन।"},
	{"The {attribute} field format is invalid.", "{attribute} को ढाँचा मिलेन।"},
	{"The selected {attribute} is invalid.", "छानिएको {attribute} मिलेन।"},
	{"The {attribute} has already been taken.", "यो {attribute} पहिल्यै प्रयोगमा छ।"},
	{"The {attribute} field must not have more than {n} items.", "{attribute} मा बढीमा {n} वटा हुनुपर्छ।"},
})

// attributes translates the field names in the framework's own messages.
var attributes = catalogue([][2]string{
	{"name", "नाम"},
	{"mobile number", "मोबाइल नम्बर"},
	{"phone", "फोन"},
	{"customer name", "ग्राहकको नाम"},
	{"customer phone", "ग्राहकको फोन"},
	{"note", "नोट"},
	{"items", "फाइलहरू"},
	{"file", "फाइल"},
	{"copies", "कपी"},
	{"colour", "रङ"},
	{"sides", "पाना"},
	{"binding", "बाइन्डिङ"},
	{"pages", "पाना"},
	{"paper size", "कागजको साइज"},
	{"mode", "तरिका"},
	{"email", "इमेल"},
	{"password", "पासवर्ड"},
	{"shop name", "पसलको नाम"},
	{"web address", "वेब ठेगाना"},
	{"owner's name", "मालिकको नाम"},
	{"owner's email", "मालिकको इमेल"},
	{"terms", "सर्त"},
	{"date", "मिति"},
	{"amount", "रकम"},
	{"category", "किसिम"},
	{"code", "कोड"},
	{"PAN/VAT number", "PAN/VAT नम्बर"},
	{"pan/vat number", "PAN/VAT नम्बर"},
	{"collage upload ids", "कोलाज फोटो"},
})

// catalogue turns a list of English and Nepali pairs into a lookup map. A
// list, not a map literal, keeps the entries free of column alignment,
// which different gofmt versions lay out differently for Devanagari text.
func catalogue(pairs [][2]string) map[string]string {
	m := make(map[string]string, len(pairs))
	for _, p := range pairs {
		if _, dup := m[p[0]]; dup {
			panic("i18n: duplicate catalogue entry: " + p[0])
		}
		m[p[0]] = p[1]
	}

	return m
}
