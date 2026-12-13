package services

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Without an AI provider a valuation cycle, scheduled or asked for, does
// nothing (it would only fail for every user), even with the check on.
func TestValuationScheduler_SkipsWithoutAI(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.AppSetting{}); err != nil {
		t.Fatal(err)
	}
	settings := NewSettingsService(repository.NewSettingsRepository(db))
	if err := settings.SetSetting(SettingValuationCheckEnabled, "true"); err != nil {
		t.Fatal(err)
	}
	logger := NewLogger(20)
	// No valuation service: a cycle that went on would panic.
	scheduler := NewValuationScheduler(nil, nil, nil, settings, logger)

	scheduler.runCycle()
	if err := scheduler.RunNow(); err != nil {
		t.Fatal(err)
	}
	skipped := 0
	for _, entry := range logger.GetLogs(20) {
		if entry.Message == "[valuation-scheduler] No AI provider is configured, skipping the scheduled valuation cycle" ||
			entry.Message == "[valuation-scheduler] No AI provider is configured, skipping the manual valuation cycle" {
			skipped++
		}
	}
	if skipped != 2 {
		t.Fatalf("expected both cycles skipped, logs = %v", logger.GetLogs(20))
	}

	// With an AI set up, the check is on.
	if scheduler.aiConfigured() {
		t.Fatal("no AI is configured yet")
	}
	if err := settings.SetSetting(SettingAIProvider, "ollama"); err != nil {
		t.Fatal(err)
	}
	if !scheduler.aiConfigured() {
		t.Fatal("Ollama is configured")
	}
}
