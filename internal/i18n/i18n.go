package i18n

type Locale struct{}

func (l *Locale) String(key string, args ...interface{}) string {
	return key
}
