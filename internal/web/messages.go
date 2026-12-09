package web

import (
	"fmt"
	"log/slog"
	"net/http"

	"training-calendar/internal/locale"
)

// messages are the interface's words in each language, by key. Every text the app shows comes
// from them; a test checks that both languages have every key the templates and code use.
var messages = map[locale.Lang]map[string]string{
	locale.English: english,
	locale.Finnish: finnish,
}

// message is a text to show, chosen where the app decides and written in the user's language
// when it is shown. Its arguments fill the text's verbs and are the same in every language,
// such as counts and limits.
type message struct {
	Key  string
	Args []any
}

func msg(key string, args ...any) message { return message{Key: key, Args: args} }

// in writes the message in lang.
func (m message) in(lang locale.Lang) (string, error) {
	text, ok := messages[lang][m.Key]
	if !ok {
		return "", fmt.Errorf("the %s messages lack the key %q; add it to messages_%s.go", lang.Code(), m.Key, lang.Code())
	}
	if len(m.Args) == 0 {
		return text, nil
	}
	return fmt.Sprintf(text, m.Args...), nil
}

// plural is the message key+".one" when n is 1 and key+".other" otherwise, with n as its first
// argument.
func plural(key string, n int, args ...any) message {
	form := ".other"
	if n == 1 {
		form = ".one"
	}
	return msg(key+form, append([]any{n}, args...)...)
}

// refuse answers the request with an error status and a message in the user's language.
func refuse(w http.ResponseWriter, r *http.Request, status int, m message) {
	text, err := m.in(lookOf(r).lang)
	if err != nil {
		slog.Error("write an error message", "err", err)
		text = m.Key
	}
	http.Error(w, text, status)
}
