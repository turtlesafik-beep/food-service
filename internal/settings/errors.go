package settings

import "errors"

var (
	ErrInvalidCurrency = errors.New("invalid currency")
	ErrLogoNotUploaded = errors.New("site logo is not uploaded")

	ErrInvalidContact  = errors.New("Укажите название и значение контакта.")
	ErrTooManyContacts = errors.New("Можно добавить не больше 50 контактов.")
	ErrContactTooLong  = errors.New("Название контакта — до 120 символов, значение — до 500.")

	ErrInvalidHeroCopy = errors.New("Некорректный текст приветственного блока.")
	ErrHeroTextTooLong = errors.New("Текст приветственного блока слишком длинный.")

	ErrInvalidGalleryCopy = errors.New("Некорректный текст приветственного блока галереи.")
	ErrGalleryTextTooLong = errors.New("Текст приветственного блока галереи слишком длинный.")

	ErrInvalidCoverageCopy = errors.New("Некорректный текст приветственного блока страницы зон работы.")
	ErrCoverageTextTooLong = errors.New("Текст приветственного блока страницы зон работы слишком длинный.")

	ErrInvalidCoverageZone  = errors.New("Некорректный район в зонах обслуживания.")
	ErrTooManyCoverageZones = errors.New("Можно выбрать не больше 64 районов.")

	ErrInvalidSteps    = errors.New("Некорректный текст блока «Три простых шага».")
	ErrStepsRequired   = errors.New("Добавьте хотя бы один шаг.")
	ErrTooManySteps    = errors.New("Можно добавить не больше 5 шагов.")
	ErrStepTextTooLong = errors.New("Текст шага слишком длинный.")

	ErrInvalidStepsCopy     = errors.New("Некорректный заголовок блока «Как это работает».")
	ErrStepsCopyTextTooLong = errors.New("Заголовок блока «Как это работает» слишком длинный.")
)
