package whatsappwidget

import "strings"

// Messages are the widget texts of one locale.
type Messages struct {
	RedirectingTo, Close, CloseTitle, WeAreAvailable, Online, IconAlt, Offline string
}

// Locales are the bundled translations; set or replace entries to add your own.
var Locales = map[string]Messages{
	"ar":    {"إعادة التوجيه إلى", "إغلاق", "إغلاق الدعم", "نحن متاحون", "متصل", "أيقونة واتساب", "غير متصل"},
	"cs":    {"Přesměrování na", "Zavřít", "Zavřít podporu", "Jsme k dispozici", "Online", "Ikona WhatsApp", "Offline"},
	"de":    {"Weiterleitung zu", "Schließen", "Support schließen", "Wir sind erreichbar", "Online", "WhatsApp-Symbol", "Offline"},
	"en":    {"Redirecting to", "Close", "Close Support", "We are available", "Online", "WhatsApp icon", "Offline"},
	"es":    {"Redirigiendo a", "Cerrar", "Cerrar Soporte", "Estamos disponibles", "En línea", "Icono de WhatsApp", "Desconectado"},
	"fa":    {"درحال انتقال به", "بستن", "بستن پشتیبانی", "ما در دسترس هستیم", "آنلاین", "آیکون واتس‌اپ", "آفلاین"},
	"fr":    {"Redirection vers", "Fermer", "Fermer le support", "Nous sommes disponibles", "En ligne", "Icône WhatsApp", "Hors ligne"},
	"he":    {"מפנה אל", "סגור", "סגור תמיכה", "אנחנו זמינים", "מחובר", "סמל וואטסאפ", "לא מחובר"},
	"id":    {"Mengarahkan ke", "Tutup", "Tutup Dukungan", "Kami tersedia", "Online", "Ikon WhatsApp", "Offline"},
	"it":    {"Reindirizzamento a", "Chiudi", "Chiudi Supporto", "Siamo disponibili", "Online", "Icona WhatsApp", "Offline"},
	"ja":    {"リダイレクト先", "閉じる", "サポートを閉じる", "対応可能です", "オンライン", "WhatsAppアイコン", "オフライン"},
	"nl":    {"Doorsturen naar", "Sluiten", "Ondersteuning sluiten", "Wij zijn beschikbaar", "Online", "WhatsApp-icoon", "Offline"},
	"pl":    {"Przekierowanie do", "Zamknij", "Zamknij wsparcie", "Jesteśmy dostępni", "Online", "Ikona WhatsApp", "Offline"},
	"pt":    {"Redirecionando para", "Fechar", "Fechar Suporte", "Estamos disponíveis", "Online", "Ícone do WhatsApp", "Offline"},
	"pt_BR": {"Redirecionando para", "Fechar", "Fechar Suporte", "Estamos disponíveis", "Online", "Ícone do WhatsApp", "Offline"},
	"pt_PT": {"A redirecionar para", "Fechar", "Fechar Suporte", "Estamos disponíveis", "Online", "Ícone do WhatsApp", "Offline"},
	"sk":    {"Presmerovanie na", "Zavrieť", "Zavrieť podporu", "Sme k dispozícii", "Online", "Ikona WhatsApp", "Offline"},
	"tr":    {"Şuraya yönlendiriliyor", "Kapat", "Desteği Kapat", "Müsaitiz", "Çevrimiçi", "WhatsApp simgesi", "Çevrimdışı"},
}

// Translate returns the texts of locale (pt-BR and pt_BR alike), falling back to its language
// (pt_BR → pt), then to en.
func Translate(locale string) Messages {
	locale = strings.ReplaceAll(locale, "-", "_")
	if m, ok := Locales[locale]; ok {
		return m
	}
	lang, _, _ := strings.Cut(locale, "_")
	if m, ok := Locales[lang]; ok {
		return m
	}
	return Locales["en"]
}

// Messages are the texts of Config.Locale.
func (p *Package) Messages() Messages { return Translate(p.config.Locale) }
