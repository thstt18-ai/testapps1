
package finops

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

type TelegramBot struct {
	token  string
	chatID string
	client *http.Client
}

type DailyReport struct {
	Day      int
	Calls    int64
	Earned   float64
	Remaining int64
}

func NewTelegramBot(token, chatID string) *TelegramBot {
	return &TelegramBot{
		token:  token,
		chatID: chatID,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (tb *TelegramBot) SendDailyReport(report DailyReport) error {
	message := fmt.Sprintf(
		"📊 *RapidGate Daily Report*\n\n"+
			"Day: %d\n"+
			"Calls: %d\n"+
			"Earned: $%.2f\n"+
			"Remaining to limit: %d\n\n"+
			"_Generated at %s_",
		report.Day,
		report.Calls,
		report.Earned,
		report.Remaining,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return tb.sendMessage(message)
}

func (tb *TelegramBot) SendAlert(message string) error {
	alertMsg := fmt.Sprintf("⚠️ *ALERT*\n\n%s", message)
	return tb.sendMessage(alertMsg)
}

func (tb *TelegramBot) sendMessage(text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", tb.token)

	payload := map[string]interface{}{
		"chat_id":    tb.chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := tb.client.Post(url, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API returned status %d", resp.StatusCode)
	}

	log.Info().Str("message", text).Msg("Telegram notification sent")
	return nil
}
