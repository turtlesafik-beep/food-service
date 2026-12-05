package settings

import (
	"encoding/json"
	"strings"
)

// The "three simple steps" block follows the same two-layer model as the
// welcome block and the other editable copy blocks:
//
//  1. DefaultSteps is the permanent source of truth. It is compiled into the
//     application and is never read from or written to the database.
//  2. The administrator layer is stored as an ordered JSON array in
//     site_settings.steps_json. An empty column means the built-in steps.
//
// The built-in texts keep the same bilingual "Russian | Spanish" format as the
// administrator-entered values, so both use one localization path. The original
// constants are never modified.
const (
	DefaultStep1Title       = "Выберите блюда | Elegí los platos"
	DefaultStep1Description = "Откройте меню, посмотрите состав и добавьте подходящие позиции в корзину. | " +
		"Abrí el menú, revisá los ingredientes y agregá los platos que quieras al carrito."
	DefaultStep2Title       = "Отправьте заказ | Enviá el pedido"
	DefaultStep2Description = "Укажите имя и телефон. Мы проверим актуальные цены и состав на сервере. | " +
		"Indicá tu nombre y teléfono. Verificaremos los precios y el contenido actual del pedido en el servidor."
	DefaultStep3Title       = "Получите список | Recibí la lista"
	DefaultStep3Description = "По ссылке откроется ваш заказ с точным списком продуктов и итоговой суммой. | " +
		"El enlace abrirá tu pedido con la lista exacta de productos y el monto total."

	// The storefront hides prices as a whole. The built-in steps then use the
	// same price-free descriptions that the original static markup used.
	DefaultStep2DescriptionNoPrices = "Укажите имя и телефон. Мы проверим состав и наличие на сервере. | " +
		"Indicá tu nombre y teléfono. Verificaremos el contenido del pedido y la disponibilidad de los platos en el servidor."
	DefaultStep3DescriptionNoPrices = "По ссылке откроется ваш заказ с точным списком продуктов. | " +
		"El enlace abrirá tu pedido con la lista exacta de productos."

	// MinSteps and MaxSteps bound the ordered block. The admin editor follows
	// the same limits, so a malformed request can never create an empty block
	// or a layout with more than five cards.
	MinSteps = 1
	MaxSteps = 5

	// MaxStepFieldLength keeps one title or description reasonably small.
	MaxStepFieldLength = 2000
)

// DefaultSteps is the immutable set of original step texts.
var DefaultSteps = []Step{
	{Title: DefaultStep1Title, Description: DefaultStep1Description},
	{Title: DefaultStep2Title, Description: DefaultStep2Description},
	{Title: DefaultStep3Title, Description: DefaultStep3Description},
}

// DefaultStepsNoPrices is used only while no administrator steps are stored and
// prices are hidden. It keeps the historical price-free wording of the block.
var DefaultStepsNoPrices = []Step{
	{Title: DefaultStep1Title, Description: DefaultStep1Description},
	{Title: DefaultStep2Title, Description: DefaultStep2DescriptionNoPrices},
	{Title: DefaultStep3Title, Description: DefaultStep3DescriptionNoPrices},
}

// Step is one ordered card of the public "how it works" block. Title and
// Description use the shared "Russian | Spanish" storage format. The admin
// editor exposes the two languages as separate fields.
type Step struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func cloneSteps(steps []Step) []Step {
	cloned := make([]Step, len(steps))
	copy(cloned, steps)
	return cloned
}

// ResolveSteps applies stored administrator steps on top of the protected
// defaults. A nil slice means the administrator has not configured the block,
// so the built-in three steps are used.
func ResolveSteps(stored []Step) []Step {
	if stored == nil {
		return cloneSteps(DefaultSteps)
	}
	return cloneSteps(stored)
}

// localizeStepText selects the public value of one bilingual step field. It
// falls back to the other language when the requested one is blank, so a
// missing translation never produces an empty card.
func localizeStepText(value, language string) string {
	russian, spanish, hasSeparator := splitBilingualText(value)

	if NormalizeLanguage(language) == LanguageES {
		if hasSeparator && spanish != "" {
			return spanish
		}
		return russian
	}

	if russian != "" {
		return russian
	}
	return spanish
}

// LocalizeSteps produces the public step list for the requested language. The
// stored settings are never modified; this only builds the response body.
func LocalizeSteps(steps []Step, language string) []Step {
	localized := make([]Step, 0, len(steps))
	for _, step := range steps {
		title := localizeStepText(step.Title, language)
		description := localizeStepText(step.Description, language)
		if title == "" && description == "" {
			continue
		}
		localized = append(localized, Step{Title: title, Description: description})
	}
	return localized
}

// NormalizeSteps trims accidental whitespace, drops completely blank editor
// rows and enforces the 1..5 limit. A partially filled row is kept: the public
// page simply omits whichever element is blank.
func NormalizeSteps(input []Step) ([]Step, error) {
	if len(input) > MaxSteps {
		return nil, ErrTooManySteps
	}

	steps := make([]Step, 0, len(input))
	for _, item := range input {
		title := strings.TrimSpace(item.Title)
		description := strings.TrimSpace(item.Description)
		if title == "" && description == "" {
			continue
		}
		if len([]rune(title)) > MaxStepFieldLength ||
			len([]rune(description)) > MaxStepFieldLength {
			return nil, ErrStepTextTooLong
		}
		steps = append(steps, Step{Title: title, Description: description})
	}

	if len(steps) < MinSteps {
		return nil, ErrStepsRequired
	}
	return steps, nil
}

func equalStepField(left, right Step) bool {
	return left.Title == right.Title && left.Description == right.Description
}

func equalSteps(left, right []Step) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if !equalStepField(left[index], right[index]) {
			return false
		}
	}
	return true
}

// ValidateSteps checks a value read from a backup archive without changing it.
// Restore rejects malformed manifests before any live data is replaced.
func ValidateSteps(steps []Step) error {
	if steps == nil {
		return nil
	}

	normalized, err := NormalizeSteps(steps)
	if err != nil {
		return err
	}
	if !equalSteps(normalized, steps) {
		return ErrInvalidSteps
	}
	return nil
}

// ParseSteps decodes site_settings.steps_json. Missing, malformed or stale
// data never breaks the public page: it simply means the built-in steps are
// used.
func ParseSteps(raw string) []Step {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	var stored []Step
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil
	}

	steps, err := NormalizeSteps(stored)
	if err != nil {
		return nil
	}
	return steps
}

// MarshalSteps encodes a normalized step list for storage and backup. A nil
// list is the explicit "use the built-in defaults" state and is stored as an
// empty string.
func MarshalSteps(steps []Step) (string, error) {
	if steps == nil {
		return "", nil
	}

	normalized, err := NormalizeSteps(steps)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
