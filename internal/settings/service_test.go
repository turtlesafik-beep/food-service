package settings

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"food-service/internal/database"
)

func newTestService(t *testing.T) *Service {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		"file:"+filepath.Join(t.TempDir(), "test.db")+"?_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init test schema: %v", err)
	}

	return &Service{DB: db}
}

func TestNewInstallationGetsSafeDefaults(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}

	if !value.ShowPrices {
		t.Errorf("default show_prices = false, want true")
	}
	if value.Currency != CurrencyRUB {
		t.Errorf("default currency = %q, want %q", value.Currency, CurrencyRUB)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("default brand name = %q, want %q", value.BrandName, DefaultBrandName)
	}
}

func TestUpdatePersistsAndKeepsOmittedFields(t *testing.T) {
	service := newTestService(t)

	showPrices := false
	currency := "usd"
	brandName := "  Tatiana al sabor  "

	value, err := service.Update(UpdateInput{
		ShowPrices: &showPrices,
		Currency:   &currency,
		BrandName:  &brandName,
	})
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}

	if value.ShowPrices {
		t.Errorf("show_prices = true after disabling")
	}
	if value.Currency != CurrencyUSD {
		t.Errorf("currency = %q, want %q", value.Currency, CurrencyUSD)
	}
	if value.BrandName != "Tatiana al sabor" {
		t.Errorf("brand name = %q, want trimmed value", value.BrandName)
	}

	// A fresh service instance reads the value from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.ShowPrices || reloaded.Currency != CurrencyUSD || reloaded.BrandName != "Tatiana al sabor" {
		t.Errorf("reloaded settings = %+v, want saved values", reloaded)
	}

	ars := CurrencyARS
	value, err = service.Update(UpdateInput{Currency: &ars})
	if err != nil {
		t.Fatalf("update currency only: %v", err)
	}
	if value.ShowPrices {
		t.Errorf("show_prices changed while updating only currency")
	}
	if value.Currency != CurrencyARS {
		t.Errorf("currency = %q, want %q", value.Currency, CurrencyARS)
	}
	if value.BrandName != "Tatiana al sabor" {
		t.Errorf("brand name changed while updating only currency: %q", value.BrandName)
	}

	renamed := "Trattoria della Nonna"
	value, err = service.Update(UpdateInput{BrandName: &renamed})
	if err != nil {
		t.Fatalf("update brand name only: %v", err)
	}
	if value.BrandName != renamed {
		t.Errorf("brand name = %q, want %q", value.BrandName, renamed)
	}
	if value.ShowPrices || value.Currency != CurrencyARS {
		t.Errorf("other settings changed while updating brand name: %+v", value)
	}

	blank := "   "
	value, err = service.Update(UpdateInput{BrandName: &blank})
	if err != nil {
		t.Fatalf("update blank brand name: %v", err)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("blank brand name = %q, want default %q", value.BrandName, DefaultBrandName)
	}

	enabled := true
	value, err = service.Update(UpdateInput{ShowPrices: &enabled})
	if err != nil {
		t.Fatalf("enable prices: %v", err)
	}
	if !value.ShowPrices {
		t.Errorf("show_prices = false after enabling")
	}
	if value.Currency != CurrencyARS {
		t.Errorf("currency changed while updating only show_prices: %q", value.Currency)
	}

	legacy := "MXN"
	if _, err := service.Update(UpdateInput{Currency: &legacy}); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("legacy MXN error = %v, want ErrInvalidCurrency", err)
	}

	invalid := "EUR"
	if _, err := service.Update(UpdateInput{Currency: &invalid}); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("invalid currency error = %v, want ErrInvalidCurrency", err)
	}

	unchanged, err := service.Get()
	if err != nil {
		t.Fatalf("get settings after invalid update: %v", err)
	}
	if unchanged.Currency != CurrencyARS {
		t.Errorf("invalid update changed currency to %q", unchanged.Currency)
	}
}

func TestLogoCanOnlyBeShownAfterUploadAndIsCleared(t *testing.T) {
	service := newTestService(t)

	show := true
	if _, err := service.Update(UpdateInput{ShowLogo: &show}); !errors.Is(err, ErrLogoNotUploaded) {
		t.Fatalf("enable without logo error = %v, want ErrLogoNotUploaded", err)
	}

	logoURL := LogoURLPrefix + "logo.png"
	previous, err := service.SetLogo(logoURL)
	if err != nil {
		t.Fatalf("set logo: %v", err)
	}
	if previous != "" {
		t.Errorf("previous logo = %q, want empty", previous)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get after upload: %v", err)
	}
	if value.LogoURL != logoURL || value.ShowLogo {
		t.Errorf("settings after upload = %+v, want stored logo disabled", value)
	}

	value, err = service.Update(UpdateInput{ShowLogo: &show})
	if err != nil {
		t.Fatalf("enable uploaded logo: %v", err)
	}
	if !value.ShowLogo || value.LogoURL != logoURL {
		t.Errorf("settings after enabling = %+v", value)
	}

	// A fresh service instance reads the persisted values from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if !reloaded.ShowLogo || reloaded.LogoURL != logoURL {
		t.Errorf("reloaded settings = %+v", reloaded)
	}

	previous, err = service.ClearLogo()
	if err != nil {
		t.Fatalf("clear logo: %v", err)
	}
	if previous != logoURL {
		t.Errorf("removed logo = %q, want %q", previous, logoURL)
	}

	value, err = service.Get()
	if err != nil {
		t.Fatalf("get after removal: %v", err)
	}
	if value.LogoURL != "" || value.ShowLogo {
		t.Errorf("settings after removal = %+v, want no logo", value)
	}
}

func TestHeroPhotoCanBeReplacedAndCleared(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if value.HeroPhotoURL != "" {
		t.Fatalf("default hero photo = %q, want empty", value.HeroPhotoURL)
	}

	firstURL := LogoURLPrefix + "hero-first.jpg"
	previous, err := service.SetHeroPhoto(firstURL)
	if err != nil {
		t.Fatalf("set hero photo: %v", err)
	}
	if previous != "" {
		t.Errorf("previous hero photo = %q, want empty", previous)
	}

	// A fresh service instance reads the value from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.HeroPhotoURL != firstURL {
		t.Errorf("reloaded hero photo = %q, want %q", reloaded.HeroPhotoURL, firstURL)
	}

	secondURL := LogoURLPrefix + "hero-second.jpg"
	previous, err = service.SetHeroPhoto(secondURL)
	if err != nil {
		t.Fatalf("replace hero photo: %v", err)
	}
	if previous != firstURL {
		t.Errorf("replaced hero photo = %q, want %q", previous, firstURL)
	}

	previous, err = service.ClearHeroPhoto()
	if err != nil {
		t.Fatalf("clear hero photo: %v", err)
	}
	if previous != secondURL {
		t.Errorf("removed hero photo = %q, want %q", previous, secondURL)
	}

	value, err = service.Get()
	if err != nil {
		t.Fatalf("get after removal: %v", err)
	}
	if value.HeroPhotoURL != "" {
		t.Errorf("settings after removal = %+v, want empty hero photo", value)
	}
}

func TestInitSchemaAddsBrandNameToExistingSettings(t *testing.T) {
	service := newTestService(t)

	// Recreate a site_settings table from before the brand name existed, with
	// the current currency constraint and already saved values.
	if _, err := service.DB.Exec(`DROP TABLE site_settings`); err != nil {
		t.Fatalf("drop current site settings: %v", err)
	}
	if _, err := service.DB.Exec(`
		CREATE TABLE site_settings (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
			currency TEXT NOT NULL DEFAULT 'RUB'
				CHECK (currency IN ('RUB', 'USD', 'ARS')),
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO site_settings (id, show_prices, currency) VALUES (1, 0, 'USD');
	`); err != nil {
		t.Fatalf("create previous site settings: %v", err)
	}

	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("upgrade schema: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get upgraded settings: %v", err)
	}
	if value.ShowPrices || value.Currency != CurrencyUSD {
		t.Errorf("upgraded settings changed saved values: %+v", value)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("upgraded brand name = %q, want default %q", value.BrandName, DefaultBrandName)
	}
	if value.LogoURL != "" || value.ShowLogo {
		t.Errorf("upgraded logo settings = %+v, want no logo", value)
	}
	if value.HeroPhotoURL != "" {
		t.Errorf("upgraded hero photo = %q, want empty", value.HeroPhotoURL)
	}
}

func TestSettingsUpdateDoesNotTouchDishPrices(t *testing.T) {
	service := newTestService(t)

	if _, err := service.DB.Exec(
		`INSERT INTO dishes (name, description, price) VALUES ('Борщ', 'Тестовый борщ', 450)`,
	); err != nil {
		t.Fatalf("insert dish: %v", err)
	}

	showPrices := false
	usd := CurrencyUSD
	if _, err := service.Update(UpdateInput{ShowPrices: &showPrices, Currency: &usd}); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	var price int64
	if err := service.DB.QueryRow(`SELECT price FROM dishes WHERE name = 'Борщ'`).Scan(&price); err != nil {
		t.Fatalf("read dish price: %v", err)
	}
	if price != 450 {
		t.Errorf("dish price = %d, want 450", price)
	}
}

func TestLegacyMXNMigratesToARSOnStartup(t *testing.T) {
	service := newTestService(t)

	// Recreate the previous schema variant with its MXN check constraint and
	// an already saved legacy value.
	if _, err := service.DB.Exec(`DROP TABLE site_settings`); err != nil {
		t.Fatalf("drop current site settings: %v", err)
	}
	if _, err := service.DB.Exec(`
		CREATE TABLE site_settings (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
			currency TEXT NOT NULL DEFAULT 'RUB'
				CHECK (currency IN ('RUB', 'USD', 'MXN')),
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		t.Fatalf("create legacy site settings: %v", err)
	}
	if _, err := service.DB.Exec(
		`INSERT INTO site_settings (id, show_prices, currency) VALUES (1, 0, 'MXN')`,
	); err != nil {
		t.Fatalf("insert legacy MXN: %v", err)
	}

	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("migrate schema: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get migrated settings: %v", err)
	}
	if value.ShowPrices {
		t.Errorf("show_prices = true after migration, want false")
	}
	if value.Currency != CurrencyARS {
		t.Errorf("currency = %q, want %q", value.Currency, CurrencyARS)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("brand name = %q, want default %q", value.BrandName, DefaultBrandName)
	}

	var stored string
	if err := service.DB.QueryRow(`SELECT currency FROM site_settings WHERE id = 1`).Scan(&stored); err != nil {
		t.Fatalf("read stored currency: %v", err)
	}
	if stored != CurrencyARS {
		t.Errorf("stored currency = %q, want %q", stored, CurrencyARS)
	}

	// Running startup migration again must be harmless.
	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
	value, err = service.Get()
	if err != nil {
		t.Fatalf("get settings after repeat migration: %v", err)
	}
	if value.Currency != CurrencyARS || value.ShowPrices {
		t.Errorf("settings after repeat migration = %+v", value)
	}
}

func TestInitSchemaUpgradesOlderDatabaseWithoutLosingData(t *testing.T) {
	service := newTestService(t)

	if _, err := service.DB.Exec(
		`INSERT INTO dishes (name, description, price) VALUES ('Суп', 'Домашний суп', 300)`,
	); err != nil {
		t.Fatalf("insert dish: %v", err)
	}

	// Simulate a database created before site settings existed.
	if _, err := service.DB.Exec(`DROP TABLE site_settings`); err != nil {
		t.Fatalf("drop site settings: %v", err)
	}

	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("re-init schema: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings after upgrade: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB {
		t.Errorf("upgraded defaults = %+v, want show_prices=true currency=RUB", value)
	}
	if value.BrandName != DefaultBrandName {
		t.Errorf("upgraded brand name = %q, want default %q", value.BrandName, DefaultBrandName)
	}

	var name string
	if err := service.DB.QueryRow(`SELECT name FROM dishes LIMIT 1`).Scan(&name); err != nil {
		t.Fatalf("read dish after upgrade: %v", err)
	}
	if name != "Суп" {
		t.Errorf("dish name = %q, want %q", name, "Суп")
	}

	// Re-running the schema initialization must not reset saved settings.
	showPrices := false
	usd := CurrencyUSD
	brandName := "Tatiana al sabor"
	if _, err := service.Update(UpdateInput{ShowPrices: &showPrices, Currency: &usd, BrandName: &brandName}); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("re-init schema second time: %v", err)
	}

	value, err = service.Get()
	if err != nil {
		t.Fatalf("get settings after second init: %v", err)
	}
	if value.ShowPrices || value.Currency != CurrencyUSD || value.BrandName != brandName {
		t.Errorf("settings after restart = %+v, want show_prices=false currency=USD brand_name=%q", value, brandName)
	}
}

func TestContactsAreStoredInOrderAndSurviveOtherUpdates(t *testing.T) {
	service := newTestService(t)

	contacts := []Contact{
		{Name: "  Instagram  ", Value: "  https://instagram.com/example  "},
		{Name: "WhatsApp", Value: "+5491112345678"},
		{Name: "Email", Value: "example@mail.com"},
	}
	value, err := service.Update(UpdateInput{Contacts: &contacts})
	if err != nil {
		t.Fatalf("save contacts: %v", err)
	}

	if len(value.Contacts) != 3 {
		t.Fatalf("saved contacts = %#v, want three entries", value.Contacts)
	}
	if value.Contacts[0].Name != "Instagram" ||
		value.Contacts[0].Value != "https://instagram.com/example" {
		t.Errorf("first contact = %#v, want trimmed values", value.Contacts[0])
	}

	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if len(reloaded.Contacts) != 3 ||
		reloaded.Contacts[1].Value != "+5491112345678" ||
		reloaded.Contacts[2].Name != "Email" {
		t.Fatalf("reloaded contacts = %#v, want saved order", reloaded.Contacts)
	}

	// Updating an unrelated setting must not lose the contact list.
	brandName := "Casa Tatiana"
	value, err = service.Update(UpdateInput{BrandName: &brandName})
	if err != nil {
		t.Fatalf("update brand name: %v", err)
	}
	if value.BrandName != brandName || len(value.Contacts) != 3 {
		t.Errorf("settings after unrelated update = %#v", value)
	}

	// Reordering is expressed by the array order and is persisted as is.
	reordered := []Contact{value.Contacts[2], value.Contacts[0], value.Contacts[1]}
	value, err = service.Update(UpdateInput{Contacts: &reordered})
	if err != nil {
		t.Fatalf("save reordered contacts: %v", err)
	}
	if value.Contacts[0].Name != "Email" || value.Contacts[2].Name != "WhatsApp" {
		t.Errorf("reordered contacts = %#v", value.Contacts)
	}

	// An explicitly empty list clears the contacts.
	empty := []Contact{}
	value, err = service.Update(UpdateInput{Contacts: &empty})
	if err != nil {
		t.Fatalf("clear contacts: %v", err)
	}
	if len(value.Contacts) != 0 {
		t.Errorf("contacts after clearing = %#v, want empty", value.Contacts)
	}
}

func TestContactsValidation(t *testing.T) {
	service := newTestService(t)

	incomplete := []Contact{{Name: "Instagram", Value: "   "}}
	if _, err := service.Update(UpdateInput{Contacts: &incomplete}); !errors.Is(err, ErrInvalidContact) {
		t.Fatalf("incomplete contact error = %v, want ErrInvalidContact", err)
	}

	tooLong := []Contact{{Name: "Телефон", Value: string(make([]byte, MaxContactValueLength+1))}}
	if _, err := service.Update(UpdateInput{Contacts: &tooLong}); !errors.Is(err, ErrContactTooLong) {
		t.Fatalf("too long contact error = %v, want ErrContactTooLong", err)
	}

	tooMany := make([]Contact, MaxContacts+1)
	for i := range tooMany {
		tooMany[i] = Contact{Name: "Контакт", Value: "значение"}
	}
	if _, err := service.Update(UpdateInput{Contacts: &tooMany}); !errors.Is(err, ErrTooManyContacts) {
		t.Fatalf("too many contacts error = %v, want ErrTooManyContacts", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings after invalid updates: %v", err)
	}
	if len(value.Contacts) != 0 {
		t.Errorf("invalid updates stored contacts: %#v", value.Contacts)
	}

	// A fully blank editor row is harmless and is dropped, not rejected.
	blank := []Contact{{Name: "  ", Value: "  "}, {Name: "Телефон", Value: "+1 555"}}
	value, err = service.Update(UpdateInput{Contacts: &blank})
	if err != nil {
		t.Fatalf("save contacts with blank row: %v", err)
	}
	if len(value.Contacts) != 1 || value.Contacts[0].Name != "Телефон" {
		t.Errorf("contacts = %#v, want blank row dropped", value.Contacts)
	}
}

func TestContactsSurviveSchemaReinitialization(t *testing.T) {
	service := newTestService(t)

	contacts := []Contact{{Name: "Телефон", Value: "+5491112345678"}}
	if _, err := service.Update(UpdateInput{Contacts: &contacts}); err != nil {
		t.Fatalf("save contacts: %v", err)
	}

	if err := database.InitSchema(service.DB); err != nil {
		t.Fatalf("re-init schema: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if len(value.Contacts) != 1 || value.Contacts[0].Value != "+5491112345678" {
		t.Errorf("contacts after schema re-init = %#v", value.Contacts)
	}
}

func TestContactShowQRDefaultsToFalseAndPersists(t *testing.T) {
	service := newTestService(t)

	// Existing editor rows without the field must save as hidden.
	legacy := []Contact{
		{Name: "Instagram", Value: "https://instagram.com/example"},
		{Name: "Телефон", Value: "+5491112345678"},
	}
	value, err := service.Update(UpdateInput{Contacts: &legacy})
	if err != nil {
		t.Fatalf("save contacts without show_qr: %v", err)
	}
	for index, contact := range value.Contacts {
		if contact.ShowQR {
			t.Errorf("contact %d show_qr = true, want default false", index)
		}
	}

	withQR := []Contact{
		{Name: "Instagram", Value: "https://instagram.com/example", ShowQR: true},
		{Name: "Телефон", Value: "+5491112345678"},
	}
	value, err = service.Update(UpdateInput{Contacts: &withQR})
	if err != nil {
		t.Fatalf("save contacts with show_qr: %v", err)
	}
	if !value.Contacts[0].ShowQR {
		t.Fatalf("Instagram show_qr = false, want true")
	}
	if value.Contacts[1].ShowQR {
		t.Fatalf("Телефон show_qr = true, want false")
	}

	// A fresh service instance reads the switch back from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload contacts: %v", err)
	}
	if len(reloaded.Contacts) != 2 || !reloaded.Contacts[0].ShowQR || reloaded.Contacts[1].ShowQR {
		t.Fatalf("reloaded contacts = %#v, want per-contact QR switches", reloaded.Contacts)
	}

	var encoded string
	if err := service.DB.QueryRow(`SELECT contacts_json FROM site_settings WHERE id = 1`).Scan(&encoded); err != nil {
		t.Fatalf("read stored contacts: %v", err)
	}
	if !strings.Contains(encoded, `"show_qr":true`) || !strings.Contains(encoded, `"show_qr":false`) {
		t.Errorf("stored contacts_json = %s, want show_qr for every entry", encoded)
	}

	// An unrelated settings update must not lose the QR switch.
	brandName := "Casa Tatiana"
	value, err = service.Update(UpdateInput{BrandName: &brandName})
	if err != nil {
		t.Fatalf("update brand name: %v", err)
	}
	if !value.Contacts[0].ShowQR || value.Contacts[1].ShowQR {
		t.Errorf("contacts after unrelated update = %#v", value.Contacts)
	}

	// Turning the switch off is persisted as well.
	disabled := []Contact{
		{Name: "Instagram", Value: "https://instagram.com/example"},
		{Name: "Телефон", Value: "+5491112345678", ShowQR: true},
	}
	value, err = service.Update(UpdateInput{Contacts: &disabled})
	if err != nil {
		t.Fatalf("disable show_qr: %v", err)
	}
	if value.Contacts[0].ShowQR || !value.Contacts[1].ShowQR {
		t.Errorf("updated contacts = %#v, want switched QR flags", value.Contacts)
	}
}

func TestOrderNoticeIsKeptOnTwoContactsAndPersists(t *testing.T) {
	service := newTestService(t)

	contacts := []Contact{
		{Name: "Instagram", Value: "https://instagram.com/example"},
		{Name: "Телефон", Value: "+5491112345678", OrderNotice: true},
		{Name: "Email", Value: "example@mail.com", OrderNotice: true},
		{Name: "WhatsApp", Value: "https://wa.me/5491112345678", OrderNotice: true},
	}
	value, err := service.Update(UpdateInput{Contacts: &contacts})
	if err != nil {
		t.Fatalf("save contacts with order notice: %v", err)
	}

	if len(value.Contacts) != 4 {
		t.Fatalf("saved contacts = %#v, want four entries", value.Contacts)
	}
	if value.Contacts[0].OrderNotice || !value.Contacts[1].OrderNotice ||
		!value.Contacts[2].OrderNotice || value.Contacts[3].OrderNotice {
		t.Errorf("order notice flags = %#v, want the first two marked contacts", value.Contacts)
	}

	// A fresh service instance reads the selection back from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload contacts: %v", err)
	}
	if len(reloaded.Contacts) != 4 ||
		reloaded.Contacts[0].OrderNotice || !reloaded.Contacts[1].OrderNotice ||
		!reloaded.Contacts[2].OrderNotice || reloaded.Contacts[3].OrderNotice {
		t.Fatalf("reloaded contacts = %#v, want order notices on Телефон and Email", reloaded.Contacts)
	}

	// Moving the selected rows keeps the marks attached to the contacts.
	reordered := []Contact{
		reloaded.Contacts[1], reloaded.Contacts[0],
		reloaded.Contacts[2], reloaded.Contacts[3],
	}
	value, err = service.Update(UpdateInput{Contacts: &reordered})
	if err != nil {
		t.Fatalf("reorder contacts: %v", err)
	}
	if !value.Contacts[0].OrderNotice || value.Contacts[0].Name != "Телефон" ||
		value.Contacts[1].OrderNotice || !value.Contacts[2].OrderNotice ||
		value.Contacts[3].OrderNotice {
		t.Errorf("reordered contacts = %#v, want the marks to follow their contacts", value.Contacts)
	}

	// An unrelated settings update must not lose the selection.
	brandName := "Casa Tatiana"
	value, err = service.Update(UpdateInput{BrandName: &brandName})
	if err != nil {
		t.Fatalf("update brand name: %v", err)
	}
	if len(value.Contacts) != 4 || !value.Contacts[0].OrderNotice ||
		!value.Contacts[2].OrderNotice {
		t.Errorf("contacts after unrelated update = %#v", value.Contacts)
	}

	var encoded string
	if err := service.DB.QueryRow(`SELECT contacts_json FROM site_settings WHERE id = 1`).Scan(&encoded); err != nil {
		t.Fatalf("read stored contacts: %v", err)
	}
	if !strings.Contains(encoded, `"order_notice":true`) ||
		!strings.Contains(encoded, `"order_notice":false`) {
		t.Errorf("stored contacts_json = %s, want order_notice for every entry", encoded)
	}

	// Clearing the selection hides the notification again.
	cleared := value.Contacts
	for index := range cleared {
		cleared[index].OrderNotice = false
	}
	value, err = service.Update(UpdateInput{Contacts: &cleared})
	if err != nil {
		t.Fatalf("clear order notice: %v", err)
	}
	for index, contact := range value.Contacts {
		if contact.OrderNotice {
			t.Errorf("contact %d order_notice = true after clearing", index)
		}
	}
}

func TestLegacyContactsJSONWithoutShowQRLoadsAsHidden(t *testing.T) {
	service := newTestService(t)

	const legacyJSON = `[{"name":"Instagram","value":"https://instagram.com/example"},` +
		`{"name":"Телефон","value":"+5491112345678"}]`
	if _, err := service.DB.Exec(
		`UPDATE site_settings SET contacts_json = ? WHERE id = 1`,
		legacyJSON,
	); err != nil {
		t.Fatalf("store legacy contacts: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get legacy contacts: %v", err)
	}
	if len(value.Contacts) != 2 {
		t.Fatalf("legacy contacts = %#v, want two entries", value.Contacts)
	}
	for index, contact := range value.Contacts {
		if contact.ShowQR {
			t.Errorf("legacy contact %d show_qr = true, want false", index)
		}
	}

	// Re-saving keeps the contacts and writes an explicit false value.
	contacts := value.Contacts
	value, err = service.Update(UpdateInput{Contacts: &contacts})
	if err != nil {
		t.Fatalf("resave legacy contacts: %v", err)
	}
	if len(value.Contacts) != 2 || value.Contacts[0].ShowQR || value.Contacts[1].ShowQR {
		t.Fatalf("resaved legacy contacts = %#v, want unchanged hidden QR", value.Contacts)
	}
}

func TestCoverageZonesDefaultToUnsetAndPersistExplicitSelection(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if value.CoverageZones != nil {
		t.Fatalf("default coverage zones = %#v, want nil (all zones)", value.CoverageZones)
	}

	zones := []string{" Palermo ", "RECOLETA", "palermo"}
	value, err = service.Update(UpdateInput{CoverageZones: &zones})
	if err != nil {
		t.Fatalf("update coverage zones: %v", err)
	}
	if len(value.CoverageZones) != 2 ||
		value.CoverageZones[0] != "palermo" ||
		value.CoverageZones[1] != "recoleta" {
		t.Fatalf("coverage zones = %#v, want normalized palermo and recoleta", value.CoverageZones)
	}

	// An unrelated update must keep the saved selection.
	brandName := "Casa Tatiana"
	value, err = service.Update(UpdateInput{BrandName: &brandName})
	if err != nil {
		t.Fatalf("update brand name: %v", err)
	}
	if len(value.CoverageZones) != 2 {
		t.Fatalf("coverage zones after unrelated update = %#v", value.CoverageZones)
	}

	// Explicitly removing every zone is persisted as an empty list, distinct
	// from the unset nil state.
	empty := []string{}
	value, err = service.Update(UpdateInput{CoverageZones: &empty})
	if err != nil {
		t.Fatalf("clear coverage zones: %v", err)
	}
	if value.CoverageZones == nil || len(value.CoverageZones) != 0 {
		t.Fatalf("cleared coverage zones = %#v, want explicit empty list", value.CoverageZones)
	}

	invalid := []string{"Palermo Norte"}
	if _, err := service.Update(UpdateInput{CoverageZones: &invalid}); !errors.Is(err, ErrInvalidCoverageZone) {
		t.Fatalf("invalid coverage zone error = %v, want ErrInvalidCoverageZone", err)
	}
}

func TestCoverageZonesParseIgnoresInvalidStoredValues(t *testing.T) {
	service := newTestService(t)

	if _, err := service.DB.Exec(
		`UPDATE site_settings SET coverage_json = ? WHERE id = 1`,
		`["palermo","PALERMO","bad value","recoleta"]`,
	); err != nil {
		t.Fatalf("store legacy coverage: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get stored coverage: %v", err)
	}
	if len(value.CoverageZones) != 2 ||
		value.CoverageZones[0] != "palermo" ||
		value.CoverageZones[1] != "recoleta" {
		t.Fatalf("parsed coverage zones = %#v", value.CoverageZones)
	}
}
