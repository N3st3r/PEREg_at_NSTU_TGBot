package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	DefaultAPIKey    = "C60A7FB54FB465A6E0530718000A1B96"
	UserAgent        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	nstuAuthStartURL = "https://api.ciu.nstu.ru/v2.0/token/new-nstu-auth"
	nstuRedirectURL  = "https://e-service.ciu.nstu.ru/"
	nstuTokenShowURL = "https://api.ciu.nstu.ru/v2.0/token/new-show"
)

var (
	jwtRe        = regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)
	jwtFullRe    = regexp.MustCompile(`^eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
	tagRe        = regexp.MustCompile(`<[^>]+>`)
	spaceRe      = regexp.MustCompile(`\s+`)
	noscriptRe   = regexp.MustCompile(`(?is)<noscript\b[^>]*>.*?</noscript>`)
	scriptRe     = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	styleRe      = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	titleRe      = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
	formKCRe     = regexp.MustCompile(`(?is)<form[^>]*id=["']kc-form-login["'][^>]*>.*?</form>`)
	formAnyRe    = regexp.MustCompile(`(?is)<form[^>]*action=["'][^"']+["'][^>]*>.*?</form>`)
	actionRe     = regexp.MustCompile(`(?i)action=["']([^"']+)["']`)
	inputTagRe   = regexp.MustCompile(`(?i)<input\b[^>]*>`)
	typeHiddenRe = regexp.MustCompile(`(?i)type=["']hidden["']`)
	nameAttrRe   = regexp.MustCompile(`(?i)name=["']([^"']+)["']`)
	valueAttrRe  = regexp.MustCompile(`(?i)value=["']([^"']*)["']`)
	photoIDRe    = regexp.MustCompile(`photo/(\d+)`)

	kcErrorPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?is)id=["']input-error["'][^>]*>(.*?)</(?:span|div|p)>`),
		regexp.MustCompile(`(?is)class=["'][^"']*alert--(?:error|warning|info)[^"']*["'][^>]*>(.*?)</div>`),
		regexp.MustCompile(`(?is)id=["']kc-error-message["'][^>]*>(.*?)</div>`),
		regexp.MustCompile(`(?is)class=["'][^"']*instruction[^"']*["'][^>]*>(.*?)</p>`),
	}
)

type NstuAuthError struct {
	Msg string
}

func (e *NstuAuthError) Error() string {
	return e.Msg
}

type AuthResult struct {
	BearerToken string            `json:"bearer_token"`
	APIKey      string            `json:"api_key"`
	Cookies     map[string]string `json:"cookies"`
	IDCard      string            `json:"id_card"`
}

type trackingJar struct {
	jar      *cookiejar.Jar
	mu       sync.Mutex
	captured map[string]string
}

func newTrackingJar() (*trackingJar, error) {
	jar, err := cookiejar.New(&cookiejar.Options{})
	if err != nil {
		return nil, err
	}

	return &trackingJar{
		jar:      jar,
		captured: make(map[string]string),
	}, nil
}

func (t *trackingJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	t.jar.SetCookies(u, cookies)

	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	for _, c := range cookies {
		domain := strings.ToLower(strings.TrimPrefix(c.Domain, "."))
		if domain == "" {
			domain = strings.ToLower(u.Hostname())
		}
		if domain == "login2.nstu.ru" {
			continue
		}
		if strings.HasSuffix(domain, "nstu.ru") || domain == "" {
			if c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(now)) {
				delete(t.captured, c.Name)
			} else {
				t.captured[c.Name] = c.Value
			}
		}
	}
}

func (t *trackingJar) Cookies(u *url.URL) []*http.Cookie {
	return t.jar.Cookies(u)
}

func (t *trackingJar) snapshot() map[string]string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[string]string, len(t.captured))
	for k, v := range t.captured {
		out[k] = v
	}
	return out
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}

func stripTags(raw string) string {
	text := tagRe.ReplaceAllString(raw, " ")
	text = html.UnescapeString(text)
	return strings.TrimSpace(spaceRe.ReplaceAllString(text, " "))
}

func extractKCError(pageHTML string) string {
	clean := noscriptRe.ReplaceAllString(pageHTML, "")
	clean = scriptRe.ReplaceAllString(clean, "")
	clean = styleRe.ReplaceAllString(clean, "")

	var foundMsgs []string
	seen := make(map[string]struct{})

	for _, pat := range kcErrorPatterns {
		matches := pat.FindAllStringSubmatch(clean, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			cleaned := truncateRunes(stripTags(m[1]), 220)
			if cleaned == "" {
				continue
			}
			if _, ok := seen[cleaned]; !ok {
				seen[cleaned] = struct{}{}
				foundMsgs = append(foundMsgs, cleaned)
			}
		}
	}

	if len(foundMsgs) > 0 {
		if len(foundMsgs) > 3 {
			foundMsgs = foundMsgs[:3]
		}
		return strings.Join(foundMsgs, " | ")
	}

	if m := titleRe.FindStringSubmatch(clean); len(m) >= 2 {
		if title := truncateRunes(stripTags(m[1]), 120); title != "" {
			return title
		}
	}
	return "Не удалось пройти авторизацию"
}

func resolveURL(baseStr, refStr string) string {
	base, err := url.Parse(baseStr)
	if err != nil {
		return refStr
	}
	ref, err := url.Parse(refStr)
	if err != nil {
		return refStr
	}
	return base.ResolveReference(ref).String()
}

func extractLoginForm(pageHTML, currentURL string) (string, map[string]string) {
	formHTML := formKCRe.FindString(pageHTML)
	if formHTML == "" {
		formHTML = formAnyRe.FindString(pageHTML)
	}
	if formHTML == "" {
		return "", nil
	}

	actionMatch := actionRe.FindStringSubmatch(formHTML)
	if len(actionMatch) < 2 {
		return "", nil
	}

	actionURL := resolveURL(currentURL, html.UnescapeString(actionMatch[1]))
	hiddenFields := make(map[string]string)

	for _, tag := range inputTagRe.FindAllString(formHTML, -1) {
		if !typeHiddenRe.MatchString(tag) {
			continue
		}

		nameM := nameAttrRe.FindStringSubmatch(tag)
		if len(nameM) < 2 {
			continue
		}

		val := ""
		if valM := valueAttrRe.FindStringSubmatch(tag); len(valM) >= 2 {
			val = html.UnescapeString(valM[1])
		}
		hiddenFields[nameM[1]] = val
	}

	return actionURL, hiddenFields
}

func extractTokenFromJSON(body any) string {
	m, ok := body.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"access_token", "token", "jwt", "ACCESS_TOKEN", "TOKEN", "bearer"} {
		if s, ok := m[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	for _, nested := range []string{"data", "DATA", "result"} {
		if child, ok := m[nested]; ok {
			if found := extractTokenFromJSON(child); found != "" {
				return found
			}
		}
	}
	return ""
}

func extractTokenFromURL(urlStr string) string {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}
	tokenKey := []string{"access_token", "token", "jwt", "bearer", "auth_token"}

	for _, rawQS := range []string{parsed.RawQuery, strings.TrimLeft(parsed.Fragment, "/")} {
		if rawQS == "" {
			continue
		}
		params, err := url.ParseQuery(rawQS)
		if err != nil {
			continue
		}

		for _, key := range tokenKey {
			if v := params.Get(key); v != "" {
				return v
			}
		}

		for _, vals := range params {
			for _, val := range vals {
				if jwtFullRe.MatchString(val) {
					return val
				}
			}
		}
	}
	return ""
}

func safeURLSummary(urlStr string) string {
	p, err := url.Parse(urlStr)
	if err != nil {
		return urlStr
	}
	var extra strings.Builder
	if p.RawQuery != "" {
		if q, err := url.ParseQuery(p.RawQuery); err == nil && len(q) > 0 {
			keys := make([]string, 0, len(q))
			for k := range q {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			extra.WriteString("?keys=" + strings.Join(keys, ","))
		}
	}
	if frag := strings.TrimLeft(p.Fragment, "/"); frag != "" {
		if f, err := url.ParseQuery(frag); err == nil && len(f) > 0 {
			keys := make([]string, 0, len(f))
			for k := range f {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			extra.WriteString("#keys=" + strings.Join(keys, ","))
		}
	}
	return p.Host + p.Path + extra.String()
}

func decodeJWTPayload(token string) map[string]any {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}
	var out map[string]any
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return nil
	}
	return out
}

func valueToNonEmptyString(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		s := strings.TrimSpace(val)
		if s == "" || s == "0" {
			return ""
		}
		return s
	case json.Number:
		s := strings.TrimSpace(val.String())
		if s == "" || s == "0" {
			return ""
		}
		return s
	case float64:
		if val == 0 {
			return ""
		}
		return fmt.Sprintf("%.0f", val)

	default:
		return ""
	}
}

func findIDCardInObj(obj any) string {
	switch v := obj.(type) {
	case []any:
		for _, item := range v {
			if found := findIDCardInObj(item); found != "" {
				return found
			}
		}
	case map[string]any:
		for _, key := range []string{"ID_CARD", "id_card", "ID_STUDENT", "STUDENT_ID", "ID", "id"} {
			if s := valueToNonEmptyString(v[key]); s != "" {
				return s
			}
		}
		photoPath := ""
		if p, ok := v["PHOTO_PATH"].(string); ok && p != "" {
			photoPath = p
		} else if p, ok := v["photo_path"].(string); ok && p != "" {
			photoPath = p
		}
		if m := photoIDRe.FindStringSubmatch(photoPath); len(m) >= 2 {
			return m[1]
		}
		for _, nestedKey := range []string{"data", "DATA", "user", "USER", "student", "STUDENT"} {
			if child, ok := v[nestedKey]; ok {
				if found := findIDCardInObj(child); found != "" {
					return found
				}
			}
		}
	}
	return ""
}

func isRedirectStatus(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func tryFetchTokenShow(ctx context.Context, client *http.Client, apiKey string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, nstuTokenShowURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header["ApiKey"] = []string{apiKey}
	req.Header["X-Apikey"] = []string{apiKey}

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	var parsed any
	if err := json.Unmarshal(bodyBytes, &parsed); err == nil {
		if tok := extractTokenFromJSON(parsed); tok != "" {
			return tok
		}
	}
	return jwtRe.FindString(string(bodyBytes))
}

func resolveIDCard(ctx context.Context, client *http.Client, bearerToken, apikey string) (string, string) {
	targetURL := "https://api.ciu.nstu.ru/v2.0/student/get_data/app/get_user_info?disableNotification=true"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err.Error()
	}

	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header["ApiKey"] = []string{apikey}
	req.Header["X-Apikey"] = []string{apikey}
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Sprintf("get_user_info network error: %s", err.Error())
	}

	defer resp.Body.Close()
	rawBytes, _ := io.ReadAll(resp.Body)
	rawText := string(rawBytes)

	var reason string
	if resp.StatusCode == http.StatusOK {
		var info any
		dec := json.NewDecoder(strings.NewReader(rawText))
		dec.UseNumber()
		if err := dec.Decode(&info); err != nil {
			return "", fmt.Sprintf("get_user_info HTTP 200 (не JSON: %s)", truncateRunes(rawText, 120))
		}
		if found := findIDCardInObj(info); found != "" {
			return found, "ok"
		}
		return "", fmt.Sprintf("get_user_info HTTP %d (%s)", resp.StatusCode, truncateRunes(rawText, 160))
	}
	reason = fmt.Sprintf("get_user_info HTTP %d (%s)", resp.StatusCode, truncateRunes(rawText, 160))

	if bearerToken != "" {
		payload := decodeJWTPayload(bearerToken)
		for _, key := range []string{"id_card", "id_student", "student_id"} {
			if s := valueToNonEmptyString(payload[key]); s != "" {
				return s, "ok_from_jwt"
			}
		}
	}

	return "", reason
}

func GetNSTUTokensHTTP(ctx context.Context, username, password string) (*AuthResult, error) {
	jar, err := newTrackingJar()
	if err != nil {
		return nil, err
	}

	followClient := &http.Client{
		Transport: sharedTransport,
		Jar:       jar,
		Timeout:   20 * time.Second,
	}

	noRedirectClient := &http.Client{
		Transport: sharedTransport,
		Jar:       jar,
		Timeout:   20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	startURL := fmt.Sprintf("%s?redirect_url=%s", nstuAuthStartURL, url.QueryEscape(nstuRedirectURL))
	initReq, err := http.NewRequestWithContext(ctx, http.MethodGet, startURL, nil)
	if err != nil {
		return nil, err
	}
	initReq.Header.Set("User-Agent", UserAgent)
	initReq.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	initResp, err := followClient.Do(initReq)
	if err != nil {
		return nil, &NstuAuthError{Msg: fmt.Sprintf("Ошибка соединения с НГТУ: %v", err)}
	}
	initBody, _ := io.ReadAll(initResp.Body)
	initResp.Body.Close()

	loginHTML := string(initBody)
	currentURL := initResp.Request.URL.String()

	formAction, hiddenFields := extractLoginForm(loginHTML, currentURL)
	if formAction == "" {
		errText := extractKCError(loginHTML)
		return nil, &NstuAuthError{
			Msg: fmt.Sprintf("Не найдена форма входа (HTTP %d, %s): %s", initResp.StatusCode, safeURLSummary(currentURL), errText),
		}
	}

	formValues := url.Values{}
	for k, v := range hiddenFields {
		formValues.Set(k, v)
	}
	formValues.Set("username", username)
	formValues.Set("username-visible", username)
	formValues.Set("password", password)
	formValues.Set("credentialId", hiddenFields["credentialId"])

	postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, formAction, strings.NewReader(formValues.Encode()))
	if err != nil {
		return nil, err
	}

	postReq.Header.Set("User-Agent", UserAgent)
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.Header.Set("Origin", "https://login2.nstu.ru")
	postReq.Header.Set("Referer", currentURL)

	postResp, err := noRedirectClient.Do(postReq)
	if err != nil {
		return nil, &NstuAuthError{Msg: fmt.Sprintf("Ошибка отправки формы: %v", err)}
	}
	postBody, _ := io.ReadAll(postResp.Body)
	_ = postResp.Body.Close()

	firstLocation := postResp.Header.Get("Location")
	if firstLocation == "" {
		return nil, &NstuAuthError{Msg: extractKCError(string(postBody))}
	}

	nextURL := resolveURL(formAction, firstLocation)
	bearerToken := extractTokenFromURL(nextURL)
	hopsLog := []string{fmt.Sprintf("POST->%d %s", postResp.StatusCode, safeURLSummary(nextURL))}

	for i := 0; i < 8; i++ {
		hopReq, err := http.NewRequestWithContext(ctx, http.MethodGet, nextURL, nil)
		if err != nil {
			break
		}
		hopReq.Header.Set("User-Agent", UserAgent)
		hopReq.Header.Set("Accept", "application/json, text/html;q=0.9, */*;q=0.8")

		hopResp, err := noRedirectClient.Do(hopReq)
		if err != nil {
			hopsLog = append(hopsLog, fmt.Sprintf("error:%v", err))
			break
		}
		hopBody, _ := io.ReadAll(hopResp.Body)
		hopResp.Body.Close()

		if isRedirectStatus(hopResp.StatusCode) {
			loc := hopResp.Header.Get("Location")
			if loc == "" {
				hopsLog = append(hopsLog, fmt.Sprintf("HTTP %d без Location", hopResp.StatusCode))
				break
			}
			nextURL = resolveURL(nextURL, loc)
			hopsLog = append(hopsLog, fmt.Sprintf("%d->%s", hopResp.StatusCode, safeURLSummary(nextURL)))
			if found := extractTokenFromURL(nextURL); found != "" {
				bearerToken = found
			}
			if u, err := url.Parse(nextURL); err == nil && u.Hostname() == "e-service.ciu.nstu.ru" {
				break
			}
			continue
		}

		ct := strings.Split(hopResp.Header.Get("Content-Type"), ";")[0]
		bodyText := string(hopBody)
		hopsLog = append(hopsLog, fmt.Sprintf("HTTP %d (%s): %s", hopResp.StatusCode, ct, truncateRunes(bodyText, 200)))

		if strings.Contains(strings.ToLower(ct), "application/json") {
			var parsed any
			if err := json.Unmarshal(hopBody, &parsed); err == nil && bearerToken == "" {
				bearerToken = extractTokenFromJSON(parsed)
			}
		} else if bearerToken == "" {
			if jwt := jwtRe.FindString(bodyText); jwt != "" {
				bearerToken = jwt
			}
		}
		break
	}

	cookiesMap := jar.snapshot()
	if bearerToken == "" {
		for _, v := range cookiesMap {
			if jwtFullRe.MatchString(v) {
				bearerToken = v
				break
			}
		}
	}

	if bearerToken == "" {
		bearerToken = tryFetchTokenShow(ctx, followClient, DefaultAPIKey)
	}

	idCard, resolveNote := resolveIDCard(ctx, followClient, bearerToken, DefaultAPIKey)
	if idCard == "" {
		names := make([]string, 0, len(cookiesMap))
		for k := range cookiesMap {
			names = append(names, k)
		}

		sort.Strings(names)
		cookieNames := "нет"
		if len(names) > 0 {
			cookieNames = strings.Join(names, ",")
		}
		tokenState := "нет"
		if bearerToken != "" {
			tokenState = "есть"
		}
		return nil, &NstuAuthError{
			Msg: fmt.Sprintf("%s | токен=%s | cookies=[%s] | цепочка=%s",
				resolveNote, tokenState, cookieNames, strings.Join(hopsLog, "->")),
		}

	}

	return &AuthResult{
		BearerToken: bearerToken,
		APIKey:      DefaultAPIKey,
		Cookies:     cookiesMap,
		IDCard:      idCard,
	}, nil
}
