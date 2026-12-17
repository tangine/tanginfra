//ff:func feature=google type=util control=selection
//ff:what displayName — 검증된 계정의 이름 또는 이메일 로컬 부분을 최대 100자로 표시한다
package google

import (
	"strings"
	"unicode/utf8"
)

func displayName(raw, fallback string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		name = fallback
	}
	if utf8.RuneCountInString(name) > 100 {
		return string([]rune(name)[:100])
	}
	return name
}
