package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientSendMessageReturningID(t *testing.T) {
	var received sendMessageRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(apiResponse{
			OK:     true,
			Result: json.RawMessage(`{"message_id":777}`),
		})
	}))
	defer server.Close()

	client := &Client{token: "TEST", baseURL: server.URL, httpClient: &http.Client{}}
	messageID, err := client.SendMessageReturningID(context.Background(), 101, "panel", true)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if messageID != 777 {
		t.Fatalf("message_id = %d, want 777", messageID)
	}
	if !received.DisableNotification {
		t.Fatalf("disable_notification = false, want true")
	}
	if !received.DisableWebPagePreview {
		t.Fatalf("disable_web_page_preview = false, want true")
	}
	if received.ParseMode != "HTML" {
		t.Fatalf("parse_mode = %q, want HTML", received.ParseMode)
	}
}

func TestClientEditPinAndUnpin(t *testing.T) {
	var paths []string
	var edit editMessageTextRequest
	var pin pinChatMessageRequest
	var unpin unpinChatMessageRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch {
		case strings.HasSuffix(r.URL.Path, "/editMessageText"):
			if err := json.NewDecoder(r.Body).Decode(&edit); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
		case strings.HasSuffix(r.URL.Path, "/pinChatMessage"):
			if err := json.NewDecoder(r.Body).Decode(&pin); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
		case strings.HasSuffix(r.URL.Path, "/unpinChatMessage"):
			if err := json.NewDecoder(r.Body).Decode(&unpin); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(apiResponse{OK: true, Result: json.RawMessage(`true`)})
	}))
	defer server.Close()

	client := &Client{token: "TEST", baseURL: server.URL, httpClient: &http.Client{}}
	if err := client.EditMessageText(context.Background(), 101, 777, "updated"); err != nil {
		t.Fatalf("edit message: %v", err)
	}
	if err := client.PinChatMessage(context.Background(), 101, 777, true); err != nil {
		t.Fatalf("pin message: %v", err)
	}
	if err := client.UnpinChatMessage(context.Background(), 101, 777); err != nil {
		t.Fatalf("unpin message: %v", err)
	}

	if edit.ChatID != 101 || edit.MessageID != 777 || edit.Text != "updated" {
		t.Fatalf("unexpected edit request: %+v", edit)
	}
	if edit.ParseMode != "HTML" || !edit.DisableWebPagePreview {
		t.Fatalf("unexpected edit options: %+v", edit)
	}
	if pin.ChatID != 101 || pin.MessageID != 777 || !pin.DisableNotification {
		t.Fatalf("unexpected pin request: %+v", pin)
	}
	if unpin.ChatID != 101 || unpin.MessageID != 777 {
		t.Fatalf("unexpected unpin request: %+v", unpin)
	}
	if len(paths) != 3 {
		t.Fatalf("calls = %d, want 3", len(paths))
	}
}

func TestAPIErrorClassification(t *testing.T) {
	notModified := &APIError{Code: 400, Description: "Bad Request: message is not modified"}
	if !IsMessageNotModified(notModified) {
		t.Fatalf("message is not modified must be recognized")
	}
	if IsMessageGone(notModified) {
		t.Fatalf("message is not modified must not count as gone")
	}

	gone := &APIError{Code: 400, Description: "Bad Request: message to edit not found"}
	if !IsMessageGone(gone) {
		t.Fatalf("deleted message must be recognized")
	}

	blocked := &APIError{Code: 403, Description: "Forbidden: bot was blocked by the user"}
	if !IsChatUnavailable(blocked) {
		t.Fatalf("blocked bot must be recognized")
	}
	if IsMessageGone(blocked) || IsMessageNotModified(blocked) {
		t.Fatalf("403 must not be treated as a deleted message")
	}

	if !IsTemporary(&APIError{Code: 500, Description: "server error"}) {
		t.Fatalf("500 must be temporary")
	}
	if IsTemporary(gone) {
		t.Fatalf("400 must not be temporary")
	}
}

func TestBotStartHandlerCreatesPanelBeforeWelcome(t *testing.T) {
	fake, server := newFakeServer(t)
	bot := newBot(
		&Client{token: "TEST", baseURL: server.URL, httpClient: &http.Client{}},
		[]int64{101},
		log.New(io.Discard, "", 0),
	)

	var called []int64
	bot.SetStartHandler(func(ctx context.Context, userID int64) (bool, error) {
		called = append(called, userID)
		return true, nil
	})

	bot.handleUpdates(context.Background(), []telegramUpdate{
		{
			UpdateID: 1,
			Message: &telegramMessage{
				Text: "/start",
				From: &telegramUser{ID: 101},
				Chat: &telegramChat{ID: 101, Type: "private"},
			},
		},
		{
			UpdateID: 2,
			Message: &telegramMessage{
				Text: "/start",
				From: &telegramUser{ID: 999},
				Chat: &telegramChat{ID: 999, Type: "private"},
			},
		},
		{
			UpdateID: 3,
			Message: &telegramMessage{
				Text: "/start",
				From: &telegramUser{ID: 101},
				Chat: &telegramChat{ID: -100500, Type: "group"},
			},
		},
	})

	if len(called) != 1 || called[0] != 101 {
		t.Fatalf("start handler calls = %v, want [101]", called)
	}
	messages := fake.messagesFor(101)
	if len(messages) != 1 {
		t.Fatalf("allowed messages = %d, want 1", len(messages))
	}
	if !strings.Contains(messages[0].Text, "Панель мониторинга закреплена выше") {
		t.Fatalf("welcome does not mention the panel: %q", messages[0].Text)
	}
}

func TestBotStartHandlerErrorKeepsWelcome(t *testing.T) {
	fake, server := newFakeServer(t)
	bot := newBot(
		&Client{token: "TEST", baseURL: server.URL, httpClient: &http.Client{}},
		[]int64{101},
		log.New(io.Discard, "", 0),
	)
	bot.SetStartHandler(func(ctx context.Context, userID int64) (bool, error) {
		return false, errors.New("panel failed")
	})

	bot.handleUpdates(context.Background(), []telegramUpdate{{
		UpdateID: 1,
		Message: &telegramMessage{
			Text: "/start",
			From: &telegramUser{ID: 101},
			Chat: &telegramChat{ID: 101, Type: "private"},
		},
	}})

	messages := fake.messagesFor(101)
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(messages))
	}
	if strings.Contains(messages[0].Text, "закреплена") {
		t.Fatalf("welcome must not claim a panel after an error: %q", messages[0].Text)
	}
	if !strings.Contains(messages[0].Text, "подключены") {
		t.Fatalf("unexpected welcome: %q", messages[0].Text)
	}
}
