package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed frontend/index.html
var indexHTML []byte

var (
	botToken      = os.Getenv("BOT_TOKEN")
	webappURL     = os.Getenv("WEBAPP_URL")
	webhookSecret = os.Getenv("WEBHOOK_SECRET")

	sharedDialer = &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	sharedTransport = &http.Transport{
		Proxy: http.ProxyFromEnvironment, DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return sharedDialer.DialContext(ctx, "tcp4", addr)
		},
		MaxIdleConns: 100, MaxIdleConnsPerHost: 50, IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 10 * time.Second, ExpectContinueTimeout: 1 * time.Second,
	}

	sharedHTTPClient = &http.Client{
		Transport: sharedTransport, Timeout: 20 * time.Second,
	}
)

type SessionPayload struct {
	IDCard      string            `json:"id_card"`
	Bearertoken string            `json:"bearer_token"`
	APIKey      string            `json:"api_key"`
	Cookies     map[string]string `json:"cookies"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type BookRequest struct {
	Session    SessionPayload `json:"session"`
	DayNumber  int            `json:"day_number"`
	TeacherID  int            `json:"teacher_id"`
	PairNumber int            `json:"pair_number"`
	SectionID  int            `json:"section_id"`
}

type CancelRequest struct {
	Session        SessionPayload `json:"session"`
	RegistrationID int            `json:"registration_id"`
}

type telegramUpdate struct {
	Message *struct {
		Text string `json:"text"`
		Chat *struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleWebApp)
	mux.HandleFunc("POST /webhook", handleWebhook)
	mux.HandleFunc("POST /api/login", handleLogin)
	mux.HandleFunc("POST /api/sections", handleSections)
	mux.HandleFunc("POST /api/book", handleBook)
	mux.HandleFunc("POST /api/cancel", handleCancel)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           corsMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Starting server on port " + port)
	log.Fatal(srv.ListenAndServe())

}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Telegram-Bot-Api-Secret-Token")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSONBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return decoder.Decode(dst)
}

func applyNSTUHeaders(req *http.Request, s SessionPayload, isJSON bool) {
	apiKey := s.APIKey
	if apiKey == "" {
		apiKey = DefaultAPIKey
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header["ApiKey"] = []string{apiKey}
	req.Header["X-Apikey"] = []string{apiKey}

	if isJSON {
		req.Header.Set("Content-Type", "application/json")
	}

	if s.Bearertoken != "" {
		req.Header.Set("Authorization", "Bearer "+s.Bearertoken)
	}

	for k, v := range s.Cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
}

func tgSendMessage(ctx context.Context, chatID int64, text string, replyMarkup any) {
	if botToken == "" {
		log.Println("Error - BOT_TOKEN is empty")
		return
	}

	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}

	if replyMarkup != nil {
		payload["reply_markup"] = replyMarkup
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken), bytes.NewReader(bodyBytes))

	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		log.Printf("Error - sendMessage request failed: %v", err)
		return
	}

	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error - sendMessage [%d]: %s", resp.StatusCode, string(respBody))
	}
}

func handleWebApp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(indexHTML)
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if webhookSecret != "" && r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != webhookSecret {
		writeJSON(w, http.StatusForbidden, map[string]string{"detail": "Invalid secret token"})
		return
	}

	var update telegramUpdate
	if err := decodeJSONBody(r, &update); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		return
	}

	if update.Message != nil && update.Message.Chat != nil {
		text := strings.TrimSpace(update.Message.Text)
		chatID := update.Message.Chat.ID

		if chatID != 0 && (strings.HasPrefix(text, "/start") || strings.HasPrefix(text, "/login")) {
			targetURL := webappURL
			if targetURL == "" {
				scheme := r.Header.Get("X-Forwarded-Proto")
				if scheme == "" {
					scheme = "https"
				}
				targetURL = fmt.Sprintf("%s://%s/", scheme, r.Host)
			}

			kb := map[string]any{
				"inline_keyboard": [][]map[string]any{
					{
						{
							"text":    "Открыть запись ФЗК",
							"web_app": map[string]string{"url": targetURL},
						},
					},
				},
			}
			tgSendMessage(r.Context(), chatID, "Нажмите кнопку ниже, чтобы войти через ЛК НГТУ и записаться на физкультуру", kb)
		}
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Некорректный формат запроса"})
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неправильное имя пользователя или пароль"})
		return
	}

	authData, err := GetNSTUTokensHTTP(r.Context(), username, req.Password)
	if err != nil {
		var authErr *NstuAuthError
		if errors.As(err, &authErr) {
			log.Printf("Auth Error %s", authErr.Error())
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": authErr.Error()})
			return
		}
		log.Printf("Auth unexpected %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка авторизации"})
		return
	}

	writeJSON(w, http.StatusOK, authData)
}

func fetchNSTUJSON(ctx context.Context, targetURL string, s SessionPayload) (int, any) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, nil
	}

	applyNSTUHeaders(req, s, false)

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return 0, nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return http.StatusUnauthorized, nil
	}

	if resp.StatusCode == http.StatusOK {
		var parsed any
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.UseNumber()
		if err := dec.Decode(&parsed); err == nil {
			return http.StatusOK, parsed
		}
	}

	return resp.StatusCode, nil
}

func handleSections(w http.ResponseWriter, r *http.Request) {
	var req SessionPayload
	if err := decodeJSONBody(r, &req); err != nil || strings.TrimSpace(req.IDCard) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Отсутствуют данные сессии"})
		return
	}

	idCard := url.QueryEscape(strings.TrimSpace(req.IDCard))

	var (
		uStatus, sStatus int
		userInfo, secRaw any
		choiceRaw        any
		wg               sync.WaitGroup
	)

	wg.Add(3)
	go func() {
		defer wg.Done()
		uStatus, userInfo = fetchNSTUJSON(r.Context(), "https://api.ciu.nstu.ru/v2.0/student/get_data/app/get_user_info?disableNotification=true", req)
	}()

	go func() {
		defer wg.Done()
		sStatus, secRaw = fetchNSTUJSON(r.Context(), fmt.Sprintf("https://api.ciu.nstu.ru/v2.0/physcult/get_sections?id_card=%s&disableNotification=true", idCard), req)
	}()

	go func() {
		defer wg.Done()
		_, choiceRaw = fetchNSTUJSON(r.Context(), fmt.Sprintf("https://api.ciu.nstu.ru/v2.0/physcult/get_student_choice?id_card=%s&disableNotification=true", idCard), req)
	}()
	wg.Wait()

	if uStatus == http.StatusUnauthorized || sStatus == http.StatusUnauthorized {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Сессия истекла. Войдите снова."})
		return
	}

	sectionsData := map[string]any{
		"USER_INFO": userInfo,
	}

	switch v := secRaw.(type) {
	case map[string]any:
		for k, val := range v {
			sectionsData[k] = val
		}
	case []any:
		sectionsData["sections"] = v
	}

	var extractedReg any
	switch c := choiceRaw.(type) {
	case map[string]any:
		if list, ok := c["CHOICE"].([]any); ok && len(list) > 0 {
			extractedReg = list[0]
		} else if list, ok := c["data"].([]any); ok && len(list) > 0 {
			extractedReg = list[0]
		}
	case []any:
		if len(c) > 0 {
			extractedReg = c[0]
		}
	}

	sectionsData["MY_REGISTRATION"] = extractedReg
	writeJSON(w, http.StatusOK, sectionsData)
}

func handleBook(w http.ResponseWriter, r *http.Request) {
	var req BookRequest
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Некорректный формат запроса"})
		return
	}

	if req.DayNumber == 0 || req.TeacherID == 0 || req.PairNumber == 0 || req.SectionID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Не все параметры выбраны (секция, день, преподаватель, пара).",
		})
		return
	}

	idCardInt, err := strconv.Atoi(strings.TrimSpace(req.Session.IDCard))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Некорректный id_card"})
		return
	}

	payload := map[string]any{
		"CHOICE": []map[string]int{
			{
				"DAY_NUMBER":      req.DayNumber,
				"LESSON_NUMBER":   req.PairNumber,
				"SECTION_ID":      req.SectionID,
				"TEACHER_ID_CARD": req.TeacherID,
			},
		},
		"ID_CARD": idCardInt,
	}

	bodyBytes, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(
		r.Context(),
		http.MethodPost,
		"https://api.ciu.nstu.ru/v2.0/physcult/register_for_section?disableNotification=true",
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка формирования запроса"})
		return
	}

	applyNSTUHeaders(httpReq, req.Session, true)

	resp, err := sharedHTTPClient.Do(httpReq)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка соединения с API НГТУ"})
		return
	}

	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if json.Valid(respBody) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(respBody)
		return
	}

	writeJSON(w, resp.StatusCode, map[string]any{
		"status_code": resp.StatusCode,
		"text":        string(respBody),
	})
}

func handleCancel(w http.ResponseWriter, r *http.Request) {
	var req CancelRequest
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Некорректный формат запроса"})
		return
	}

	if req.RegistrationID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан ID записи для отмены"})
		return
	}

	payload := map[string]any{
		"registrationIds": []int{req.RegistrationID},
	}

	bodyBytes, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(
		r.Context(), http.MethodPost, "https://api.ciu.nstu.ru/v2.0/physcult/cancel_registration?disableNotification=true", bytes.NewReader(bodyBytes),
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка формирования запроса"})
		return
	}

	applyNSTUHeaders(httpReq, req.Session, true)

	resp, err := sharedHTTPClient.Do(httpReq)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Ошибка соединения с API НГТУ"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		writeJSON(w, resp.StatusCode, map[string]string{"error": fmt.Sprintf("API НГТУ вернул статус %d: %s", resp.StatusCode, string(respBody))})
		return
	}

	if json.Valid(respBody) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(respBody)
		return
	}

	writeJSON(w, resp.StatusCode, map[string]any{
		"status": "ok",
		"raw":    string(respBody),
	})
}
