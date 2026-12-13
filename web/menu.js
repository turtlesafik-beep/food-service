"use strict";

const cartCore = window.FoodServiceCart;
const langCore = window.FoodServiceLang;
const CART_STORAGE_KEY = cartCore.key;
const CUSTOM_DISHES_STORAGE_KEY = "food-service-custom-dishes-v1";
const CHECKOUT_NAME_MAX_LENGTH = 100;
const CUSTOM_DISH_MAX_COUNT = 20;
const CUSTOM_DISH_MAX_INGREDIENTS = 30;
const CUSTOM_DISH_MAX_NAME_LENGTH = 200;
const CUSTOM_DISH_MAX_DESCRIPTION_LENGTH = 1000;
const CUSTOM_DISH_MAX_QUANTITY = 100;
const CUSTOM_DISH_INGREDIENT_NAME_MAX_LENGTH = 200;
const CUSTOM_DISH_INGREDIENT_QUANTITY_MAX_LENGTH = 100;

function normalizeCurrency(value) {
    return cartCore.normalizeCurrency(value);
}

function normalizeBrandName(value) {
    const name = String(value ?? "").trim();
    return name || DEFAULT_SETTINGS.brandName;
}

function normalizeHeroCopy(value) {
    const source = value && typeof value === "object" ? value : {};
    const read = (key) => typeof source[key] === "string" ? source[key].trim() : "";

    return {
        eyebrow: read("eyebrow"),
        title: read("title"),
        titleAccent: read("title_accent"),
        lead: read("lead"),
        point1: read("point_1"),
        point2: read("point_2"),
        point3: read("point_3"),
        badgeLabel: read("badge_label"),
        badgeText: read("badge_text")
    };
}

function normalizeSteps(value) {
    if (!Array.isArray(value)) {
        return [];
    }

    return value
        .map((step) => ({
            title: typeof step?.title === "string" ? step.title.trim() : "",
            description: typeof step?.description === "string" ? step.description.trim() : ""
        }))
        .filter((step) => step.title !== "" || step.description !== "");
}

function normalizeStepsCopy(value) {
    if (!value || typeof value !== "object") {
        return null;
    }

    return {
        eyebrow: typeof value.eyebrow === "string" ? value.eyebrow.trim() : "",
        title: typeof value.title === "string" ? value.title.trim() : ""
    };
}

function normalizeContacts(value) {
    if (!Array.isArray(value)) {
        return [];
    }

    return value
        .map((item) => ({
            name: typeof item?.name === "string" ? item.name.trim() : "",
            value: typeof item?.value === "string" ? item.value.trim() : "",
            showQr: item?.show_qr === true
        }))
        .filter((item) => item.name !== "" && item.value !== "");
}

const DEFAULT_SETTINGS = {
    showPrices: true,
    currency: "RUB",
    brandName: "Tatiana al sabor",
    logoUrl: "",
    showLogo: false,
    heroPhotoUrl: "",
    heroCopy: null,
    steps: [],
    stepsCopy: null,
    contacts: []
};

const MENU_LABELS = {
    home: { ru: "Домашнее меню", es: "Menú casero" },
    banquet: { ru: "Банкетное меню", es: "Menú de banquete" }
};

// Static public home page copy that has no admin-editable equivalent. Only the
// visible labels are translated; the selectors and markup stay untouched.
const STATIC_TEXT = {
    ru: {
        navMenu: "Меню",
        navGallery: "Галерея",
        navContacts: "Контакты",
        navCoverage: "Зоны работы",
        navHowItWorks: "Как это работает",
        navCart: "Корзина",
        installApp: "Установить приложение",
        menuEyebrow: "Меню",
        menuHeading: "Выберите блюда",
        menuPlaceholderTitle: "Выберите меню",
        menuPlaceholderText: "Домашнее меню — на каждый день, банкетное — для праздничного стола.",
        menuPlaceholderButton: "К выбору меню",
        menuNotePrices: "Все блюда доступны для заказа. Цены и состав указаны за одну порцию.",
        menuNoteNoPrices: "Все блюда доступны для заказа. Состав указан за одну порцию.",
        menuSwitch: "← Выбрать другое меню",
        filterAll: "Все",
        dishDetails: "Подробнее",
        dishCollapse: "Свернуть",
        dishAdd: "Добавить",
        dishRecipe: "Состав",
        unitG: "г",
        unitMl: "мл",
        unitPcs: "шт.",
        priceOnRequest: "Стоимость уточняется",
        loadingMenu: "Загружаем",
        howEyebrow: "Как это работает",
        howTitle: "Три спокойных шага",
        stepChooseTitle: "Выберите блюда",
        stepChooseText: "Откройте меню, посмотрите состав и добавьте подходящие позиции в корзину.",
        stepOrderTitle: "Отправьте заказ",
        stepOrderTextPrices: "Укажите имя и телефон. Мы проверим актуальные цены и состав на сервере.",
        stepOrderTextNoPrices: "Укажите имя и телефон. Мы проверим состав и наличие на сервере.",
        stepResultTitle: "Получите список",
        stepResultTextPrices: "По ссылке откроется ваш заказ с точным списком продуктов и итоговой суммой.",
        stepResultTextNoPrices: "По ссылке откроется ваш заказ с точным списком продуктов.",
        contactsEyebrow: "Связь",
        contactsTitle: "Контакты",
        contactsNote: "Нажмите на контакт, чтобы скопировать его значение.",
        footerTagline: "Домашняя кухня с понятным составом и аккуратной подачей.",
        footerOrders: "Заказы принимаются на сайте.",
        footerMenu: "К меню",
        cartGoMenu: "Перейти к меню",
        cartSubmit: "Отправить",
        cartEyebrow: "Ваш заказ",
        cartTitle: "Корзина",
        cartPricePerPortion: "за порцию",
        cartTotalPortions: "Всего порций",
        cartRemove: "Удалить",
        cartEdit: "Редактировать",
        cartFootHintPrices: "Стоимость и наличие проверим при отправке.",
        cartFootHint: "Наличие проверим при отправке.",
        portionOne: "порция",
        portionFew: "порции",
        portionMany: "порций",
        dishRecipeEmpty: "Состав уточняется",
        cartEmptyTitle: "В корзине пока пусто",
        cartEmptyText: "Выберите блюда из меню — они появятся здесь.",
        checkoutEyebrow: "Оформление",
        checkoutTitle: "Отправить заказ",
        checkoutClose: "Закрыть оформление",
        checkoutNameLabel: "Имя * и/или логин Telegram (необязательно)",
        checkoutNamePlaceholder: "Имя и/или логин Telegram",
        checkoutPhoneLabel: "Телефон, привязанный к Telegram или WhatsApp *",
        checkoutPhonePlaceholder: "+54 9 11 1234-5678",
        checkoutCountrySearch: "Поиск страны или кода",
        checkoutCountryPopular: "Популярные страны",
        checkoutCountryAll: "Все страны",
        checkoutCountryNoResults: "Страна не найдена",
        checkoutCountrySelect: "Выберите страну",
        checkoutBuyerLabel: "Кто покупает продукты? *",
        checkoutBuyerSelf: "Я сам",
        checkoutBuyerCompany: "Компания",
        checkoutBuyerWarning: "Закупка продуктов оплачивается отдельно и не входит в стоимость заказа.",
        checkoutCommentLabel: "Комментарий",
        checkoutCommentPlaceholder: "Пожелания к заказу — необязательно",
        checkoutBack: "Вернуться в корзину",
        checkoutSubmit: "Отправить заказ",
        checkoutSubmitting: "Отправляем…",
        checkoutHintPrices: "Сумма и состав заказа проверяются на сервере. После отправки откроется страница с секретной ссылкой на заказ.",
        checkoutHintNoPrices: "Состав заказа проверяется на сервере. После отправки откроется страница с секретной ссылкой на заказ.",
        checkoutEmpty: "Корзина пуста",
        checkoutSummaryTitle: "Ваш заказ",
        checkoutTotal: "Итого",
        checkoutToastEmpty: "Корзина пуста.",
        checkoutErrorName: "Укажите имя.",
        checkoutErrorPhone: "Укажите телефон, привязанный к Telegram или WhatsApp.",
        checkoutErrorPhoneInvalid: "Введите корректный номер телефона для выбранной страны.",
        checkoutErrorBuyer: "Выберите, кто покупает продукты.",
        checkoutErrorCartEmpty: "Корзина пуста. Вернитесь в меню и выберите блюда.",
        checkoutErrorDishUnavailable: "Одно из блюд стало недоступно. Мы обновили меню — проверьте корзину.",
        checkoutErrorQuantity: "Проверьте количество блюд в корзине.",
        checkoutErrorNameTooLong: "Имя и/или логин Telegram не должны быть длиннее 100 символов.",
        checkoutErrorTooManyItems: "В заказе слишком много позиций (максимум 500).",
        checkoutErrorQuantityLimit: "Количество порций одной позиции не должно превышать 1000.",
        checkoutErrorRequestTooLarge: "Заказ слишком большой. Сократите количество позиций или комментарий.",
        checkoutErrorRateLimit: "Слишком много попыток. Подождите минуту и попробуйте снова.",
        checkoutErrorSubmit: "Не удалось отправить заказ. Попробуйте ещё раз.",
        checkoutErrorNetwork: "Не удалось связаться с сервером. Проверьте соединение и попробуйте снова.",
        checkoutErrorMissingLink: "Сервер не вернул ссылку на заказ.",
        pageTitle: "Tatiana al sabor — домашняя кухня",
        pageDescription: "Домашняя кухня с понятным составом. Выберите блюда, отправьте заказ и получите ссылку со списком продуктов.",
        skipToMenu: "Перейти к меню",
        navMain: "Основная навигация",
        languageGroup: "Язык сайта",
        langRussian: "Русский язык",
        langSpanish: "Español",
        cartOpen: "Открыть корзину",
        navOpen: "Открыть меню навигации",
        navClose: "Закрыть меню навигации",
        mobileNavTitle: "Навигация",
        mobileNavClose: "Закрыть меню навигации",
        mobileNav: "Мобильная навигация",
        menuChoiceGroup: "Выбор меню",
        heroPoints: "Преимущества",
        heroIllustration: "Иллюстрация блюда на тарелке",
        menuFilters: "Фильтр по категориям",
        searchLabel: "Поиск блюд",
        searchPlaceholder: "Найти блюдо или ингредиент",
        searchClear: "Очистить поиск",
        searchEmptyTitle: "Ничего не найдено",
        searchEmptyText: "Попробуйте изменить запрос или посмотрите всё меню.",
        searchReset: "Очистить поиск",
        searchNoDishes: "По запросу «{query}» ничего не найдено.",
        customDishAddButton: "Добавить своё блюдо",
        customDishPanelEyebrow: "Своё блюдо",
        customDishPanelTitle: "Блюдо, которого нет в меню",
        customDishEditTitle: "Редактирование блюда",
        customDishClose: "Закрыть форму",
        customDishNameLabel: "Название блюда *",
        customDishNamePlaceholder: "Например, мамин плов",
        customDishDescriptionLabel: "Описание / пожелания",
        customDishDescriptionPlaceholder: "Как приготовить, что учесть — необязательно",
        customDishQuantityLabel: "Количество порций *",
        customDishIngredientsLabel: "Ингредиенты *",
        customDishIngredientNameLabel: "Ингредиент",
        customDishIngredientNamePlaceholder: "Найдите или введите ингредиент",
        customDishIngredientQuantityLabel: "Количество",
        customDishIngredientQuantityPlaceholder: "300 г, 2 штуки, по вкусу",
        customDishIngredientHint: "Выберите ингредиент из подсказок или введите свой. Количество указывается свободным текстом.",
        customDishIngredientNoResults: "Ничего не найдено. Можно ввести ингредиент вручную.",
        customDishAddIngredient: "Добавить ингредиент",
        customDishRemoveIngredient: "Удалить ингредиент",
        customDishSubmit: "Добавить блюдо",
        customDishSave: "Сохранить изменения",
        customDishCancel: "Отмена",
        customDishErrorName: "Укажите название блюда.",
        customDishErrorQuantity: "Укажите количество порций от 1 до 100.",
        customDishErrorIngredients: "Добавьте хотя бы один ингредиент.",
        customDishErrorIngredientName: "Укажите название ингредиента.",
        customDishErrorIngredientQuantity: "Укажите количество ингредиента.",
        customDishErrorLimit: "Можно добавить не больше 20 своих блюд.",
        customDishErrorIngredientsLimit: "В одном блюде может быть не больше 30 ингредиентов.",
        customDishErrorText: "Слишком длинный текст.",
        customDishAdded: "Своё блюдо добавлено",
        customDishUpdated: "Своё блюдо обновлено",
        customDishRemoved: "Своё блюдо удалено из корзины",
        customDishesCartTitle: "Ваши блюда",
        customDishesSummaryTitle: "Свои блюда",
        customDishSummary: "свои блюда: {count}",
        customDishCartPortions: "Порций своих блюд",
        checkoutErrorCustomDish: "Проверьте данные своих блюд.",
        cartClose: "Закрыть корзину",
        noscript: "Для работы сайта включите JavaScript.",
        backHome: "на главную",
        contactsEmpty: "Контакты пока не указаны.",
        contactCopy: "Копировать",
        contactCopyAria: "Скопировать: {name}",
        copied: "Скопировано",
        copyFailed: "Не удалось скопировать. Выделите значение вручную.",
        cartDishUnavailable: "Некоторые блюда стали недоступны и удалены из корзины.",
        cartDishRemoved: "Блюдо удалено из корзины",
        dishFallback: "Блюдо",
        dishPhotoAlt: "Фотография блюда «{name}»",
        addToCart: "Добавить «{name}» в корзину",
        dishQuantityAria: "Количество блюда «{name}»",
        decreaseDishAria: "Уменьшить количество «{name}»",
        increaseDishAria: "Увеличить количество «{name}»",
        menuEmptyTitle: "Меню пока пусто",
        menuEmptyText: "Загляните позже — мы обновляем меню и готовим новые блюда.",
        menuNoDishes: "Пока нет доступных блюд.",
        categoryEmptyTitle: "В этой категории пока нет блюд",
        categoryEmptyText: "Выберите другую категорию или посмотрите всё меню.",
        showAll: "Показать все",
        categoryNoDishes: "В категории «{category}» нет доступных блюд.",
        menuLoadErrorTitle: "Не удалось загрузить меню",
        menuLoadErrorText: "Проверьте подключение к интернету и попробуйте ещё раз.",
        retry: "Повторить",
        categoriesLoadError: "Не удалось загрузить категории",
        filtersLoadError: "Не удалось загрузить фильтры. Показаны все блюда.",
        menuRefreshError: "Не удалось обновить меню. Показано последнее загруженное.",
        cartLoadingTitle: "Загружаем меню",
        cartLoadingText: "Это займёт несколько секунд.",
        cartUnavailableTitle: "Меню недоступно",
        cartUnavailableText: "Не удалось загрузить блюда. Проверьте соединение и попробуйте снова.",
        heroEyebrow: "Домашняя кухня · готовим с душой",
        heroTitle: "Вкусная еда,",
        heroTitleAccent: "как дома",
        heroLead: "Спокойный домашний вкус, понятный состав и аккуратная подача. Выберите блюда, отправьте заказ — а мы соберём для вас точный список продуктов.",
        heroPoint1: "Свежие продукты",
        heroPoint2: "Понятный состав",
        heroPoint3: "Готовим под заказ",
        heroBadgeLabel: "Сегодня",
        heroBadgeText: "Готовим под заказ"
    },
    es: {
        navMenu: "Menú",
        navGallery: "Galería",
        navContacts: "Contactos",
        navCoverage: "Zonas de cobertura",
        navHowItWorks: "Cómo funciona",
        navCart: "Carrito",
        installApp: "Instalar la aplicación",
        menuEyebrow: "Menú",
        menuHeading: "Elegí los platos",
        menuPlaceholderTitle: "Elegí un menú",
        menuPlaceholderText: "Menú casero para el día a día y menú de banquete para una mesa de celebración.",
        menuPlaceholderButton: "Elegir menú",
        menuNotePrices: "Todos los platos se pueden pedir. Los precios y los ingredientes se indican por porción.",
        menuNoteNoPrices: "Todos los platos se pueden pedir. Los ingredientes se indican por porción.",
        menuSwitch: "← Elegir otro menú",
        filterAll: "Todos",
        dishDetails: "Más información",
        dishCollapse: "Ocultar",
        dishAdd: "Agregar",
        dishRecipe: "Ingredientes",
        unitG: "g",
        unitMl: "ml",
        unitPcs: "u.",
        priceOnRequest: "Precio a consultar",
        loadingMenu: "Cargando",
        howEyebrow: "Cómo funciona",
        howTitle: "Tres pasos sencillos",
        stepChooseTitle: "Elegí los platos",
        stepChooseText: "Abrí el menú, revisá los ingredientes y agregá los platos que quieras al carrito.",
        stepOrderTitle: "Enviá el pedido",
        stepOrderTextPrices: "Indicá tu nombre y teléfono. Verificaremos los precios y el contenido actual del pedido en el servidor.",
        stepOrderTextNoPrices: "Indicá tu nombre y teléfono. Verificaremos el contenido del pedido y la disponibilidad de los platos en el servidor.",
        stepResultTitle: "Recibí la lista",
        stepResultTextPrices: "El enlace abrirá tu pedido con la lista exacta de productos y el monto total.",
        stepResultTextNoPrices: "El enlace abrirá tu pedido con la lista exacta de productos.",
        contactsEyebrow: "Contacto",
        contactsTitle: "Contactos",
        contactsNote: "Tocá un contacto para copiarlo.",
        footerTagline: "Cocina casera con una composición clara y una presentación cuidada.",
        footerOrders: "Los pedidos se realizan en el sitio web.",
        footerMenu: "Ir al menú",
        cartGoMenu: "Ir al menú",
        cartSubmit: "Enviar",
        cartEyebrow: "Tu pedido",
        cartTitle: "Carrito",
        cartPricePerPortion: "por porción",
        cartTotalPortions: "Total de porciones",
        cartRemove: "Eliminar",
        cartEdit: "Editar",
        cartFootHintPrices: "Verificaremos el precio y la disponibilidad al enviar el pedido.",
        cartFootHint: "Confirmaremos la disponibilidad al enviar el pedido.",
        portionOne: "porción",
        portionFew: "porciones",
        portionMany: "porciones",
        dishRecipeEmpty: "Ingredientes por confirmar",
        cartEmptyTitle: "El carrito está vacío",
        cartEmptyText: "Elegí platos del menú y aparecerán aquí.",
        checkoutEyebrow: "Pedido",
        checkoutTitle: "Enviar pedido",
        checkoutClose: "Cerrar",
        checkoutNameLabel: "Nombre * y/o usuario de Telegram (opcional)",
        checkoutNamePlaceholder: "Nombre y/o usuario de Telegram",
        checkoutPhoneLabel: "Teléfono vinculado a Telegram o WhatsApp *",
        checkoutPhonePlaceholder: "+54 9 11 1234-5678",
        checkoutCountrySearch: "Buscar país o código",
        checkoutCountryPopular: "Países populares",
        checkoutCountryAll: "Todos los países",
        checkoutCountryNoResults: "No se encontró el país",
        checkoutCountrySelect: "Elegí un país",
        checkoutBuyerLabel: "¿Quién compra los productos? *",
        checkoutBuyerSelf: "Yo mismo",
        checkoutBuyerCompany: "Empresa",
        checkoutBuyerWarning: "La compra de productos se paga por separado y no está incluida en el precio del pedido.",
        checkoutCommentLabel: "Comentario",
        checkoutCommentPlaceholder: "Indicaciones para el pedido (opcional)",
        checkoutBack: "Volver al carrito",
        checkoutSubmit: "Enviar pedido",
        checkoutSubmitting: "Enviando…",
        checkoutHintPrices: "El monto y el contenido del pedido se verifican en el servidor. Después de enviarlo, se abrirá una página con un enlace privado al pedido.",
        checkoutHintNoPrices: "El contenido del pedido se verifica en el servidor. Después de enviarlo, se abrirá una página con un enlace privado al pedido.",
        checkoutEmpty: "El carrito está vacío",
        checkoutSummaryTitle: "Tu pedido",
        checkoutTotal: "Total",
        checkoutToastEmpty: "El carrito está vacío.",
        checkoutErrorName: "Indicá tu nombre.",
        checkoutErrorPhone: "Indicá el teléfono vinculado a Telegram o WhatsApp.",
        checkoutErrorPhoneInvalid: "Ingresá un número de teléfono válido para el país seleccionado.",
        checkoutErrorBuyer: "Elegí quién compra los productos.",
        checkoutErrorCartEmpty: "El carrito está vacío. Volvé al menú y elegí platos.",
        checkoutErrorDishUnavailable: "Uno de los platos ya no está disponible. Actualizamos el menú; revisá el carrito.",
        checkoutErrorQuantity: "Revisá la cantidad de platos del carrito.",
        checkoutErrorNameTooLong: "El nombre y/o el usuario de Telegram no deben superar los 100 caracteres.",
        checkoutErrorTooManyItems: "El pedido tiene demasiados artículos (máximo 500).",
        checkoutErrorQuantityLimit: "La cantidad de porciones de un artículo no debe superar 1000.",
        checkoutErrorRequestTooLarge: "El pedido es demasiado grande. Reducí el número de artículos o el comentario.",
        checkoutErrorRateLimit: "Demasiados intentos. Esperá un minuto e intentá de nuevo.",
        checkoutErrorSubmit: "No se pudo enviar el pedido. Intentá de nuevo.",
        checkoutErrorNetwork: "No se pudo conectar con el servidor. Revisá la conexión e intentá de nuevo.",
        checkoutErrorMissingLink: "El servidor no devolvió el enlace del pedido.",
        pageTitle: "Tatiana al sabor — cocina casera",
        pageDescription: "Cocina casera con una composición clara. Elegí los platos, enviá tu pedido y recibí un enlace con la lista de productos.",
        skipToMenu: "Ir al menú",
        navMain: "Navegación principal",
        languageGroup: "Idioma del sitio",
        langRussian: "Idioma ruso",
        langSpanish: "Español",
        cartOpen: "Abrir el carrito",
        navOpen: "Abrir menú de navegación",
        navClose: "Cerrar menú de navegación",
        mobileNavTitle: "Navegación",
        mobileNavClose: "Cerrar menú de navegación",
        mobileNav: "Navegación móvil",
        menuChoiceGroup: "Elección de menú",
        heroPoints: "Ventajas",
        heroIllustration: "Ilustración de un plato servido",
        menuFilters: "Filtrar por categorías",
        searchLabel: "Buscar platos",
        searchPlaceholder: "Buscar un plato o ingrediente",
        searchClear: "Borrar búsqueda",
        searchEmptyTitle: "No encontramos platos",
        searchEmptyText: "Probá con otra búsqueda o consultá todo el menú.",
        searchReset: "Borrar búsqueda",
        searchNoDishes: "No se encontraron platos para «{query}».",
        customDishAddButton: "Agregar mi plato",
        customDishPanelEyebrow: "Tu plato",
        customDishPanelTitle: "Un plato que no está en el menú",
        customDishEditTitle: "Editar plato",
        customDishClose: "Cerrar formulario",
        customDishNameLabel: "Nombre del plato *",
        customDishNamePlaceholder: "Por ejemplo, el arroz de mamá",
        customDishDescriptionLabel: "Descripción / indicaciones",
        customDishDescriptionPlaceholder: "Cómo prepararlo, qué tener en cuenta (opcional)",
        customDishQuantityLabel: "Cantidad de porciones *",
        customDishIngredientsLabel: "Ingredientes *",
        customDishIngredientNameLabel: "Ingrediente",
        customDishIngredientNamePlaceholder: "Buscá o escribí un ingrediente",
        customDishIngredientQuantityLabel: "Cantidad",
        customDishIngredientQuantityPlaceholder: "300 g, 2 unidades, a gusto",
        customDishIngredientHint: "Elegí un ingrediente de las sugerencias o escribí el tuyo. La cantidad es texto libre.",
        customDishIngredientNoResults: "No se encontró nada. Podés escribir el ingrediente a mano.",
        customDishAddIngredient: "Agregar ingrediente",
        customDishRemoveIngredient: "Quitar ingrediente",
        customDishSubmit: "Agregar plato",
        customDishSave: "Guardar cambios",
        customDishCancel: "Cancelar",
        customDishErrorName: "Indicá el nombre del plato.",
        customDishErrorQuantity: "Indicá una cantidad de porciones entre 1 y 100.",
        customDishErrorIngredients: "Agregá al menos un ingrediente.",
        customDishErrorIngredientName: "Indicá el nombre del ingrediente.",
        customDishErrorIngredientQuantity: "Indicá la cantidad del ingrediente.",
        customDishErrorLimit: "Podés agregar como máximo 20 platos propios.",
        customDishErrorIngredientsLimit: "Un plato puede tener como máximo 30 ingredientes.",
        customDishErrorText: "El texto es demasiado largo.",
        customDishAdded: "Plato propio agregado",
        customDishUpdated: "Plato propio actualizado",
        customDishRemoved: "Plato propio eliminado del carrito",
        customDishesCartTitle: "Tus platos",
        customDishesSummaryTitle: "Platos propios",
        customDishSummary: "platos propios: {count}",
        customDishCartPortions: "Porciones de platos propios",
        checkoutErrorCustomDish: "Revisá los datos de tus platos.",
        cartClose: "Cerrar el carrito",
        noscript: "Activá JavaScript para usar el sitio.",
        backHome: "al inicio",
        contactsEmpty: "Todavía no hay contactos.",
        contactCopy: "Copiar",
        contactCopyAria: "Copiar: {name}",
        copied: "Copiado",
        copyFailed: "No se pudo copiar. Seleccioná el valor manualmente.",
        cartDishUnavailable: "Algunos platos ya no están disponibles y se eliminaron del carrito.",
        cartDishRemoved: "Plato eliminado del carrito",
        dishFallback: "Plato",
        dishPhotoAlt: "Foto del plato «{name}»",
        addToCart: "Agregar «{name}» al carrito",
        dishQuantityAria: "Cantidad del plato «{name}»",
        decreaseDishAria: "Reducir la cantidad de «{name}»",
        increaseDishAria: "Aumentar la cantidad de «{name}»",
        menuEmptyTitle: "El menú está vacío por ahora",
        menuEmptyText: "Volvé más tarde: actualizamos el menú y preparamos nuevos platos.",
        menuNoDishes: "Aún no hay platos disponibles.",
        categoryEmptyTitle: "Aún no hay platos en esta categoría",
        categoryEmptyText: "Elegí otra categoría o consultá todo el menú.",
        showAll: "Mostrar todos",
        categoryNoDishes: "No hay platos disponibles en la categoría «{category}».",
        menuLoadErrorTitle: "No se pudo cargar el menú",
        menuLoadErrorText: "Revisá tu conexión a internet e intentá de nuevo.",
        retry: "Reintentar",
        categoriesLoadError: "No se pudieron cargar las categorías",
        filtersLoadError: "No se pudieron cargar los filtros. Se muestran todos los platos.",
        menuRefreshError: "No se pudo actualizar el menú. Se muestra la última versión cargada.",
        cartLoadingTitle: "Cargando el menú",
        cartLoadingText: "Tardará unos segundos.",
        cartUnavailableTitle: "Menú no disponible",
        cartUnavailableText: "No se pudieron cargar los platos. Revisá la conexión e intentá de nuevo.",
        heroEyebrow: "Cocina casera · hecha con cariño",
        heroTitle: "Comida deliciosa,",
        heroTitleAccent: "como en casa",
        heroLead: "Un sabor casero y equilibrado, una composición clara y una presentación cuidada. Elegí los platos, enviá tu pedido y nosotros prepararemos una lista exacta de productos para vos.",
        heroPoint1: "Productos frescos",
        heroPoint2: "Composición clara",
        heroPoint3: "Cocinamos a pedido",
        heroBadgeLabel: "Hoy",
        heroBadgeText: "Cocinamos a pedido"
    }
};

function staticText(key) {
    const dictionary = STATIC_TEXT[currentLanguage] || STATIC_TEXT.ru;
    return dictionary[key] ?? STATIC_TEXT.ru[key] ?? "";
}

function textWith(key, replacements = {}) {
    return Object.entries(replacements).reduce(
        (text, [name, value]) => text.replaceAll(`{${name}}`, value),
        staticText(key)
    );
}

function phoneLabels() {
    return {
        search: staticText("checkoutCountrySearch"),
        popular: staticText("checkoutCountryPopular"),
        all: staticText("checkoutCountryAll"),
        noResults: staticText("checkoutCountryNoResults"),
        selectCountry: staticText("checkoutCountrySelect")
    };
}

// The international phone component keeps its own country list and formatting
// state. It is created once because closing the checkout modal must not lose
// the selected country or the typed draft.
function initPhoneInput() {
    if (!window.FoodServicePhone || !customerPhone || !phoneCountryButton) {
        return;
    }

    phoneInput = window.FoodServicePhone.create({
        input: customerPhone,
        button: phoneCountryButton,
        flag: phoneCountryFlag,
        name: phoneCountryName,
        code: phoneCountryCode,
        language: currentLanguage,
        labels: phoneLabels(),
        onChange: (value) => {
            state.checkoutDraft.phone = value;
            clearFieldError(customerPhone, phoneError);
        }
    });
}

function defaultHeroCopy() {
    return {
        eyebrow: staticText("heroEyebrow"),
        title: staticText("heroTitle"),
        titleAccent: staticText("heroTitleAccent"),
        lead: staticText("heroLead"),
        point1: staticText("heroPoint1"),
        point2: staticText("heroPoint2"),
        point3: staticText("heroPoint3"),
        badgeLabel: staticText("heroBadgeLabel"),
        badgeText: staticText("heroBadgeText")
    };
}

function menuLabel(menu) {
    const labels = MENU_LABELS[menu];
    return labels ? (labels[currentLanguage] || labels.ru) : "";
}

// The checkout modal lives in index.html, so its labels, placeholders and the
// hint are updated here instead of being re-rendered. Form values are never
// touched, which keeps the visitor's draft while the language changes.
function applyCheckoutCopy() {
    if (checkoutEyebrow) {
        checkoutEyebrow.textContent = staticText("checkoutEyebrow");
    }
    if (checkoutTitle) {
        checkoutTitle.textContent = staticText("checkoutTitle");
    }
    if (checkoutClose) {
        checkoutClose.setAttribute("aria-label", staticText("checkoutClose"));
    }
    if (customerNameLabel) {
        customerNameLabel.textContent = staticText("checkoutNameLabel");
    }
    if (customerName) {
        customerName.placeholder = staticText("checkoutNamePlaceholder");
    }
    if (customerPhoneLabel) {
        customerPhoneLabel.textContent = staticText("checkoutPhoneLabel");
    }
    if (customerPhone) {
        customerPhone.placeholder = staticText("checkoutPhonePlaceholder");
    }
    if (phoneInput) {
        phoneInput.setLanguage(currentLanguage);
        phoneInput.setLabels(phoneLabels());
    }
    if (buyerLegend) {
        buyerLegend.textContent = staticText("checkoutBuyerLabel");
    }
    if (buyerSelfLabel) {
        buyerSelfLabel.textContent = staticText("checkoutBuyerSelf");
    }
    if (buyerCompanyLabel) {
        buyerCompanyLabel.textContent = staticText("checkoutBuyerCompany");
    }
    if (buyerWarning) {
        buyerWarning.textContent = staticText("checkoutBuyerWarning");
    }
    if (customerCommentLabel) {
        customerCommentLabel.textContent = staticText("checkoutCommentLabel");
    }
    if (customerComment) {
        customerComment.placeholder = staticText("checkoutCommentPlaceholder");
    }
    if (checkoutBack) {
        checkoutBack.textContent = staticText("checkoutBack");
    }
    if (checkoutSubmit) {
        checkoutSubmit.textContent = staticText(
            state.isSubmitting ? "checkoutSubmitting" : "checkoutSubmit"
        );
    }
    if (checkoutHint) {
        checkoutHint.textContent = staticText(
            showPrices() ? "checkoutHintPrices" : "checkoutHintNoPrices"
        );
    }

    // Re-translate visible checkout errors in place; the entered form values
    // stay untouched.
    [nameError, phoneError, buyerError, checkoutError].forEach((element) => {
        if (element && !element.hidden && element.dataset.textKey) {
            element.textContent = staticText(element.dataset.textKey);
        }
    });

    if (state.isCheckoutOpen) {
        renderCheckoutSummary();
    }
}

const menuList = document.querySelector("#menu-list");
const menuStatus = document.querySelector("#menu-status");
const menuFilters = document.querySelector("#menu-filters");
const menuSearch = document.querySelector("#menu-search");
const menuCustomAdd = document.querySelector("#menu-custom-add");
const customDishPanel = document.querySelector("#custom-dish-panel");
const customDishForm = document.querySelector("#custom-dish-form");
const customDishClose = document.querySelector("#custom-dish-close");
const customDishCancel = document.querySelector("#custom-dish-cancel");
const customDishTitle = document.querySelector("#custom-dish-title");
const customDishSubmit = document.querySelector("#custom-dish-submit");
const customDishName = document.querySelector("#custom-dish-name");
const customDishDescription = document.querySelector("#custom-dish-description");
const customDishQuantity = document.querySelector("#custom-dish-quantity");
const customDishIngredients = document.querySelector("#custom-dish-ingredients");
const customDishIngredientAdd = document.querySelector("#custom-dish-ingredient-add");
const customDishIngredientOptions = document.querySelector("#custom-dish-ingredient-options");
const customDishError = document.querySelector("#custom-dish-error");
const menuSearchInput = document.querySelector("#menu-search-input");
const menuSearchClear = document.querySelector("#menu-search-clear");
const menuHeading = document.querySelector("#menu-heading");
const menuChoice = document.querySelector("#menu-choice");
const menuChoiceButtons = document.querySelectorAll("[data-menu-choice]");
const menuSwitch = document.querySelector("[data-menu-switch]");
const floatingCart = document.querySelector("#floating-cart");
const floatingCartSummary = document.querySelector("[data-cart-summary]");
const cartCounters = document.querySelectorAll("[data-cart-count]");
const cartDrawer = document.querySelector("#cart-drawer");
const cartBackdrop = document.querySelector("#cart-backdrop");
const cartBody = document.querySelector("#cart-body");
const cartFoot = document.querySelector("#cart-foot");
const cartClose = document.querySelector("#cart-close");
const checkoutModal = document.querySelector("#checkout-modal");
const checkoutViewport = window.FoodServiceCheckoutViewport
    ? window.FoodServiceCheckoutViewport.create(checkoutModal)
    : null;
const checkoutBackdrop = document.querySelector("#checkout-backdrop");
const checkoutSummary = document.querySelector("#checkout-summary");
const checkoutForm = document.querySelector("#checkout-form");
const checkoutError = document.querySelector("#checkout-error");
const checkoutSubmit = document.querySelector("#checkout-submit");
const checkoutBack = document.querySelector("#checkout-back");
const checkoutClose = document.querySelector("#checkout-close");
const checkoutEyebrow = document.querySelector("#checkout-modal .checkout-head .eyebrow");
const checkoutTitle = document.querySelector("#checkout-title");
const checkoutHint = document.querySelector("#checkout-hint");
const customerName = document.querySelector("#customer-name");
const customerPhone = document.querySelector("#customer-phone");
const phoneCountryButton = document.querySelector("#phone-country-button");
const phoneCountryFlag = document.querySelector("#phone-country-flag");
const phoneCountryName = document.querySelector("#phone-country-name");
const phoneCountryCode = document.querySelector("#phone-country-code");
const customerComment = document.querySelector("#customer-comment");
const customerNameLabel = document.querySelector('label[for="customer-name"]');
const customerPhoneLabel = document.querySelector('label[for="customer-phone"]');
const customerCommentLabel = document.querySelector('label[for="customer-comment"]');
const buyerLegend = document.querySelector(".buyer-field legend");
const buyerSelfLabel = document.querySelector('[data-buyer-label="self"]');
const buyerCompanyLabel = document.querySelector('[data-buyer-label="company"]');
const buyerWarning = document.querySelector(".buyer-warning");
const buyerOptions = document.querySelectorAll('input[name="buyer"]');
const nameError = document.querySelector("#name-error");
const phoneError = document.querySelector("#phone-error");
const buyerError = document.querySelector("#buyer-error");
const toastStack = document.querySelector("#toast-stack");
const contactsList = document.querySelector("#contacts-list");
const contactsNote = document.querySelector("#contacts-note");
const mobileNav = document.querySelector("#mobile-nav");
const mobileNavToggle = document.querySelector("[data-mobile-nav-toggle]");
const mobileNavClose = document.querySelector("[data-mobile-nav-close]");
const mobileNavLinks = document.querySelectorAll("[data-mobile-nav-link]");
const mobileNavMedia = window.matchMedia("(max-width: 760px)");
const reducedMotionQuery = window.matchMedia("(prefers-reduced-motion: reduce)");

const state = {
    dishes: [],
    dishIndex: new Map(),
    activeMenu: null,
    activeCategoryId: null,
    searchQuery: "",
    categories: [],
    categoriesLoading: false,
    categoriesError: null,
    menuLoaded: false,
    menuLoading: false,
    catalogLoading: false,
    menuError: null,
    cart: [],
    customDishes: [],
    ingredients: [],
    ingredientIndex: new Map(),
    isCustomDishOpen: false,
    editingCustomDishId: null,
    isCartOpen: false,
    isCheckoutOpen: false,
    isSubmitting: false,
    settings: { ...DEFAULT_SETTINGS },
    checkoutDraft: {
        name: "",
        phone: "",
        buyer: "",
        comment: ""
    }
};

let phoneInput = null;
let lastCartTrigger = null;
let lastCheckoutTrigger = null;
let menuRequestId = 0;
let categoryRequestId = 0;
let settingsRequestId = 0;
let catalogRequestId = 0;
let ingredientRequestId = 0;
let languageSwitchId = 0;
let cartBumpAnimation = null;
let hashScrollFrame = 0;
let customIngredientRowSeq = 0;

// The public language is resolved once from localStorage with the browser
// language as a first-visit fallback. It localizes the home page welcome block
// and the menu filter names; the cart and every other section keep their
// existing content.
let currentLanguage = langCore.current();
langCore.applyDocument(currentLanguage);

function escapeHtml(value) {
    return String(value ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

// Search follows the language selected on the site: the public API already
// returns localized dish names, descriptions and ingredient names. Folding
// diacritics and ё makes the field forgiving in both Russian and Spanish.
function normalizeSearchText(value) {
    return String(value ?? "")
        .normalize("NFD")
        .replace(/[\u0300-\u036f]/g, "")
        .toLowerCase()
        .replaceAll("ё", "е");
}

const dishSearchCache = new WeakMap();

function dishSearchText(dish) {
    const cached = dishSearchCache.get(dish);
    if (cached !== undefined) {
        return cached;
    }

    const ingredients = Array.isArray(dish?.ingredients)
        ? dish.ingredients.map((ingredient) => ingredient?.name).filter(Boolean)
        : [];
    const text = normalizeSearchText([
        dish?.name,
        dish?.description,
        ...ingredients
    ].filter(Boolean).join(" "));

    dishSearchCache.set(dish, text);
    return text;
}

// Every typed word has to be present, so "курица рис" finds a dish even when
// the ingredients are not next to each other in the recipe list.
function searchTokens(query = state.searchQuery) {
    return normalizeSearchText(query).split(/\s+/).filter(Boolean);
}

function hasPrice(value) {
    return cartCore.hasPrice(value);
}

function formatMoney(value) {
    return cartCore.formatMoney(value, state.settings.currency, currentLanguage);
}

function formatPrice(value) {
    return cartCore.formatPrice(
        value,
        state.settings.currency,
        staticText("priceOnRequest"),
        currentLanguage
    );
}

function showPrices() {
    return state.settings.showPrices !== false;
}

async function loadSettings(language = currentLanguage, { preserveScroll = false } = {}) {
    const requestId = ++settingsRequestId;

    try {
        const response = await fetch(
            `/api/settings?lang=${encodeURIComponent(language)}`,
            { cache: "no-store" }
        );

        if (!response.ok) {
            return;
        }

        const data = await response.json();
        if (!data || typeof data !== "object") {
            return;
        }

        // A slower response for a previous language must not overwrite the
        // language the visitor selected last.
        if (requestId !== settingsRequestId) {
            return;
        }

        state.settings = {
            showPrices: data.show_prices !== false,
            currency: normalizeCurrency(data.currency),
            brandName: normalizeBrandName(data.brand_name),
            logoUrl: typeof data.logo_url === "string" ? data.logo_url : "",
            showLogo: data.show_logo === true && typeof data.logo_url === "string" && data.logo_url !== "",
            heroPhotoUrl: typeof data.hero_photo_url === "string" ? data.hero_photo_url : "",
            heroCopy: data.hero_copy && typeof data.hero_copy === "object"
                ? normalizeHeroCopy(data.hero_copy)
                : null,
            steps: normalizeSteps(data.steps),
            stepsCopy: normalizeStepsCopy(data.steps_copy),
            contacts: normalizeContacts(data.contacts)
        };
    } catch (error) {
        // Настройки недоступны: сохраняем безопасные значения по умолчанию.
    } finally {
        if (requestId === settingsRequestId) {
            updatePublicCopy({ preserveScroll });
        }
    }
}

function updateBrandLogo() {
    const mark = document.querySelector("[data-brand-mark]");
    if (!mark) {
        return;
    }

    const image = mark.querySelector("[data-brand-logo]");
    if (!image) {
        return;
    }

    if (!image.dataset.fallbackBound) {
        image.dataset.fallbackBound = "true";
        image.addEventListener("error", () => {
            image.hidden = true;
            image.removeAttribute("src");
            mark.hidden = true;
        });
    }

    const logoUrl = state.settings.showLogo ? state.settings.logoUrl : "";
    if (!logoUrl) {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
        return;
    }

    if (image.getAttribute("src") !== logoUrl) {
        image.src = logoUrl;
    }
    image.hidden = false;
    mark.hidden = false;
}

function updateHeroPhoto() {
    const art = document.querySelector("[data-hero-art]");
    const photo = document.querySelector("[data-hero-photo]");
    const fallback = document.querySelector("[data-hero-default]");
    if (!art || !photo || !fallback) {
        return;
    }

    if (!photo.dataset.fallbackBound) {
        photo.dataset.fallbackBound = "true";
        photo.addEventListener("error", () => {
            photo.hidden = true;
            photo.removeAttribute("src");
            fallback.toggleAttribute("hidden", false);
            art.classList.remove("has-photo");
        });
    }

    const photoUrl = typeof state.settings.heroPhotoUrl === "string"
        ? state.settings.heroPhotoUrl
        : "";
    if (!photoUrl) {
        photo.hidden = true;
        photo.removeAttribute("src");
        fallback.toggleAttribute("hidden", false);
        art.classList.remove("has-photo");
        return;
    }

    if (photo.getAttribute("src") !== photoUrl) {
        photo.src = photoUrl;
    }
    photo.hidden = false;
    fallback.toggleAttribute("hidden", true);
    art.classList.add("has-photo");
}

function updateHeroCopy() {
    const copy = state.settings.heroCopy;
    if (!copy) {
        return;
    }

    const eyebrow = document.querySelector("[data-hero-eyebrow]");
    if (eyebrow) {
        eyebrow.textContent = copy.eyebrow;
        eyebrow.hidden = !copy.eyebrow;
    }

    const title = document.querySelector("[data-hero-title]");
    if (title) {
        const main = Array.from(title.childNodes).find(
            (node) => node.nodeType === Node.TEXT_NODE && node.nodeValue.trim() !== ""
        );
        const accent = title.querySelector("em");
        const lineBreak = title.querySelector("br");
        const hasTitle = Boolean(copy.title);
        const hasAccent = Boolean(copy.titleAccent);

        if (main) {
            main.nodeValue = hasTitle ? copy.title : "";
        }
        if (accent) {
            accent.textContent = hasAccent ? copy.titleAccent : "";
            accent.hidden = !hasAccent;
        }
        // Do not leave a dangling line break when only one title line remains.
        if (lineBreak) {
            lineBreak.hidden = !(hasTitle && hasAccent);
        }
        title.hidden = !hasTitle && !hasAccent;
    }

    const lead = document.querySelector("[data-hero-lead]");
    if (lead) {
        lead.textContent = copy.lead;
        lead.hidden = !copy.lead;
    }

    const pointValues = [copy.point1, copy.point2, copy.point3];
    let visiblePoints = 0;
    document.querySelectorAll("[data-hero-point]").forEach((element, index) => {
        const value = pointValues[index] || "";
        element.textContent = value;
        element.hidden = !value;
        if (value) {
            visiblePoints += 1;
        }
    });
    const pointsList = document.querySelector(".hero-points");
    if (pointsList) {
        pointsList.hidden = visiblePoints === 0;
    }

    const badgeLabel = document.querySelector("[data-hero-badge-label]");
    if (badgeLabel) {
        badgeLabel.textContent = copy.badgeLabel;
        badgeLabel.hidden = !copy.badgeLabel;
    }

    const badgeText = document.querySelector("[data-hero-badge-text]");
    if (badgeText) {
        badgeText.textContent = copy.badgeText;
        badgeText.hidden = !copy.badgeText;
    }

    const badge = document.querySelector(".hero-badge");
    if (badge) {
        badge.hidden = !copy.badgeLabel && !copy.badgeText;
    }
}

function renderSteps() {
    const container = document.querySelector("[data-steps-list]");
    if (!container) {
        return;
    }

    const steps = normalizeSteps(state.settings.steps);
    if (steps.length === 0) {
        return;
    }

    container.dataset.stepCount = String(steps.length);
    container.innerHTML = steps.map((step, index) => {
        const number = String(index + 1).padStart(2, "0");
        const title = step.title
            ? `<h3>${escapeHtml(step.title)}</h3>`
            : "";
        const description = step.description
            ? `<p>${escapeHtml(step.description)}</p>`
            : "";
        return `
            <article class="step">
                <span class="step-number">${number}</span>
                ${title}
                ${description}
            </article>
        `;
    }).join("");
}

function updateStepsCopy() {
    const copy = state.settings.stepsCopy;
    if (!copy) {
        return;
    }

    const head = document.querySelector("#how-it-works .section-head");
    const eyebrow = document.querySelector("#how-it-works .section-head .eyebrow");
    const title = document.querySelector("#how-it-works .section-head h2");

    if (eyebrow) {
        eyebrow.textContent = copy.eyebrow;
        eyebrow.hidden = !copy.eyebrow;
    }

    if (title) {
        title.textContent = copy.title;
        title.hidden = !copy.title;
    }

    if (head) {
        head.hidden = !copy.eyebrow && !copy.title;
    }
}

function applyStaticCopy() {
    document.title = staticText("pageTitle");
    const pageDescription = document.querySelector('meta[name="description"]');
    if (pageDescription) {
        pageDescription.setAttribute("content", staticText("pageDescription"));
    }

    const navLabels = [
        ["#menu", staticText("navMenu")],
        ["/gallery", staticText("navGallery")],
        ["#contacts", staticText("navContacts")],
        ["/coverage", staticText("navCoverage")],
        ["#how-it-works", staticText("navHowItWorks")]
    ];

    for (const [href, label] of navLabels) {
        document.querySelectorAll(
            `.site-nav a[href="${href}"], .mobile-nav-list a[href="${href}"]`
        ).forEach((link) => {
            link.textContent = label;
        });
    }

    document.querySelectorAll(
        ".site-nav [data-open-cart] .nav-cart-label, .mobile-nav [data-open-cart] .nav-cart-label"
    ).forEach((label) => {
        label.textContent = staticText("navCart");
    });

    const cartEyebrow = document.querySelector("#cart-drawer .cart-head .eyebrow");
    if (cartEyebrow) {
        cartEyebrow.textContent = staticText("cartEyebrow");
    }

    const cartTitle = document.querySelector("#cart-title");
    if (cartTitle) {
        cartTitle.textContent = staticText("cartTitle");
    }

    const floatingCartTitle = document.querySelector(".floating-cart-title");
    if (floatingCartTitle) {
        floatingCartTitle.textContent = staticText("cartTitle");
    }

    menuChoiceButtons.forEach((button) => {
        button.textContent = menuLabel(button.dataset.menuChoice);
    });

    renderMenuHeading();

    // Before a menu is chosen the placeholder is the only content in this
    // section, so a language switch has to refresh it in place.
    if (!state.activeMenu) {
        renderMenuPlaceholder();
    }

    const menuEyebrow = document.querySelector("#menu .section-head .eyebrow");
    if (menuEyebrow) {
        menuEyebrow.textContent = staticText("menuEyebrow");
    }

    if (menuSwitch) {
        menuSwitch.textContent = staticText("menuSwitch");
    }

    // Relabel the already rendered details buttons in place, so a language
    // switch updates both the collapsed and the expanded card immediately,
    // even before the localized menu data finishes reloading.
    document.querySelectorAll('.dish-details-button[data-action="details"]').forEach((button) => {
        const expanded = button.getAttribute("aria-expanded") === "true";
        button.textContent = staticText(expanded ? "dishCollapse" : "dishDetails");
    });

    document.querySelectorAll("[data-dish-add-label]").forEach((element) => {
        element.textContent = staticText("dishAdd");
    });

    // The recipe heading is static interface copy, not dish content. Update it
    // in place so it follows the language switch immediately.
    document.querySelectorAll("[data-dish-recipe-label]").forEach((element) => {
        element.textContent = staticText("dishRecipe");
    });

    // Dish cards without ingredients use a static fallback inside the card.
    // Refresh it in place too, so it switches immediately like the heading.
    document.querySelectorAll("[data-dish-recipe-empty]").forEach((element) => {
        element.textContent = staticText("dishRecipeEmpty");
    });

    // Prices without a value use a longer static label instead of a number.
    // Refresh it in place so the rendered cards follow the language switch
    // immediately, without waiting for the localized menu data.
    document.querySelectorAll(".dish-price-unknown").forEach((element) => {
        element.textContent = staticText("priceOnRequest");
    });

    // The section heading is editable. The static labels are the fallback
    // until /api/settings returns the administrator copy, and the last
    // localized value stays in place during a language switch until the fresh
    // response arrives.
    if (!state.settings.stepsCopy) {
        const howHead = document.querySelector("#how-it-works .section-head");
        if (howHead) {
            howHead.hidden = false;
        }

        const howEyebrow = document.querySelector("#how-it-works .section-head .eyebrow");
        if (howEyebrow) {
            howEyebrow.textContent = staticText("howEyebrow");
            howEyebrow.hidden = false;
        }

        const howTitle = document.querySelector("#how-it-works .section-head h2");
        if (howTitle) {
            howTitle.textContent = staticText("howTitle");
            howTitle.hidden = false;
        }
    }

    // Before the settings request finishes, the three built-in cards in the
    // markup are translated in place. Once /api/settings returns steps, that
    // list owns the copy and renderSteps() updates it after each language
    // switch.
    if (!state.settings.steps || state.settings.steps.length === 0) {
        const steps = document.querySelectorAll("#how-it-works .step");
        const stepTitles = [
            staticText("stepChooseTitle"),
            staticText("stepOrderTitle"),
            staticText("stepResultTitle")
        ];
        steps.forEach((step, index) => {
            const title = step.querySelector("h3");
            if (title && stepTitles[index]) {
                title.textContent = stepTitles[index];
            }
        });

        const chooseStepText = steps[0]?.querySelector("p");
        if (chooseStepText) {
            chooseStepText.textContent = staticText("stepChooseText");
        }

        const pricesVisible = showPrices();
        const orderStepText = steps[1]?.querySelector("p");
        if (orderStepText) {
            orderStepText.textContent = staticText(
                pricesVisible ? "stepOrderTextPrices" : "stepOrderTextNoPrices"
            );
        }

        const resultStepText = steps[2]?.querySelector("p");
        if (resultStepText) {
            resultStepText.textContent = staticText(
                pricesVisible ? "stepResultTextPrices" : "stepResultTextNoPrices"
            );
        }
    }

    const contactsEyebrow = document.querySelector("#contacts .section-head .eyebrow");
    if (contactsEyebrow) {
        contactsEyebrow.textContent = staticText("contactsEyebrow");
    }

    const contactsTitle = document.querySelector("#contacts .section-head h2");
    if (contactsTitle) {
        contactsTitle.textContent = staticText("contactsTitle");
    }

    if (contactsNote) {
        contactsNote.textContent = staticText("contactsNote");
    }

    const footerTagline = document.querySelector(".footer-brand p");
    if (footerTagline) {
        footerTagline.textContent = staticText("footerTagline");
    }

    const footerOrders = document.querySelector(".footer-meta p");
    if (footerOrders) {
        footerOrders.textContent = staticText("footerOrders");
    }

    const footerMenu = document.querySelector(".footer-meta a[href=\"#menu\"]");
    if (footerMenu) {
        footerMenu.textContent = staticText("footerMenu");
    }

    // An open cart keeps its labels in sync when the language changes, without
    // touching the stored cart contents.
    if (state.isCartOpen) {
        renderCartDrawer();
    }

    applyCustomDishCopy();

    // Same for an open checkout modal. Only static copy changes; the draft
    // values in the fields are left as the visitor typed them.
    applyCheckoutCopy();

    // Static labels that live in the HTML are marked with data attributes so
    // both pages use the same small localization path.
    document.querySelectorAll("[data-i18n]").forEach((element) => {
        element.textContent = staticText(element.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-aria-label]").forEach((element) => {
        element.setAttribute("aria-label", staticText(element.dataset.i18nAriaLabel));
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((element) => {
        element.placeholder = staticText(element.dataset.i18nPlaceholder);
    });

    if (mobileNavToggle) {
        mobileNavToggle.setAttribute(
            "aria-label",
            staticText(isMobileNavOpen() ? "navClose" : "navOpen")
        );
    }
}

function updatePublicCopy({ preserveScroll = false } = {}) {
    const brandName = state.settings.brandName;
    document.querySelectorAll("[data-brand-name]").forEach((element) => {
        element.textContent = brandName;
        element.title = brandName;
    });
    const brandLink = document.querySelector("[data-brand-link]");
    if (brandLink) {
        brandLink.setAttribute("aria-label", `${brandName} — ${staticText("backHome")}`);
    }

    updateBrandLogo();
    updateHeroPhoto();
    updateHeroCopy();
    updateStepsCopy();
    renderSteps();

    const pricesVisible = showPrices();

    const menuNote = document.querySelector("#menu-note");
    if (menuNote) {
        menuNote.textContent = staticText(
            pricesVisible ? "menuNotePrices" : "menuNoteNoPrices"
        );
    }

    const checkoutHint = document.querySelector("#checkout-hint");
    if (checkoutHint) {
        checkoutHint.textContent = staticText(
            pricesVisible ? "checkoutHintPrices" : "checkoutHintNoPrices"
        );
    }

    renderContacts();

    // A language switch only refreshes the copy. Re-applying the current hash
    // here would scroll the visitor away from the position they were reading.
    if (!preserveScroll) {
        scheduleHashScroll();
    }
}

function renderContacts() {
    if (!contactsList) {
        return;
    }

    const contacts = state.settings.contacts;
    contactsList.setAttribute("aria-busy", "false");

    if (contacts.length === 0) {
        contactsList.classList.remove("has-qr");
        contactsList.innerHTML = `<p class="contacts-empty">${escapeHtml(staticText("contactsEmpty"))}</p>`;
        if (contactsNote) {
            contactsNote.hidden = true;
        }
        return;
    }

    if (contactsNote) {
        contactsNote.hidden = false;
    }

    const rendered = contacts.map((contact, index) => ({
        contact,
        index,
        qr: contact.showQr ? contactQrMarkup(contact.value) : ""
    }));

    contactsList.classList.toggle("has-qr", rendered.some((item) => item.qr !== ""));

    contactsList.innerHTML = rendered.map(({ contact, index, qr }) => {
        const copyMarkup = `
            <span class="contact-name">${escapeHtml(contact.name)}</span>
            <span class="contact-value">${escapeHtml(contact.value)}</span>
            <span class="contact-copy" aria-hidden="true">${escapeHtml(staticText("contactCopy"))}</span>
        `;

        // Contacts without a QR keep exactly the previous markup and look.
        if (qr === "") {
            return `
                <button
                    class="contact-card"
                    type="button"
                    data-contact-index="${index}"
                    aria-label="${escapeHtml(textWith("contactCopyAria", { name: contact.name }))}"
                >
                    ${copyMarkup}
                </button>
            `;
        }

        return `
            <button
                class="contact-card has-qr"
                type="button"
                data-contact-index="${index}"
                aria-label="${escapeHtml(textWith("contactCopyAria", { name: contact.name }))}"
            >
                <span class="contact-main">${copyMarkup}</span>
                ${qr}
            </button>
        `;
    }).join("");
}

// contactQrMarkup draws the QR locally as a scalable SVG. The encoded payload
// is always the same contact value that the copy button writes to clipboard.
function contactQrMarkup(value) {
    if (typeof qrcode !== "function") {
        return "";
    }

    try {
        if (qrcode.stringToBytesFuncs && qrcode.stringToBytesFuncs["UTF-8"]) {
            qrcode.stringToBytes = qrcode.stringToBytesFuncs["UTF-8"];
        }

        const qr = qrcode(0, "M");
        qr.addData(value);
        qr.make();

        const count = qr.getModuleCount();
        const margin = 4;
        const size = count + margin * 2;
        let path = "";

        for (let row = 0; row < count; row += 1) {
            let runStart = -1;
            for (let col = 0; col <= count; col += 1) {
                const dark = col < count && qr.isDark(row, col);
                if (dark && runStart < 0) {
                    runStart = col;
                } else if (!dark && runStart >= 0) {
                    const runLength = col - runStart;
                    path += `M${runStart + margin} ${row + margin}h${runLength}v1h-${runLength}z`;
                    runStart = -1;
                }
            }
        }

        return `
            <span class="contact-qr" aria-hidden="true">
                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}" shape-rendering="crispEdges" focusable="false">
                    <rect width="${size}" height="${size}" fill="#ffffff"></rect>
                    <path d="${path}" fill="#000000"></path>
                </svg>
            </span>
        `;
    } catch (error) {
        // A value too long for a QR code simply leaves the contact without one.
        return "";
    }
}

// copyContactValue never navigates: a contact value is always copied, so
// links and phone numbers cannot open other applications by accident.
async function copyContactValue(value) {
    const copied = await writeClipboard(value);
    if (copied) {
        toast(staticText("copied"), "success");
    } else {
        toast(staticText("copyFailed"), "error");
    }
}

async function writeClipboard(text) {
    if (navigator.clipboard && window.isSecureContext) {
        try {
            await navigator.clipboard.writeText(text);
            return true;
        } catch (error) {
            // Permission may be denied; the legacy path below can still work.
        }
    }

    const textarea = document.createElement("textarea");
    try {
        textarea.value = text;
        textarea.setAttribute("readonly", "");
        textarea.style.position = "fixed";
        textarea.style.top = "-1000px";
        textarea.style.opacity = "0";
        document.body.appendChild(textarea);
        textarea.select();
        textarea.setSelectionRange(0, textarea.value.length);
        return document.execCommand("copy");
    } catch (error) {
        return false;
    } finally {
        textarea.remove();
    }
}

function formatQuantity(value) {
    return (Number(value) || 0).toLocaleString(
        currentLanguage === "es" ? "es-AR" : "ru-RU",
        { maximumFractionDigits: 3 }
    );
}

function unitLabel(unit) {
    const labels = {
        g: staticText("unitG"),
        ml: staticText("unitMl"),
        pcs: staticText("unitPcs")
    };
    return labels[unit] || unit;
}

function plural(count, one, few, many) {
    const mod10 = count % 10;
    const mod100 = count % 100;

    if (mod10 === 1 && mod100 !== 11) {
        return one;
    }
    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) {
        return few;
    }
    return many;
}

// Keeps the portion count dynamic while translating only the noun. Spanish
// uses the same form for every count except 1, so the Russian three-form
// helper is only needed for RU.
function portionCountLabel(count) {
    const noun = currentLanguage === "es"
        ? staticText(count === 1 ? "portionOne" : "portionMany")
        : plural(count, staticText("portionOne"), staticText("portionFew"), staticText("portionMany"));

    return `${count} ${noun}`;
}

// Keeps the dish count dynamic while translating only the surrounding text.
// Spanish uses the same form for every count except 1, so it needs no
// three-form Russian plural helper.
function menuDishCountLabel(count, category, query = "") {
    if (currentLanguage === "es") {
        const noun = count === 1 ? "plato" : "platos";
        const suffix = category ? ` en la categoría «${category.name}»` : "";

        return query
            ? `${count} ${noun} para «${query}»${suffix}`
            : `${count} ${noun}${suffix || " en el menú"}`;
    }

    const noun = plural(count, "блюдо", "блюда", "блюд");
    const suffix = category ? ` в категории «${category.name}»` : "";

    return query
        ? `${count} ${noun} по запросу «${query}»${suffix}`
        : `${count} ${noun}${suffix || " в меню"}`;
}

function toast(message, type = "info") {
    const element = document.createElement("div");
    element.className = `toast toast-${type}`;
    element.textContent = message;
    toastStack.appendChild(element);

    window.setTimeout(() => {
        element.style.opacity = "0";
        element.style.transform = "translateY(6px)";
        window.setTimeout(() => element.remove(), 220);
    }, 3200);
}

function loadCart() {
    return cartCore.readCart();
}

function saveCart() {
    state.cart = cartCore.normalizeCart(state.cart);
    cartCore.writeCart(state.cart);
}

function normalizeCustomDishes(value) {
    let parsed = value;

    if (typeof value === "string") {
        try {
            parsed = JSON.parse(value || "[]");
        } catch (error) {
            return [];
        }
    }

    if (!Array.isArray(parsed)) {
        return [];
    }

    const dishes = [];

    parsed.slice(0, CUSTOM_DISH_MAX_COUNT).forEach((item, index) => {
        const name = typeof item?.name === "string" ? item.name.trim() : "";
        const description = typeof item?.description === "string"
            ? item.description.trim()
            : "";
        const quantity = Number(item?.quantity);
        const ingredients = Array.isArray(item?.ingredients)
            ? item.ingredients.slice(0, CUSTOM_DISH_MAX_INGREDIENTS).map((ingredient) => {
                const ingredientName = typeof ingredient?.name === "string"
                    ? ingredient.name.trim()
                    : "";
                const quantityText = typeof ingredient?.quantityText === "string"
                    ? ingredient.quantityText.trim()
                    : (typeof ingredient?.quantity_text === "string" ? ingredient.quantity_text.trim() : "");
                const ingredientId = Number(ingredient?.ingredientId ?? ingredient?.ingredient_id);
                return ingredientName && quantityText
                    ? {
                        ingredientId: Number.isInteger(ingredientId) && ingredientId > 0 ? ingredientId : 0,
                        name: ingredientName,
                        quantityText
                    }
                    : null;
            }).filter(Boolean)
            : [];

        if (!name || !Number.isInteger(quantity) || quantity <= 0 || ingredients.length === 0) {
            return;
        }

        const id = typeof item?.id === "string" && item.id !== ""
            ? item.id
            : `custom-${Date.now()}-${index}`;

        dishes.push({
            id,
            name,
            description,
            quantity,
            ingredients
        });
    });

    return dishes;
}

function loadCustomDishes() {
    try {
        return normalizeCustomDishes(localStorage.getItem(CUSTOM_DISHES_STORAGE_KEY));
    } catch (error) {
        return [];
    }
}

function saveCustomDishes() {
    state.customDishes = normalizeCustomDishes(state.customDishes);
    try {
        localStorage.setItem(CUSTOM_DISHES_STORAGE_KEY, JSON.stringify(state.customDishes));
    } catch (error) {
        // Private mode or a full storage quota: the in-memory list still works.
    }
}

function customDishPortionCount() {
    return state.customDishes.reduce((sum, dish) => sum + dish.quantity, 0);
}

function customDishById(id) {
    return state.customDishes.find((dish) => dish.id === id) || null;
}

function changeCustomDishQuantity(id, delta) {
    const dish = customDishById(id);
    if (!dish) {
        return;
    }

    const next = dish.quantity + delta;
    if (next <= 0) {
        removeCustomDish(id, { notify: false });
        return;
    }
    if (next > CUSTOM_DISH_MAX_QUANTITY) {
        return;
    }

    dish.quantity = next;
    saveCustomDishes();
    updateCartUI();
}

function removeCustomDish(id, { notify = true } = {}) {
    const before = state.customDishes.length;
    state.customDishes = state.customDishes.filter((dish) => dish.id !== id);
    if (state.customDishes.length === before) {
        return;
    }

    saveCustomDishes();
    updateCartUI();
    if (notify) {
        toast(staticText("customDishRemoved"), "info");
    }
}

function getDish(dishId) {
    return state.dishIndex.get(dishId) || null;
}

function cartQuantityFor(dishId) {
    const item = state.cart.find((entry) => entry.dishId === dishId);
    return item ? item.quantity : 0;
}

function getCartDetails() {
    return cartCore.cartDetails(state.cart, getDish);
}

function reconcileCart() {
    if (!state.menuLoaded) {
        return;
    }

    const availableIds = new Set(state.dishIndex.keys());
    const before = state.cart.length;

    state.cart = state.cart.filter((item) => availableIds.has(item.dishId));

    if (state.cart.length !== before) {
        saveCart();
        toast(staticText("cartDishUnavailable"), "error");
    }
}

function updateCartUI() {
    const details = getCartDetails();
    const customPortions = customDishPortionCount();
    const normalLineCount = state.menuLoaded ? details.items.length : state.cart.length;
    const lineCount = normalLineCount + state.customDishes.length;
    const normalQuantity = state.menuLoaded
        ? details.totalQuantity
        : state.cart.reduce((sum, item) => sum + item.quantity, 0);
    const totalQuantity = normalQuantity + customPortions;

    cartCounters.forEach((counter) => {
        counter.textContent = String(totalQuantity);
    });

    if (lineCount === 0) {
        floatingCart.hidden = true;
        document.body.classList.remove("has-floating-cart");
    } else {
        floatingCart.hidden = false;
        document.body.classList.add("has-floating-cart");

        const summaryParts = [];
        if (normalQuantity > 0) {
            summaryParts.push(portionCountLabel(normalQuantity));
        }
        if (customPortions > 0) {
            summaryParts.push(textWith("customDishSummary", {
                count: portionCountLabel(customPortions)
            }));
        }

        const pricePart = showPrices() && normalLineCount > 0
            ? ` · ${state.menuLoaded ? formatPrice(details.total) : "—"}`
            : "";
        floatingCartSummary.textContent = `${summaryParts.join(" · ")}${pricePart}`;
    }

    if (state.isCartOpen) {
        renderCartDrawer();
    }
    if (state.isCheckoutOpen) {
        renderCheckoutSummary();
    }

    syncDishCardControls();
}

function getCartBumpOffset() {
    const translate = getComputedStyle(floatingCart).translate;
    if (!translate || translate === "none") {
        return 0;
    }

    return Number.parseFloat(translate.split(" ")[1]) || 0;
}

function bumpFloatingCart() {
    if (floatingCart.hidden || reducedMotionQuery.matches || !floatingCart.animate) {
        return;
    }

    const startY = cartBumpAnimation ? getCartBumpOffset() : 0;

    if (cartBumpAnimation) {
        cartBumpAnimation.cancel();
    }

    const animation = floatingCart.animate(
        [
            { translate: `0 ${startY}px`, offset: 0, easing: "ease" },
            { translate: "0 -4px", offset: 0.4, easing: "ease" },
            { translate: "0 0px", offset: 0.7, easing: "ease" },
            { translate: "0 0px", offset: 1 }
        ],
        {
            duration: 320
        }
    );

    cartBumpAnimation = animation;

    animation.onfinish = () => {
        if (cartBumpAnimation === animation) {
            cartBumpAnimation = null;
        }
    };
}

function addToCart(dishId) {
    const dish = getDish(dishId);
    if (!dish) {
        return;
    }

    const item = state.cart.find((entry) => entry.dishId === dishId);

    if (item) {
        item.quantity += 1;
    } else {
        state.cart.push({ dishId, quantity: 1 });
    }

    saveCart();
    updateCartUI();
    bumpFloatingCart();
}

function changeQuantity(dishId, delta) {
    const item = state.cart.find((entry) => entry.dishId === dishId);
    if (!item) {
        return;
    }

    item.quantity += delta;

    if (item.quantity <= 0) {
        state.cart = state.cart.filter((entry) => entry.dishId !== dishId);
    }

    saveCart();
    updateCartUI();
}

function removeFromCart(dishId) {
    state.cart = state.cart.filter((entry) => entry.dishId !== dishId);
    saveCart();
    updateCartUI();
    toast(staticText("cartDishRemoved"), "info");
}

function customIngredientRowHtml(ingredient = {}) {
    const ingredientId = Number(ingredient.ingredientId) > 0 ? Number(ingredient.ingredientId) : 0;
    const name = typeof ingredient.name === "string" ? ingredient.name : "";
    const quantityText = typeof ingredient.quantityText === "string" ? ingredient.quantityText : "";
    const suggestionsId = `custom-dish-ingredient-suggestions-${++customIngredientRowSeq}`;

    return `
        <div class="custom-ingredient-row" data-custom-ingredient-row data-ingredient-id="${ingredientId}">
            <div class="custom-ingredient-field custom-ingredient-name-field">
                <span class="custom-ingredient-label" data-custom-ingredient-name-label>${escapeHtml(staticText("customDishIngredientNameLabel"))}</span>
                <input
                    class="custom-ingredient-name"
                    type="text"
                    autocomplete="off"
                    spellcheck="false"
                    maxlength="${CUSTOM_DISH_INGREDIENT_NAME_MAX_LENGTH}"
                    value="${escapeHtml(name)}"
                    placeholder="${escapeHtml(staticText("customDishIngredientNamePlaceholder"))}"
                    aria-label="${escapeHtml(staticText("customDishIngredientNameLabel"))}"
                    role="combobox"
                    aria-autocomplete="list"
                    aria-expanded="false"
                    aria-controls="${suggestionsId}"
                    data-custom-ingredient-name
                >
                <div
                    class="custom-ingredient-suggestions"
                    id="${suggestionsId}"
                    role="listbox"
                    aria-label="${escapeHtml(staticText("customDishIngredientNameLabel"))}"
                    data-custom-ingredient-suggestions
                    hidden
                ></div>
            </div>
            <div class="custom-ingredient-field custom-ingredient-quantity-field">
                <span class="custom-ingredient-label" data-custom-ingredient-quantity-label>${escapeHtml(staticText("customDishIngredientQuantityLabel"))}</span>
                <input
                    class="custom-ingredient-quantity"
                    type="text"
                    autocomplete="off"
                    maxlength="${CUSTOM_DISH_INGREDIENT_QUANTITY_MAX_LENGTH}"
                    value="${escapeHtml(quantityText)}"
                    placeholder="${escapeHtml(staticText("customDishIngredientQuantityPlaceholder"))}"
                    aria-label="${escapeHtml(staticText("customDishIngredientQuantityLabel"))}"
                    data-custom-ingredient-quantity
                >
            </div>
            <button
                class="custom-ingredient-remove"
                type="button"
                data-custom-ingredient-remove
                aria-label="${escapeHtml(staticText("customDishRemoveIngredient"))}"
            >×</button>
        </div>
    `;
}

function syncCustomIngredientSelection(row) {
    if (!row) {
        return;
    }

    const input = row.querySelector("[data-custom-ingredient-name]");
    if (!input) {
        return;
    }

    const ingredient = state.ingredientIndex.get(normalizeSearchText(input.value));
    row.dataset.ingredientId = ingredient ? String(ingredient.id) : "0";
}

function hideIngredientSuggestions(row) {
    if (!row) {
        return;
    }

    const input = row.querySelector("[data-custom-ingredient-name]");
    const list = row.querySelector("[data-custom-ingredient-suggestions]");
    if (!input || !list) {
        return;
    }

    list.hidden = true;
    list.innerHTML = "";
    input.setAttribute("aria-expanded", "false");
    input.removeAttribute("aria-activedescendant");
    row.dataset.activeSuggestion = "-1";
}

function ingredientSuggestionsFor(query) {
    const tokens = normalizeSearchText(query).split(/\s+/).filter(Boolean);
    const seen = new Set();
    const matches = [];

    for (const ingredient of state.ingredients) {
        const name = typeof ingredient?.name === "string" ? ingredient.name.trim() : "";
        const key = normalizeSearchText(name);
        if (!key || seen.has(key)) {
            continue;
        }

        const searchText = key;
        if (!tokens.every((token) => searchText.includes(token))) {
            continue;
        }

        seen.add(key);
        matches.push(ingredient);
    }

    if (tokens.length === 0) {
        return matches;
    }

    const queryText = tokens.join(" ");
    return matches.sort((left, right) => {
        const leftName = normalizeSearchText(left.name);
        const rightName = normalizeSearchText(right.name);
        const leftStarts = leftName.startsWith(queryText) ? 0 : 1;
        const rightStarts = rightName.startsWith(queryText) ? 0 : 1;
        return leftStarts - rightStarts || leftName.localeCompare(rightName, currentLanguage);
    });
}

function renderIngredientSuggestions(row) {
    if (!row) {
        return;
    }

    const input = row.querySelector("[data-custom-ingredient-name]");
    const list = row.querySelector("[data-custom-ingredient-suggestions]");
    if (!input || !list) {
        return;
    }

    if (state.ingredients.length === 0) {
        hideIngredientSuggestions(row);
        return;
    }

    const matches = ingredientSuggestionsFor(input.value);
    row.dataset.activeSuggestion = "-1";
    input.setAttribute("aria-expanded", "true");
    input.removeAttribute("aria-activedescendant");

    if (matches.length === 0) {
        list.innerHTML = `
            <p class="custom-ingredient-suggestion-empty">${escapeHtml(staticText("customDishIngredientNoResults"))}</p>
        `;
        list.hidden = false;
        return;
    }

    list.innerHTML = matches.map((ingredient, index) => {
        const optionId = `${list.id}-option-${index}`;
        const unit = unitLabel(ingredient.unit);
        return `
            <button
                class="custom-ingredient-suggestion"
                type="button"
                id="${optionId}"
                role="option"
                aria-selected="false"
                data-custom-ingredient-option
                data-ingredient-id="${escapeHtml(ingredient.id)}"
                data-suggestion-index="${index}"
            >
                <span class="custom-ingredient-suggestion-name">${escapeHtml(ingredient.name)}</span>
                ${unit ? `<span class="custom-ingredient-suggestion-unit">${escapeHtml(unit)}</span>` : ""}
            </button>
        `;
    }).join("");
    list.hidden = false;
}

function setActiveIngredientSuggestion(row, index) {
    if (!row) {
        return;
    }

    const input = row.querySelector("[data-custom-ingredient-name]");
    const list = row.querySelector("[data-custom-ingredient-suggestions]");
    if (!input || !list) {
        return;
    }

    const options = Array.from(list.querySelectorAll("[data-custom-ingredient-option]"));
    if (options.length === 0) {
        return;
    }

    const nextIndex = Math.max(0, Math.min(index, options.length - 1));
    options.forEach((option, optionIndex) => {
        const active = optionIndex === nextIndex;
        option.classList.toggle("is-active", active);
        option.setAttribute("aria-selected", String(active));
    });

    const activeOption = options[nextIndex];
    row.dataset.activeSuggestion = String(nextIndex);
    input.setAttribute("aria-activedescendant", activeOption.id);
    activeOption.scrollIntoView({ block: "nearest" });
}

function moveIngredientSuggestion(row, delta) {
    if (!row) {
        return;
    }

    const list = row.querySelector("[data-custom-ingredient-suggestions]");
    if (!list) {
        return;
    }

    if (list.hidden) {
        renderIngredientSuggestions(row);
    }

    const options = Array.from(list.querySelectorAll("[data-custom-ingredient-option]"));
    if (options.length === 0) {
        return;
    }

    const current = Number(row.dataset.activeSuggestion || "-1");
    const start = current < 0
        ? (delta > 0 ? -1 : 0)
        : current;
    setActiveIngredientSuggestion(row, start + delta);
}

function selectIngredientSuggestion(row, option) {
    if (!row || !option) {
        return;
    }

    const input = row.querySelector("[data-custom-ingredient-name]");
    if (!input) {
        return;
    }

    const ingredientId = Number(option.dataset.ingredientId);
    const ingredient = state.ingredients.find((item) => Number(item.id) === ingredientId);
    if (!ingredient) {
        return;
    }

    input.value = ingredient.name;
    row.dataset.ingredientId = String(ingredient.id);
    hideIngredientSuggestions(row);
    input.focus({ preventScroll: true });
}

function resetCustomDishForm() {
    state.editingCustomDishId = null;
    if (customDishName) {
        customDishName.value = "";
    }
    if (customDishDescription) {
        customDishDescription.value = "";
    }
    if (customDishQuantity) {
        customDishQuantity.value = "1";
    }
    if (customDishIngredients) {
        customDishIngredients.innerHTML = customIngredientRowHtml();
    }
    updateCustomDishModeCopy();
    clearCustomDishError();
}

function updateCustomDishModeCopy() {
    const editing = state.editingCustomDishId !== null;
    if (customDishTitle) {
        customDishTitle.textContent = staticText(editing ? "customDishEditTitle" : "customDishPanelTitle");
    }
    if (customDishSubmit) {
        customDishSubmit.textContent = staticText(editing ? "customDishSave" : "customDishSubmit");
    }
}

function clearCustomDishError() {
    if (!customDishError) {
        return;
    }
    customDishError.hidden = true;
    customDishError.textContent = "";
    delete customDishError.dataset.textKey;
}

function setCustomDishError(textKey, field = null) {
    if (customDishError) {
        customDishError.hidden = false;
        customDishError.dataset.textKey = textKey;
        customDishError.textContent = staticText(textKey);
    }
    if (field) {
        field.focus({ preventScroll: false });
    }
}

function openCustomDishPanel(dishId = null) {
    if (!customDishPanel || !menuCustomAdd) {
        return;
    }

    const dish = dishId ? customDishById(dishId) : null;

    if (!dish && state.customDishes.length >= CUSTOM_DISH_MAX_COUNT) {
        toast(staticText("customDishErrorLimit"), "error");
        return;
    }

    if (dish) {
        state.editingCustomDishId = dish.id;
        if (customDishName) {
            customDishName.value = dish.name;
        }
        if (customDishDescription) {
            customDishDescription.value = dish.description;
        }
        if (customDishQuantity) {
            customDishQuantity.value = String(dish.quantity);
        }
        if (customDishIngredients) {
            customDishIngredients.innerHTML = (dish.ingredients.length > 0
                ? dish.ingredients
                : [{}]).map(customIngredientRowHtml).join("");
        }
        updateCustomDishModeCopy();
        clearCustomDishError();
    } else {
        resetCustomDishForm();
        if (customDishIngredients && customDishIngredients.children.length === 0) {
            customDishIngredients.innerHTML = customIngredientRowHtml();
        }
    }

    state.isCustomDishOpen = true;
    customDishPanel.hidden = false;
    menuCustomAdd.setAttribute("aria-expanded", "true");

    if (!state.ingredients.length) {
        loadIngredients();
    }

    if (window.matchMedia("(hover: hover) and (pointer: fine)").matches) {
        customDishName?.focus({ preventScroll: true });
    }
}

function closeCustomDishPanel({ restoreFocus = true } = {}) {
    if (!customDishPanel || !state.isCustomDishOpen) {
        return;
    }

    state.isCustomDishOpen = false;
    customDishPanel.hidden = true;
    menuCustomAdd?.setAttribute("aria-expanded", "false");

    if (restoreFocus) {
        menuCustomAdd?.focus({ preventScroll: true });
    }
}

function applyCustomDishCopy() {
    if (customDishIngredients) {
        customDishIngredients.querySelectorAll("[data-custom-ingredient-row]").forEach((row) => {
            const nameInput = row.querySelector("[data-custom-ingredient-name]");
            const quantityInput = row.querySelector("[data-custom-ingredient-quantity]");
            const removeButton = row.querySelector("[data-custom-ingredient-remove]");
            const nameLabel = row.querySelector("[data-custom-ingredient-name-label]");
            const quantityLabel = row.querySelector("[data-custom-ingredient-quantity-label]");
            const suggestionList = row.querySelector("[data-custom-ingredient-suggestions]");

            if (nameInput) {
                nameInput.placeholder = staticText("customDishIngredientNamePlaceholder");
                nameInput.setAttribute("aria-label", staticText("customDishIngredientNameLabel"));
            }
            if (suggestionList) {
                suggestionList.setAttribute("aria-label", staticText("customDishIngredientNameLabel"));
            }
            if (quantityInput) {
                quantityInput.placeholder = staticText("customDishIngredientQuantityPlaceholder");
                quantityInput.setAttribute("aria-label", staticText("customDishIngredientQuantityLabel"));
            }
            if (removeButton) {
                removeButton.setAttribute("aria-label", staticText("customDishRemoveIngredient"));
            }
            if (nameLabel) {
                nameLabel.textContent = staticText("customDishIngredientNameLabel");
            }
            if (quantityLabel) {
                quantityLabel.textContent = staticText("customDishIngredientQuantityLabel");
            }
        });
    }

    if (customDishError && !customDishError.hidden && customDishError.dataset.textKey) {
        customDishError.textContent = staticText(customDishError.dataset.textKey);
    }

    updateCustomDishModeCopy();
}

function collectCustomDish() {
    const name = customDishName ? customDishName.value.trim() : "";
    const description = customDishDescription ? customDishDescription.value.trim() : "";
    const quantity = customDishQuantity ? Number(customDishQuantity.value) : 0;

    if (!name) {
        setCustomDishError("customDishErrorName", customDishName);
        return null;
    }
    if (Array.from(name).length > CUSTOM_DISH_MAX_NAME_LENGTH) {
        setCustomDishError("customDishErrorText", customDishName);
        return null;
    }
    if (Array.from(description).length > CUSTOM_DISH_MAX_DESCRIPTION_LENGTH) {
        setCustomDishError("customDishErrorText", customDishDescription);
        return null;
    }
    if (!Number.isInteger(quantity) || quantity <= 0 || quantity > CUSTOM_DISH_MAX_QUANTITY) {
        setCustomDishError("customDishErrorQuantity", customDishQuantity);
        return null;
    }

    const rows = customDishIngredients
        ? Array.from(customDishIngredients.querySelectorAll("[data-custom-ingredient-row]"))
        : [];
    const ingredients = [];

    for (const row of rows) {
        const nameInput = row.querySelector("[data-custom-ingredient-name]");
        const quantityInput = row.querySelector("[data-custom-ingredient-quantity]");
        const ingredientName = nameInput ? nameInput.value.trim() : "";
        const quantityText = quantityInput ? quantityInput.value.trim() : "";

        if (ingredientName === "" && quantityText === "") {
            continue;
        }
        if (!ingredientName) {
            setCustomDishError("customDishErrorIngredientName", nameInput);
            return null;
        }
        if (!quantityText) {
            setCustomDishError("customDishErrorIngredientQuantity", quantityInput);
            return null;
        }
        if (Array.from(ingredientName).length > CUSTOM_DISH_INGREDIENT_NAME_MAX_LENGTH ||
            Array.from(quantityText).length > CUSTOM_DISH_INGREDIENT_QUANTITY_MAX_LENGTH) {
            setCustomDishError("customDishErrorText", nameInput);
            return null;
        }

        syncCustomIngredientSelection(row);
        const ingredientId = Number(row.dataset.ingredientId);
        const catalogIngredient = state.ingredientIndex.get(normalizeSearchText(ingredientName));

        ingredients.push({
            ingredientId: Number.isInteger(ingredientId) && ingredientId > 0
                ? ingredientId
                : (catalogIngredient ? Number(catalogIngredient.id) : 0),
            name: ingredientName,
            quantityText
        });
    }

    if (ingredients.length === 0) {
        const firstRow = rows[0] || null;
        setCustomDishError(
            "customDishErrorIngredients",
            firstRow?.querySelector("[data-custom-ingredient-name]")
        );
        return null;
    }
    if (ingredients.length > CUSTOM_DISH_MAX_INGREDIENTS) {
        setCustomDishError("customDishErrorIngredientsLimit");
        return null;
    }

    return {
        id: state.editingCustomDishId
            || `custom-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        name,
        description,
        quantity,
        ingredients
    };
}

function handleCustomDishSubmit(event) {
    event.preventDefault();

    const editingId = state.editingCustomDishId;

    if (editingId === null && state.customDishes.length >= CUSTOM_DISH_MAX_COUNT) {
        setCustomDishError("customDishErrorLimit");
        return;
    }

    const dish = collectCustomDish();
    if (!dish) {
        return;
    }

    if (editingId !== null) {
        const index = state.customDishes.findIndex((item) => item.id === editingId);
        if (index >= 0) {
            state.customDishes[index] = dish;
        } else {
            state.customDishes.push(dish);
        }
    } else {
        state.customDishes.push(dish);
    }

    saveCustomDishes();
    updateCartUI();
    bumpFloatingCart();
    toast(staticText(editingId !== null ? "customDishUpdated" : "customDishAdded"), "success");
    resetCustomDishForm();
    closeCustomDishPanel();
}

function editCustomDish(id) {
    const dish = customDishById(id);
    if (!dish) {
        return;
    }

    closeCart({ restoreFocus: false });
    openCustomDishPanel(id);
    customDishPanel?.scrollIntoView({ behavior: "smooth", block: "center" });
    window.setTimeout(() => {
        if (window.matchMedia("(hover: hover) and (pointer: fine)").matches) {
            customDishName?.focus({ preventScroll: true });
        }
    }, 0);
}

function dishAddButtonHtml(dish) {
    return `
        <button
            class="dish-add"
            type="button"
            data-action="add"
            data-dish-id="${dish.id}"
            aria-label="${escapeHtml(textWith("addToCart", { name: dish.name }))}"
        >
            <span class="dish-add-icon" aria-hidden="true">+</span>
            <span class="dish-add-label" data-dish-add-label>${escapeHtml(staticText("dishAdd"))}</span>
        </button>
    `;
}

function dishQuantityControlHtml(dish, quantity) {
    return `
        <div class="dish-quantity-control" role="group" aria-label="${escapeHtml(textWith("dishQuantityAria", { name: dish.name }))}">
            <button
                class="dish-quantity-button"
                type="button"
                data-action="decrease"
                data-dish-id="${dish.id}"
                aria-label="${escapeHtml(textWith("decreaseDishAria", { name: dish.name }))}"
            >−</button>
            <span class="dish-quantity-value" aria-live="polite">${quantity}</span>
            <button
                class="dish-quantity-button dish-quantity-button-accent"
                type="button"
                data-action="increase"
                data-dish-id="${dish.id}"
                aria-label="${escapeHtml(textWith("increaseDishAria", { name: dish.name }))}"
            >+</button>
        </div>
    `;
}

function dishCartControlHtml(dish) {
    const quantity = cartQuantityFor(Number(dish.id));
    return quantity > 0 ? dishQuantityControlHtml(dish, quantity) : dishAddButtonHtml(dish);
}

function syncDishCardControl(card) {
    const control = card.querySelector("[data-dish-control]");
    if (!control) {
        return;
    }

    const dish = getDish(Number(card.dataset.dishId));
    if (!dish) {
        return;
    }

    const quantity = cartQuantityFor(dish.id);
    const hasGroup = Boolean(control.querySelector(".dish-quantity-control"));
    const wasFocused = control.contains(document.activeElement);

    if (quantity <= 0) {
        if (hasGroup) {
            control.innerHTML = dishAddButtonHtml(dish);
            control.dataset.quantity = "0";

            if (wasFocused) {
                control.querySelector(".dish-add")?.focus({ preventScroll: true });
            }
        }
        return;
    }

    if (!hasGroup) {
        control.innerHTML = dishQuantityControlHtml(dish, quantity);
        control.dataset.quantity = String(quantity);

        if (wasFocused) {
            control.querySelector('[data-action="increase"]')?.focus({ preventScroll: true });
        }
        return;
    }

    const value = control.querySelector(".dish-quantity-value");
    if (value) {
        const nextValue = String(quantity);
        if (value.textContent !== nextValue) {
            value.textContent = nextValue;
            value.classList.remove("is-bumped");
            void value.offsetWidth;
            value.classList.add("is-bumped");
        }
    }
    control.dataset.quantity = String(quantity);
}

function syncDishCardControls() {
    document.querySelectorAll(".dish-card[data-dish-id]").forEach(syncDishCardControl);
}

function dishPhotoFallbackHtml(emoji) {
    return `
        <span class="dish-photo-fallback" aria-hidden="true">
            <span class="dish-photo-fallback-emoji">${escapeHtml(emoji)}</span>
        </span>
    `;
}

function dishCardHtml(dish) {
    const ingredients = Array.isArray(dish.ingredients) ? dish.ingredients : [];
    const photoUrl = String(dish.photo_url || "").trim();
    const emoji = String(dish.emoji || "").trim() || "🍽️";
    const name = String(dish.name || "").trim() || staticText("dishFallback");
    const description = String(dish.description || "").trim();
    const weight = Number(dish.weight_grams) > 0
        ? `${dish.weight_grams} ${unitLabel("g")}`
        : "";
    const price = dish.price;
    const pricesVisible = showPrices();
    const priceKnown = hasPrice(price);

    const previewChips = ingredients.slice(0, 4).map((ingredient) => `
        <span class="recipe-chip">${escapeHtml(ingredient.name)}</span>
    `).join("");

    const moreChip = ingredients.length > 4
        ? `<span class="recipe-chip recipe-more">+${ingredients.length - 4}</span>`
        : "";

    const fullChips = ingredients.map((ingredient) => `
        <span class="recipe-chip">
            <strong>${escapeHtml(ingredient.name)}</strong>
            ${formatQuantity(ingredient.quantity)} ${unitLabel(ingredient.unit)}
        </span>
    `).join("");

    const recipeHtml = ingredients.length > 0
        ? `
            <div class="dish-recipe">
                <span class="dish-recipe-label" data-dish-recipe-label>${staticText("dishRecipe")}</span>
                <div class="recipe-chips recipe-chips-preview">${previewChips}${moreChip}</div>
                <div class="recipe-chips recipe-chips-full">${fullChips}</div>
            </div>
        `
        : `
            <div class="dish-recipe">
                <span class="dish-recipe-label" data-dish-recipe-label>${staticText("dishRecipe")}</span>
                <p class="dish-recipe-empty" data-dish-recipe-empty>${staticText("dishRecipeEmpty")}</p>
            </div>
        `;

    // Every card gets a media area: a photo when the administrator added one,
    // otherwise a branded emoji plate. Broken photos are replaced by the same
    // plate by the error handler after rendering.
    const mediaHtml = `
        <div class="dish-photo">
            ${photoUrl ? `
                <img
                    src="${escapeHtml(photoUrl)}"
                    alt="${escapeHtml(textWith("dishPhotoAlt", { name }))}"
                    loading="lazy"
                >
            ` : dishPhotoFallbackHtml(emoji)}
        </div>
    `;

    return `
        <article class="dish-card has-media${photoUrl ? " has-photo" : ""}" id="dish-card-${dish.id}" data-dish-id="${dish.id}" data-dish-emoji="${escapeHtml(emoji)}">
            <div class="dish-head">
                <span class="dish-emoji" aria-hidden="true">${escapeHtml(emoji)}</span>
                <div class="dish-title-wrap">
                    <h3 class="dish-title">${escapeHtml(name)}</h3>
                    ${description ? `<p class="dish-description">${escapeHtml(description)}</p>` : ""}
                </div>
            </div>

            ${mediaHtml}

            <div class="dish-content">
                ${recipeHtml}

                <div class="dish-footer">
                    <div class="dish-price-block">
                        ${pricesVisible ? `<span class="dish-price${priceKnown ? "" : " dish-price-unknown"}">${formatPrice(price)}</span>` : ""}
                        ${weight ? `<span class="dish-weight">${weight}</span>` : ""}
                    </div>

                    <div class="dish-actions">
                        <button
                            class="dish-details-button"
                            type="button"
                            data-action="details"
                            aria-expanded="false"
                        >${staticText("dishDetails")}</button>
                        <div
                            class="dish-cart-control"
                            data-dish-control="${dish.id}"
                            data-quantity="${cartQuantityFor(Number(dish.id))}"
                        >${dishCartControlHtml(dish)}</div>
                    </div>
                </div>
            </div>
        </article>
    `;
}

function updateMenuSearchVisibility() {
    if (!menuSearch) {
        return;
    }

    menuSearch.hidden = !(state.activeMenu && state.dishes.length > 0);
}

function syncMenuSearchClear() {
    if (menuSearchClear) {
        menuSearchClear.hidden = state.searchQuery.trim() === "";
    }
}

function clearMenuSearch({ focus = false } = {}) {
    state.searchQuery = "";

    if (menuSearchInput) {
        menuSearchInput.value = "";
    }

    syncMenuSearchClear();

    if (focus) {
        menuSearchInput?.focus({ preventScroll: true });
    }
}

function renderMenu() {
    updateMenuSearchVisibility();

    if (state.dishes.length === 0) {
        menuList.innerHTML = `
            <div class="menu-empty">
                <div class="menu-empty-icon" aria-hidden="true">🌿</div>
                <h3>${escapeHtml(staticText("menuEmptyTitle"))}</h3>
                <p>${escapeHtml(staticText("menuEmptyText"))}</p>
            </div>
        `;
        menuStatus.textContent = staticText("menuNoDishes");
        menuList.setAttribute("aria-busy", "false");
        return;
    }

    const dishes = filteredMenuDishes();
    const category = activeCategory();
    const query = state.searchQuery.trim();
    const hasQuery = searchTokens(query).length > 0;

    if (dishes.length === 0) {
        menuList.innerHTML = hasQuery
            ? `
                <div class="menu-empty">
                    <div class="menu-empty-icon" aria-hidden="true">🔍</div>
                    <h3>${escapeHtml(staticText("searchEmptyTitle"))}</h3>
                    <p>${escapeHtml(staticText("searchEmptyText"))}</p>
                    <button class="button button-ghost" type="button" data-search-reset>${escapeHtml(staticText("searchReset"))}</button>
                </div>
            `
            : `
                <div class="menu-empty">
                    <div class="menu-empty-icon" aria-hidden="true">🌿</div>
                    <h3>${escapeHtml(staticText("categoryEmptyTitle"))}</h3>
                    <p>${escapeHtml(staticText("categoryEmptyText"))}</p>
                    <button class="button button-ghost" type="button" data-category-reset>${escapeHtml(staticText("showAll"))}</button>
                </div>
            `;
        menuStatus.textContent = hasQuery
            ? textWith("searchNoDishes", { query })
            : (category
                ? textWith("categoryNoDishes", { category: category.name })
                : staticText("menuNoDishes"));
        menuList.setAttribute("aria-busy", "false");
        return;
    }

    menuList.innerHTML = dishes.map(dishCardHtml).join("");
    menuStatus.textContent = menuDishCountLabel(dishes.length, category, hasQuery ? query : "");
    menuList.setAttribute("aria-busy", "false");

    menuList.querySelectorAll(".dish-photo img").forEach((image) => {
        image.addEventListener("error", () => {
            const card = image.closest(".dish-card");
            const media = image.closest(".dish-photo");
            if (!card || !media) {
                return;
            }

            card.classList.remove("has-photo");
            media.innerHTML = dishPhotoFallbackHtml(card.dataset.dishEmoji || "🍽️");
        }, { once: true });
    });
}

function renderMenuSkeleton() {
    menuList.innerHTML = Array.from({ length: 3 }, () => `
        <article class="dish-card skeleton-card" aria-hidden="true">
            <div class="skeleton-line skeleton-title"></div>
            <div class="skeleton-line"></div>
            <div class="skeleton-line skeleton-short"></div>
            <div class="skeleton-chips">
                <span class="skeleton-chip"></span>
                <span class="skeleton-chip"></span>
                <span class="skeleton-chip"></span>
            </div>
        </article>
    `).join("");
}

function renderMenuError(error) {
    updateMenuSearchVisibility();
    menuList.innerHTML = `
        <div class="menu-empty">
            <div class="menu-empty-icon" aria-hidden="true">🍽️</div>
            <h3>${escapeHtml(staticText("menuLoadErrorTitle"))}</h3>
            <p>${escapeHtml(staticText("menuLoadErrorText"))}</p>
            <button class="button button-ghost" type="button" data-menu-retry>${escapeHtml(staticText("retry"))}</button>
        </div>
    `;
    menuStatus.textContent = "";
    menuList.setAttribute("aria-busy", "false");
}

function renderMenuPlaceholder() {
    updateMenuSearchVisibility();
    menuList.innerHTML = `
        <div class="menu-empty">
            <div class="menu-empty-icon" aria-hidden="true">🍽️</div>
            <h3>${staticText("menuPlaceholderTitle")}</h3>
            <p>${staticText("menuPlaceholderText")}</p>
            <button class="button button-ghost" type="button" data-menu-choose>${staticText("menuPlaceholderButton")}</button>
        </div>
    `;
    menuStatus.textContent = "";
    menuList.setAttribute("aria-busy", "false");
}

function updateMenuChoiceUI() {
    menuChoiceButtons.forEach((button) => {
        button.setAttribute(
            "aria-pressed",
            String(button.dataset.menuChoice === state.activeMenu)
        );
    });
}

function renderMenuHeading() {
    if (menuHeading) {
        menuHeading.textContent = state.activeMenu
            ? menuLabel(state.activeMenu)
            : staticText("menuHeading");
    }
    if (menuSwitch) {
        menuSwitch.hidden = !state.activeMenu;
    }
}

function scrollToMenuChoice() {
    menuChoice?.scrollIntoView({ behavior: "smooth", block: "center" });
}

function focusMenuChoice() {
    menuChoiceButtons[0]?.focus({ preventScroll: true });
}

function scrollToMenu() {
    document.querySelector("#menu")?.scrollIntoView({ behavior: "smooth", block: "start" });
}

// Content on the home page (menu placeholder, hero copy, contacts) is loaded
// and rendered after the browser has already handled a cross-page #hash jump.
// That changes section offsets, so re-apply the requested anchor once the
// layout has settled. No hash means regular navigation is left untouched.
function scrollToSectionHash() {
    const hash = window.location.hash;
    if (!hash || hash.length < 2) {
        return;
    }

    let id;
    try {
        id = decodeURIComponent(hash.slice(1));
    } catch (error) {
        return;
    }

    const target = document.getElementById(id);
    if (!target) {
        return;
    }

    target.scrollIntoView({ block: "start" });
}

function scheduleHashScroll() {
    if (!window.location.hash) {
        return;
    }

    if (hashScrollFrame) {
        window.cancelAnimationFrame(hashScrollFrame);
    }

    hashScrollFrame = window.requestAnimationFrame(() => {
        hashScrollFrame = 0;
        scrollToSectionHash();
    });
}

// A language switch replaces localized text and may change the height of the
// hero and menu sections. Keep the visitor at the same scroll offset instead of
// letting the browser jump when the rendered content changes.
function currentScrollPosition() {
    return { x: window.scrollX, y: window.scrollY };
}

function restoreScrollPosition(position) {
    const root = document.documentElement;
    const previousBehavior = root.style.scrollBehavior;

    root.style.scrollBehavior = "auto";
    window.scrollTo(position.x, position.y);
    root.style.scrollBehavior = previousBehavior;
}

function isMobileNavOpen() {
    return Boolean(mobileNav && !mobileNav.hidden);
}

function setMobileNavState(open, { restoreFocus = true } = {}) {
    if (!mobileNav || !mobileNavToggle) {
        return;
    }

    mobileNav.hidden = !open;
    mobileNavToggle.setAttribute("aria-expanded", open ? "true" : "false");
    mobileNavToggle.setAttribute(
        "aria-label",
        staticText(open ? "navClose" : "navOpen")
    );

    if (open) {
        mobileNavClose?.focus();
    } else if (restoreFocus && mobileNavMedia.matches) {
        mobileNavToggle.focus();
    }
}

function openMobileNav() {
    setMobileNavState(true);
}

function closeMobileNav(options = {}) {
    if (!isMobileNavOpen()) {
        return;
    }
    setMobileNavState(false, options);
}

function indexDishes(dishes, { reset = false } = {}) {
    if (reset) {
        state.dishIndex = new Map();
    }

    for (const dish of dishes) {
        const dishId = Number(dish && dish.id);
        if (Number.isInteger(dishId) && dishId > 0) {
            state.dishIndex.set(dishId, dish);
        }
    }
}

function indexIngredients(ingredients) {
    state.ingredients = ingredients;
    state.ingredientIndex = new Map();

    for (const ingredient of ingredients) {
        const key = normalizeSearchText(ingredient.name);
        if (key && !state.ingredientIndex.has(key)) {
            state.ingredientIndex.set(key, ingredient);
        }
    }
}

function renderIngredientOptions() {
    if (customDishIngredientOptions) {
        customDishIngredientOptions.innerHTML = state.ingredients.map((ingredient) => `
            <option value="${escapeHtml(ingredient.name)}">${escapeHtml(unitLabel(ingredient.unit))}</option>
        `).join("");
    }

    if (!customDishIngredients) {
        return;
    }

    // Keep a selected catalog link while updating its displayed name after a
    // language switch. Custom typed names are left exactly as entered.
    customDishIngredients.querySelectorAll("[data-custom-ingredient-row]").forEach((row) => {
        const ingredientId = Number(row.dataset.ingredientId);
        if (!Number.isInteger(ingredientId) || ingredientId <= 0) {
            return;
        }

        const ingredient = state.ingredients.find((item) => Number(item.id) === ingredientId);
        if (!ingredient) {
            return;
        }

        const input = row.querySelector("[data-custom-ingredient-name]");
        if (input) {
            input.value = ingredient.name;
        }
    });
}

async function loadIngredients(language = currentLanguage) {
    const requestId = ++ingredientRequestId;

    try {
        const response = await fetch(
            `/api/ingredients?lang=${encodeURIComponent(language)}`,
            { cache: "no-store" }
        );

        if (!response.ok) {
            return;
        }

        const ingredients = await response.json();
        if (!Array.isArray(ingredients) || requestId !== ingredientRequestId) {
            return;
        }

        indexIngredients(ingredients.filter((ingredient) =>
            Number.isInteger(Number(ingredient?.id)) &&
            Number(ingredient.id) > 0 &&
            typeof ingredient?.name === "string" &&
            ingredient.name.trim() !== ""
        ));
        renderIngredientOptions();
    } catch (error) {
        // Справочник недоступен: клиент всё равно может ввести свой ингредиент.
    }
}

async function fetchDishes(menu, language = currentLanguage) {
    const params = new URLSearchParams();
    if (menu) {
        params.set("menu", menu);
    }
    if (language) {
        params.set("lang", language);
    }

    const query = params.toString() ? `?${params.toString()}` : "";
    const response = await fetch(`/api/dishes${query}`, { cache: "no-store" });

    if (!response.ok) {
        throw new Error(`Ошибка ${response.status}`);
    }

    const dishes = await response.json();

    if (!Array.isArray(dishes)) {
        throw new Error("Некорректный ответ сервера");
    }

    return dishes;
}

async function fetchCategories(menu, language = currentLanguage) {
    const response = await fetch(
        `/api/categories?menu=${encodeURIComponent(menu)}&lang=${encodeURIComponent(language)}`,
        { cache: "no-store" }
    );

    if (!response.ok) {
        throw new Error(`Ошибка ${response.status}`);
    }

    const categories = await response.json();

    if (!Array.isArray(categories)) {
        throw new Error("Некорректный ответ сервера");
    }

    return categories;
}

function activeCategory() {
    return state.categories.find((category) => Number(category.id) === state.activeCategoryId) || null;
}

function renderCategoryFilters() {
    if (!menuFilters) {
        return;
    }

    if (!state.activeMenu) {
        menuFilters.hidden = true;
        menuFilters.innerHTML = "";
        menuFilters.setAttribute("aria-busy", "false");
        return;
    }

    const buttons = [
        `<button
            class="menu-filter-button"
            type="button"
            data-category-filter="all"
            aria-pressed="${state.activeCategoryId === null}"
        >${escapeHtml(staticText("filterAll"))}</button>`
    ];

    for (const category of state.categories) {
        const categoryId = Number(category.id);
        if (!Number.isInteger(categoryId) || categoryId <= 0) {
            continue;
        }

        buttons.push(`
            <button
                class="menu-filter-button"
                type="button"
                data-category-filter="${categoryId}"
                aria-pressed="${state.activeCategoryId === categoryId}"
            >${escapeHtml(category.name)}</button>
        `);
    }

    if (state.categoriesError) {
        buttons.push(`
            <span class="menu-filter-note">${escapeHtml(staticText("categoriesLoadError"))}</span>
            <button class="menu-filter-retry" type="button" data-category-retry>${escapeHtml(staticText("retry"))}</button>
        `);
    }

    menuFilters.hidden = false;
    menuFilters.innerHTML = buttons.join("");
    menuFilters.setAttribute("aria-busy", String(state.categoriesLoading));
}

async function loadCategories(menu, language = currentLanguage) {
    const requestId = ++categoryRequestId;

    state.categoriesLoading = true;
    state.categoriesError = null;
    renderCategoryFilters();

    try {
        const categories = await fetchCategories(menu, language);

        if (requestId !== categoryRequestId || state.activeMenu !== menu) {
            return;
        }

        state.categories = categories;
        state.categoriesLoading = false;
        state.categoriesError = null;
        renderCategoryFilters();
    } catch (error) {
        if (requestId !== categoryRequestId || state.activeMenu !== menu) {
            return;
        }

        state.categories = [];
        state.categoriesLoading = false;
        state.categoriesError = error;
        state.activeCategoryId = null;

        renderCategoryFilters();
        toast(staticText("filtersLoadError"), "error");
        renderMenu();
    }
}

function resetCategorySelection() {
    categoryRequestId += 1;

    state.categories = [];
    state.activeCategoryId = null;
    state.categoriesLoading = false;
    state.categoriesError = null;

    renderCategoryFilters();
}

function setActiveCategory(categoryId) {
    if (state.activeCategoryId === categoryId) {
        return;
    }

    state.activeCategoryId = categoryId;
    renderCategoryFilters();
    renderMenu();
}

function filteredMenuDishes() {
    const tokens = searchTokens();

    return state.dishes.filter((dish) => {
        if (state.activeCategoryId !== null) {
            const categoryIds = Array.isArray(dish.category_ids) ? dish.category_ids : [];
            const inCategory = categoryIds.some(
                (categoryId) => Number(categoryId) === state.activeCategoryId
            );

            if (!inCategory) {
                return false;
            }
        }

        if (tokens.length === 0) {
            return true;
        }

        const haystack = dishSearchText(dish);
        return tokens.every((token) => haystack.includes(token));
    });
}

function handleCategoryFilterClick(event) {
    if (event.target.closest("[data-category-retry]")) {
        if (state.activeMenu) {
            loadCategories(state.activeMenu);
        }
        return;
    }

    const button = event.target.closest("[data-category-filter]");
    if (!button) {
        return;
    }

    if (button.dataset.categoryFilter === "all") {
        setActiveCategory(null);
        return;
    }

    const categoryId = Number(button.dataset.categoryFilter);
    if (!Number.isInteger(categoryId) || categoryId <= 0) {
        return;
    }

    setActiveCategory(categoryId);
}

// Полный публичный каталог нужен корзине: в ней могут быть блюда из другого меню.
// Язык передаётся в публичный API, поэтому названия и составы обновляются без
// изменения самого localStorage-корзины (там хранятся только ID и количество).
async function loadCatalog(language = currentLanguage) {
    const requestId = ++catalogRequestId;
    state.catalogLoading = true;

    try {
        const dishes = await fetchDishes("", language);

        // A slower response for a previous language must not overwrite the
        // language selected last.
        if (requestId !== catalogRequestId) {
            return;
        }

        indexDishes(dishes, { reset: true });
        state.menuLoaded = true;

        reconcileCart();
        updateCartUI();

        if (state.isCheckoutOpen) {
            renderCheckoutSummary();
        }
    } catch (error) {
        // Метаданные корзины обновятся при выборе меню или при повторной загрузке.
    } finally {
        if (requestId === catalogRequestId) {
            state.catalogLoading = false;

            if (state.isCartOpen) {
                renderCartDrawer();
            }
        }
    }
}

async function loadMenu({ silent = false, language = currentLanguage } = {}) {
    const menu = state.activeMenu;
    if (!menu) {
        return;
    }

    const requestId = ++menuRequestId;

    state.menuLoading = true;
    state.menuError = null;

    if (!silent) {
        state.dishes = [];
        updateMenuSearchVisibility();
        renderMenuSkeleton();
        menuStatus.textContent = `${staticText("loadingMenu")} ${menuLabel(menu).toLowerCase()}…`;
    }

    menuList.setAttribute("aria-busy", "true");

    if (state.isCartOpen) {
        renderCartDrawer();
    }

    try {
        const dishes = await fetchDishes(menu, language);

        if (requestId !== menuRequestId) {
            return;
        }

        state.dishes = dishes;
        indexDishes(dishes);
        state.menuLoaded = true;
        state.menuError = null;
        state.menuLoading = false;

        // Корзину не фильтруем по текущему меню: в ней могут быть блюда другого меню.
        renderMenu();
        updateCartUI();
    } catch (error) {
        if (requestId !== menuRequestId) {
            return;
        }

        state.menuLoading = false;
        state.menuError = error;

        if (silent && state.dishes.length > 0) {
            toast(staticText("menuRefreshError"), "error");
            menuList.setAttribute("aria-busy", "false");
        } else {
            state.dishes = [];
            renderMenuError(error);
        }

        updateCartUI();

        if (state.isCartOpen) {
            renderCartDrawer();
        }
        if (state.isCheckoutOpen) {
            renderCheckoutSummary();
        }
    }
}

function selectMenu(menu) {
    if (!MENU_LABELS[menu]) {
        return;
    }

    // Re-selecting the same menu keeps the current query only when the menu
    // itself is already on screen; a failed menu reload starts from scratch.
    if (state.activeMenu === menu && !state.menuError) {
        scrollToMenu();
        return;
    }

    state.activeMenu = menu;
    resetCategorySelection();
    clearMenuSearch();
    updateMenuSearchVisibility();
    updateMenuChoiceUI();
    renderMenuHeading();
    loadCategories(menu);
    loadMenu();
    scrollToMenu();
}

function resetMenuSelection() {
    menuRequestId += 1;

    state.activeMenu = null;
    state.dishes = [];
    state.menuLoading = false;
    state.menuError = null;
    resetCategorySelection();
    clearMenuSearch();
    updateMenuSearchVisibility();

    updateMenuChoiceUI();
    renderMenuHeading();
    renderMenuPlaceholder();
    updateCartUI();
    scrollToMenuChoice();
    focusMenuChoice();
}

function reloadDishes() {
    if (state.activeMenu) {
        loadCategories(state.activeMenu);
        loadMenu();
        return;
    }

    loadCatalog();
}

async function refreshCatalogAndMenu(language = currentLanguage) {
    await loadCatalog(language);

    if (state.activeMenu) {
        await loadMenu({ silent: true, language });
    }
}

function handleMenuClick(event) {
    if (event.target.closest("[data-menu-retry]")) {
        reloadDishes();
        return;
    }

    if (event.target.closest("[data-menu-choose]")) {
        scrollToMenuChoice();
        focusMenuChoice();
        return;
    }

    if (event.target.closest("[data-search-reset]")) {
        clearMenuSearch({ focus: true });
        renderMenu();
        return;
    }

    if (event.target.closest("[data-category-reset]")) {
        setActiveCategory(null);
        return;
    }

    const actionButton = event.target.closest("[data-action]");
    if (!actionButton) {
        return;
    }

    const card = actionButton.closest(".dish-card");
    if (!card) {
        return;
    }

    if (actionButton.dataset.action === "details") {
        const expanded = card.classList.toggle("is-expanded");
        actionButton.setAttribute("aria-expanded", String(expanded));
        actionButton.textContent = staticText(expanded ? "dishCollapse" : "dishDetails");
        return;
    }

    const action = actionButton.dataset.action;
    const dishId = Number(actionButton.dataset.dishId || card.dataset.dishId);

    if (action === "add" || action === "increase") {
        addToCart(dishId);
    } else if (action === "decrease") {
        changeQuantity(dishId, -1);
    }
}

function customDishCartHtml(dish) {
    const ingredients = dish.ingredients.map((ingredient) => `
        <li>
            <span>${escapeHtml(ingredient.name)}</span>
            <span>${escapeHtml(ingredient.quantityText)}</span>
        </li>
    `).join("");

    return `
        <div class="cart-item cart-item-custom" data-custom-dish-id="${escapeHtml(dish.id)}">
            <div>
                <h3 class="cart-item-title">${escapeHtml(dish.name)}</h3>
                ${dish.description ? `<p class="cart-item-meta cart-item-custom-description">${escapeHtml(dish.description)}</p>` : ""}
                <ul class="cart-custom-ingredients">${ingredients}</ul>
            </div>

            <div class="cart-item-controls">
                <div class="quantity-control" aria-label="${escapeHtml(textWith("dishQuantityAria", { name: dish.name }))}">
                    <button
                        class="quantity-button"
                        type="button"
                        data-custom-action="decrease"
                        data-custom-dish-id="${escapeHtml(dish.id)}"
                        aria-label="${escapeHtml(textWith("decreaseDishAria", { name: dish.name }))}"
                    >−</button>
                    <span class="quantity-value">${dish.quantity}</span>
                    <button
                        class="quantity-button"
                        type="button"
                        data-custom-action="increase"
                        data-custom-dish-id="${escapeHtml(dish.id)}"
                        aria-label="${escapeHtml(textWith("increaseDishAria", { name: dish.name }))}"
                    >+</button>
                </div>

                <div class="cart-custom-actions">
                    <button
                        class="cart-edit"
                        type="button"
                        data-custom-action="edit"
                        data-custom-dish-id="${escapeHtml(dish.id)}"
                    >${staticText("cartEdit")}</button>
                    <button
                        class="cart-remove"
                        type="button"
                        data-custom-action="remove"
                        data-custom-dish-id="${escapeHtml(dish.id)}"
                    >${staticText("cartRemove")}</button>
                </div>
            </div>
        </div>
    `;
}

function cartItemHtml(item) {
    const dish = item.dish;
    const metaParts = [];

    if (showPrices() && hasPrice(dish.price)) {
        metaParts.push(`${formatMoney(dish.price)} ${staticText("cartPricePerPortion")}`);
    }
    if (Number(dish.weight_grams) > 0) {
        metaParts.unshift(`${dish.weight_grams} ${unitLabel("g")}`);
    }

    const metaHtml = metaParts.length > 0
        ? `<p class="cart-item-meta">${metaParts.join(" · ")}</p>`
        : "";
    const lineTotalHtml = showPrices()
        ? `<p class="cart-item-price">${formatPrice(item.lineTotal)}</p>`
        : "";

    return `
        <div class="cart-item" data-dish-id="${dish.id}">
            <div>
                <h3 class="cart-item-title">${escapeHtml(dish.name)}</h3>
                ${metaHtml}
                ${lineTotalHtml}
            </div>

            <div class="cart-item-controls">
                <div class="quantity-control" aria-label="${escapeHtml(textWith("dishQuantityAria", { name: dish.name }))}">
                    <button
                        class="quantity-button"
                        type="button"
                        data-cart-action="decrease"
                        data-dish-id="${dish.id}"
                        aria-label="${escapeHtml(textWith("decreaseDishAria", { name: dish.name }))}"
                    >−</button>
                    <span class="quantity-value">${item.quantity}</span>
                    <button
                        class="quantity-button"
                        type="button"
                        data-cart-action="increase"
                        data-dish-id="${dish.id}"
                        aria-label="${escapeHtml(textWith("increaseDishAria", { name: dish.name }))}"
                    >+</button>
                </div>

                <button
                    class="cart-remove"
                    type="button"
                    data-cart-action="remove"
                    data-dish-id="${dish.id}"
                >${staticText("cartRemove")}</button>
            </div>
        </div>
    `;
}

function renderCartDrawer() {
    if (!state.menuLoaded) {
        if (state.menuLoading || state.catalogLoading) {
            cartBody.innerHTML = `
                <div class="cart-empty">
                    <div class="cart-empty-icon" aria-hidden="true">⏳</div>
                    <h3>${escapeHtml(staticText("cartLoadingTitle"))}</h3>
                    <p>${escapeHtml(staticText("cartLoadingText"))}</p>
                </div>
            `;
            cartFoot.innerHTML = "";
            return;
        }

        cartBody.innerHTML = `
            <div class="cart-empty">
                <div class="cart-empty-icon" aria-hidden="true">🍽️</div>
                <h3>${escapeHtml(staticText("cartUnavailableTitle"))}</h3>
                <p>${escapeHtml(staticText("cartUnavailableText"))}</p>
                <button class="button button-ghost" type="button" data-cart-action="retry">${escapeHtml(staticText("retry"))}</button>
            </div>
        `;
        cartFoot.innerHTML = "";
        return;
    }

    const details = getCartDetails();
    const customDishes = state.customDishes;
    const customPortions = customDishPortionCount();

    if (details.items.length === 0 && customDishes.length === 0) {
        cartBody.innerHTML = `
            <div class="cart-empty">
                <div class="cart-empty-icon" aria-hidden="true">🌿</div>
                <h3>${staticText("cartEmptyTitle")}</h3>
                <p>${staticText("cartEmptyText")}</p>
                <button class="button button-ghost" type="button" data-cart-action="go-menu">${staticText("cartGoMenu")}</button>
            </div>
        `;
        cartFoot.innerHTML = "";
        return;
    }

    const regularItems = details.items.map(cartItemHtml).join("");
    const customItems = customDishes.length > 0
        ? `
            <div class="cart-custom-group">
                <p class="cart-group-title">${escapeHtml(staticText("customDishesCartTitle"))}</p>
                ${customDishes.map(customDishCartHtml).join("")}
            </div>
        `
        : "";

    cartBody.innerHTML = regularItems + customItems;

    const portionParts = [];
    if (details.items.length > 0) {
        portionParts.push(`${escapeHtml(staticText("cartTotalPortions"))}: ${details.totalQuantity}`);
    }
    if (customPortions > 0) {
        portionParts.push(`${escapeHtml(staticText("customDishCartPortions"))}: ${customPortions}`);
    }

    cartFoot.innerHTML = `
        <div class="cart-total">
            <span class="cart-total-label">${portionParts.join(" · ")}</span>
            ${showPrices() && details.items.length > 0 ? `<span class="cart-total-value">${formatPrice(details.total)}</span>` : ""}
        </div>
        <button class="button button-primary" type="button" data-cart-action="checkout">
            ${staticText("cartSubmit")}
        </button>
        <p class="cart-foot-hint">${
            showPrices()
                ? staticText("cartFootHintPrices")
                : staticText("cartFootHint")
        }</p>
    `;
}

function renderCheckoutSummary() {
    const details = getCartDetails();
    const customDishes = state.customDishes;
    const customPortions = customDishPortionCount();

    if (details.items.length === 0 && customDishes.length === 0) {
        checkoutSummary.innerHTML = `<p class="checkout-summary-title">${escapeHtml(staticText("checkoutEmpty"))}</p>`;
        return;
    }

    const regularSummary = details.items.length > 0
        ? `
            <p class="checkout-summary-title">
                ${escapeHtml(staticText("checkoutSummaryTitle"))} · ${portionCountLabel(details.totalQuantity)}
            </p>
            <ul class="checkout-summary-list">
                ${details.items.map((item) => `
                    <li class="checkout-summary-row">
                        <span>${escapeHtml(item.dish.name)} × ${item.quantity}</span>
                        ${showPrices() ? `<strong>${formatPrice(item.lineTotal)}</strong>` : ""}
                    </li>
                `).join("")}
            </ul>
        `
        : "";

    const customSummary = customDishes.length > 0
        ? `
            <p class="checkout-summary-title checkout-summary-custom-title">
                ${escapeHtml(staticText("customDishesSummaryTitle"))} · ${portionCountLabel(customPortions)}
            </p>
            <ul class="checkout-summary-list">
                ${customDishes.map((dish) => `
                    <li class="checkout-summary-row">
                        <span>${escapeHtml(dish.name)} × ${dish.quantity}</span>
                    </li>
                `).join("")}
            </ul>
        `
        : "";

    checkoutSummary.innerHTML = `
        ${regularSummary}
        ${customSummary}
        ${showPrices() && details.items.length > 0 ? `
            <div class="checkout-summary-total">
                <span>${escapeHtml(staticText("checkoutTotal"))}</span>
                <span>${formatPrice(details.total)}</span>
            </div>
        ` : ""}
    `;
}

function syncScrollLock() {
    document.body.classList.toggle("no-scroll", state.isCartOpen || state.isCheckoutOpen);
}

function openCart() {
    if (state.isCheckoutOpen) {
        return;
    }

    const active = document.activeElement;
    lastCartTrigger = active instanceof HTMLElement
        ? (mobileNav && mobileNav.contains(active) ? mobileNavToggle : active)
        : null;

    state.isCartOpen = true;
    cartDrawer.hidden = false;
    cartBackdrop.hidden = false;
    renderCartDrawer();
    syncScrollLock();
    cartClose.focus();
}

function closeCart({ restoreFocus = true } = {}) {
    state.isCartOpen = false;
    cartDrawer.hidden = true;
    cartBackdrop.hidden = true;
    syncScrollLock();

    if (restoreFocus && lastCartTrigger && lastCartTrigger.isConnected) {
        lastCartTrigger.focus();
    }
}

function clearFieldError(input, errorElement) {
    if (errorElement) {
        errorElement.hidden = true;
        errorElement.textContent = "";
        delete errorElement.dataset.textKey;
    }
    if (input) {
        input.removeAttribute("aria-invalid");
    }
}

function setFieldError(input, errorElement, textKey) {
    if (errorElement) {
        errorElement.hidden = false;
        errorElement.dataset.textKey = textKey;
        errorElement.textContent = staticText(textKey);
    }
    if (input) {
        input.setAttribute("aria-invalid", "true");
    }
}

function setCheckoutError(textKey) {
    checkoutError.hidden = false;
    checkoutError.dataset.textKey = textKey;
    checkoutError.textContent = staticText(textKey);
}

function clearCheckoutErrors() {
    checkoutError.hidden = true;
    checkoutError.textContent = "";
    delete checkoutError.dataset.textKey;
    clearFieldError(customerName, nameError);
    clearFieldError(customerPhone, phoneError);
    clearFieldError(null, buyerError);
    buyerOptions.forEach((option) => option.removeAttribute("aria-invalid"));
}

function fillCheckoutDraft() {
    customerName.value = state.checkoutDraft.name;
    customerPhone.value = state.checkoutDraft.phone;
    customerComment.value = state.checkoutDraft.comment;
    buyerOptions.forEach((option) => {
        option.checked = option.value === state.checkoutDraft.buyer;
    });
}

function setSubmitting(submitting) {
    state.isSubmitting = submitting;
    checkoutSubmit.disabled = submitting;
    checkoutSubmit.textContent = staticText(
        submitting ? "checkoutSubmitting" : "checkoutSubmit"
    );
}

function openCheckout() {
    if (state.cart.length === 0 && state.customDishes.length === 0) {
        toast(staticText("checkoutToastEmpty"), "error");
        renderCartDrawer();
        return;
    }

    lastCheckoutTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;

    closeCart({ restoreFocus: false });

    state.isCheckoutOpen = true;
    checkoutModal.hidden = false;
    checkoutBackdrop.hidden = false;

    renderCheckoutSummary();
    fillCheckoutDraft();
    clearCheckoutErrors();
    setSubmitting(false);

    syncScrollLock();
    checkoutViewport?.sync();

    // Auto-focusing a field immediately opens the on-screen keyboard on touch
    // devices and makes the freshly opened sheet jump. Only desktop pointers
    // get the convenience focus; mobile visitors tap the field when ready.
    if (window.matchMedia("(hover: hover) and (pointer: fine)").matches) {
        customerName.focus({ preventScroll: true });
    }
}

function closeCheckout({ restoreFocus = true } = {}) {
    state.isCheckoutOpen = false;
    checkoutModal.hidden = true;
    checkoutBackdrop.hidden = true;
    checkoutViewport?.reset();
    syncScrollLock();

    if (restoreFocus) {
        const target = !floatingCart.hidden ? floatingCart : document.querySelector(".nav-cart");
        target?.focus();
    } else if (lastCheckoutTrigger && lastCheckoutTrigger.isConnected) {
        lastCheckoutTrigger.focus();
    }
}

function orderErrorMessage(message, status) {
    if (status === 429) {
        return "checkoutErrorRateLimit";
    }
    if (status === 413) {
        return "checkoutErrorRequestTooLarge";
    }
    if (message === "customer name is required") {
        return "checkoutErrorName";
    }
    if (message === "customer name is too long") {
        return "checkoutErrorNameTooLong";
    }
    if (message === "order contains too many items") {
        return "checkoutErrorTooManyItems";
    }
    if (message === "quantity exceeds maximum") {
        return "checkoutErrorQuantityLimit";
    }
    if (message === "customer phone is required") {
        return "checkoutErrorPhone";
    }
    if (message === "customer phone is invalid") {
        return "checkoutErrorPhoneInvalid";
    }
    if (message === "buyer is required" || message === "buyer is invalid") {
        return "checkoutErrorBuyer";
    }
    if (message === "order must contain at least one item") {
        return "checkoutErrorCartEmpty";
    }
    if (/^dish (is unavailable|not found|has no ingredients):/.test(message)) {
        return "checkoutErrorDishUnavailable";
    }
    if (/^custom dish/.test(message) || message === "order contains too many custom dishes") {
        return "checkoutErrorCustomDish";
    }
    if (/^duplicate dish ID:/.test(message) || message === "quantity must be positive") {
        return "checkoutErrorQuantity";
    }
    return "checkoutErrorSubmit";
}

async function handleCheckoutSubmit(event) {
    event.preventDefault();

    if (state.isSubmitting) {
        return;
    }

    clearCheckoutErrors();

    const name = customerName.value.trim();
    const phone = customerPhone.value.trim();
    const selectedBuyer = checkoutForm.querySelector('input[name="buyer"]:checked');
    const buyer = selectedBuyer ? selectedBuyer.value : "";
    const comment = customerComment.value.trim();

    let firstInvalid = null;
    let phoneValue = phone;

    if (!name) {
        setFieldError(customerName, nameError, "checkoutErrorName");
        firstInvalid = firstInvalid || customerName;
    } else if (Array.from(name).length > CHECKOUT_NAME_MAX_LENGTH) {
        setFieldError(customerName, nameError, "checkoutErrorNameTooLong");
        firstInvalid = firstInvalid || customerName;
    }

    if (!phone) {
        setFieldError(customerPhone, phoneError, "checkoutErrorPhone");
        firstInvalid = firstInvalid || customerPhone;
    } else {
        const validation = phoneInput ? phoneInput.validate() : null;

        if (validation && !validation.valid) {
            setFieldError(customerPhone, phoneError, "checkoutErrorPhoneInvalid");
            firstInvalid = firstInvalid || customerPhone;
        } else if (validation && validation.valid) {
            // Send the canonical E.164 form. The server validates it again and
            // is the only authority for what reaches the database.
            phoneValue = validation.e164;
        }
    }

    if (!buyer) {
        setFieldError(null, buyerError, "checkoutErrorBuyer");
        buyerOptions.forEach((option) => option.setAttribute("aria-invalid", "true"));
        firstInvalid = firstInvalid || buyerOptions[0] || null;
    }

    if (firstInvalid) {
        firstInvalid.focus();
        return;
    }

    if (state.cart.length === 0 && state.customDishes.length === 0) {
        setCheckoutError("checkoutErrorCartEmpty");
        return;
    }

    setSubmitting(true);

    const payload = {
        customer_name: name,
        customer_phone: phoneValue,
        buyer,
        comment,
        items: state.cart.map((item) => ({
            dish_id: item.dishId,
            quantity: item.quantity
        })),
        custom_dishes: state.customDishes.map((dish) => ({
            name: dish.name,
            description: dish.description,
            quantity: dish.quantity,
            ingredients: dish.ingredients.map((ingredient) => ({
                ingredient_id: ingredient.ingredientId || 0,
                name: ingredient.name,
                quantity_text: ingredient.quantityText
            }))
        }))
    };

    try {
        const response = await fetch("/api/orders", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify(payload),
            cache: "no-store"
        });

        if (!response.ok) {
            const rawMessage = (await response.text()).trim();
            const errorKey = orderErrorMessage(rawMessage, response.status);

            setCheckoutError(errorKey);

            if (/^dish (is unavailable|not found|has no ingredients):/.test(rawMessage)) {
                await refreshCatalogAndMenu();
                renderCheckoutSummary();

                if (state.cart.length === 0) {
                    closeCheckout({ restoreFocus: false });
                    openCart();
                }
            }

            setSubmitting(false);
            return;
        }

        const result = await response.json();

        if (!result || !result.token) {
            const error = new Error("missing order link");
            error.translationKey = "checkoutErrorMissingLink";
            throw error;
        }

        state.cart = [];
        state.customDishes = [];
        state.checkoutDraft = { name: "", phone: "", buyer: "", comment: "" };
        saveCart();
        saveCustomDishes();
        updateCartUI();
        setSubmitting(false);
        closeCheckout({ restoreFocus: false });

        window.location.assign(`/order/${encodeURIComponent(result.token)}`);
    } catch (error) {
        setCheckoutError(
            error && error.translationKey ? error.translationKey : "checkoutErrorNetwork"
        );
        setSubmitting(false);
    }
}

function bindEvents() {
    document.querySelectorAll("[data-open-cart]").forEach((button) => {
        button.addEventListener("click", openCart);
    });

    if (mobileNavToggle) {
        mobileNavToggle.addEventListener("click", () => {
            if (isMobileNavOpen()) {
                closeMobileNav();
            } else {
                openMobileNav();
            }
        });
    }

    if (mobileNavClose) {
        mobileNavClose.addEventListener("click", () => closeMobileNav());
    }

    mobileNavLinks.forEach((link) => {
        link.addEventListener("click", () => closeMobileNav({ restoreFocus: false }));
    });

    document.addEventListener("click", (event) => {
        if (!isMobileNavOpen()) {
            return;
        }

        const target = event.target;
        if (!(target instanceof Node)) {
            return;
        }

        if (mobileNav?.contains(target) || mobileNavToggle?.contains(target)) {
            return;
        }

        closeMobileNav({ restoreFocus: false });
    });

    mobileNavMedia.addEventListener("change", (event) => {
        if (!event.matches) {
            closeMobileNav({ restoreFocus: false });
        }
    });

    window.addEventListener("pageshow", () => {
        closeMobileNav({ restoreFocus: false });
        // The gallery can change the same localStorage cart. When the browser
        // restores this page from the back/forward cache, storage events are not
        // fired, so refresh the in-memory cart here as well.
        state.cart = loadCart();
        state.customDishes = loadCustomDishes();
        if (state.menuLoaded) {
            reconcileCart();
        }
        updateCartUI();
        // A #section link must win over the restored scroll position.
        scheduleHashScroll();
    });

    window.addEventListener("load", scheduleHashScroll);


    menuList.addEventListener("click", handleMenuClick);

    if (menuFilters) {
        menuFilters.addEventListener("click", handleCategoryFilterClick);
    }

    if (menuSearchInput) {
        menuSearchInput.addEventListener("input", () => {
            state.searchQuery = menuSearchInput.value;
            syncMenuSearchClear();
            renderMenu();
        });

        menuSearchInput.addEventListener("keydown", (event) => {
            if (event.key === "Escape" && state.searchQuery !== "") {
                event.preventDefault();
                event.stopPropagation();
                clearMenuSearch({ focus: true });
                renderMenu();
            }
        });
    }

    if (menuSearchClear) {
        menuSearchClear.addEventListener("click", () => {
            clearMenuSearch({ focus: true });
            renderMenu();
        });
    }

    if (menuCustomAdd) {
        menuCustomAdd.addEventListener("click", () => {
            if (state.isCustomDishOpen) {
                closeCustomDishPanel();
            } else {
                openCustomDishPanel();
            }
        });
    }

    if (customDishClose) {
        customDishClose.addEventListener("click", () => closeCustomDishPanel());
    }

    if (customDishCancel) {
        customDishCancel.addEventListener("click", () => closeCustomDishPanel());
    }

    if (customDishForm) {
        customDishForm.addEventListener("submit", handleCustomDishSubmit);
    }

    if (customDishIngredientAdd) {
        customDishIngredientAdd.addEventListener("click", () => {
            if (!customDishIngredients) {
                return;
            }

            if (customDishIngredients.children.length >= CUSTOM_DISH_MAX_INGREDIENTS) {
                setCustomDishError("customDishErrorIngredientsLimit");
                return;
            }

            customDishIngredients.insertAdjacentHTML("beforeend", customIngredientRowHtml());
            customDishIngredients
                .lastElementChild
                ?.querySelector("[data-custom-ingredient-name]")
                ?.focus();
        });
    }

    if (customDishIngredients) {
        customDishIngredients.addEventListener("input", (event) => {
            const input = event.target.closest("[data-custom-ingredient-name]");
            if (!input) {
                return;
            }

            const row = input.closest("[data-custom-ingredient-row]");
            syncCustomIngredientSelection(row);
            renderIngredientSuggestions(row);
        });

        customDishIngredients.addEventListener("focusin", (event) => {
            const input = event.target.closest("[data-custom-ingredient-name]");
            if (!input) {
                return;
            }

            renderIngredientSuggestions(input.closest("[data-custom-ingredient-row]"));
        });

        customDishIngredients.addEventListener("focusout", (event) => {
            const row = event.target.closest("[data-custom-ingredient-row]");
            if (!row) {
                return;
            }

            window.setTimeout(() => {
                if (!row.isConnected) {
                    return;
                }

                const active = document.activeElement;
                const input = row.querySelector("[data-custom-ingredient-name]");
                const activeIsOption = active instanceof Element
                    && active.closest("[data-custom-ingredient-option]") !== null;
                if (active === input || activeIsOption) {
                    return;
                }

                hideIngredientSuggestions(row);
            }, 180);
        });

        customDishIngredients.addEventListener("keydown", (event) => {
            const input = event.target.closest("[data-custom-ingredient-name]");
            if (!input) {
                return;
            }

            const row = input.closest("[data-custom-ingredient-row]");
            const list = row?.querySelector("[data-custom-ingredient-suggestions]");
            if (!row || !list) {
                return;
            }

            if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                event.preventDefault();
                moveIngredientSuggestion(row, event.key === "ArrowDown" ? 1 : -1);
                return;
            }

            if (event.key === "Enter" && !list.hidden) {
                const options = Array.from(list.querySelectorAll("[data-custom-ingredient-option]"));
                if (options.length === 0) {
                    return;
                }

                event.preventDefault();
                const activeIndex = Number(row.dataset.activeSuggestion || "-1");
                selectIngredientSuggestion(row, options[activeIndex >= 0 ? activeIndex : 0]);
                return;
            }

            if (event.key === "Escape" && !list.hidden) {
                event.preventDefault();
                event.stopPropagation();
                hideIngredientSuggestions(row);
                return;
            }

            if (event.key === "Tab") {
                hideIngredientSuggestions(row);
            }
        });

        customDishIngredients.addEventListener("click", (event) => {
            const option = event.target.closest("[data-custom-ingredient-option]");
            if (option) {
                const row = option.closest("[data-custom-ingredient-row]");
                selectIngredientSuggestion(row, option);
                return;
            }

            const button = event.target.closest("[data-custom-ingredient-remove]");
            if (!button) {
                return;
            }

            const row = button.closest("[data-custom-ingredient-row]");
            if (!row) {
                return;
            }

            if (customDishIngredients.children.length <= 1) {
                row.querySelector("[data-custom-ingredient-name]").value = "";
                row.querySelector("[data-custom-ingredient-quantity]").value = "";
                row.dataset.ingredientId = "0";
                hideIngredientSuggestions(row);
                row.querySelector("[data-custom-ingredient-name]").focus();
                return;
            }

            row.remove();
        });
    }

    menuChoiceButtons.forEach((button) => {
        button.addEventListener("click", () => {
            selectMenu(button.dataset.menuChoice);
        });
    });

    if (menuSwitch) {
        menuSwitch.addEventListener("click", resetMenuSelection);
    }

    if (contactsList) {
        contactsList.addEventListener("click", (event) => {
            const button = event.target.closest("[data-contact-index]");
            if (!button) {
                return;
            }

            const contact = state.settings.contacts[Number(button.dataset.contactIndex)];
            if (!contact) {
                return;
            }

            copyContactValue(contact.value);
        });
    }

    cartClose.addEventListener("click", () => closeCart());
    cartBackdrop.addEventListener("click", () => closeCart());

    cartBody.addEventListener("click", (event) => {
        const customButton = event.target.closest("[data-custom-action]");
        if (customButton) {
            const customDishId = customButton.dataset.customDishId;
            const action = customButton.dataset.customAction;
            if (!customDishId) {
                return;
            }

            if (action === "increase") {
                changeCustomDishQuantity(customDishId, 1);
            } else if (action === "decrease") {
                changeCustomDishQuantity(customDishId, -1);
            } else if (action === "remove") {
                removeCustomDish(customDishId);
            } else if (action === "edit") {
                editCustomDish(customDishId);
                return;
            }

            const nextButton = cartBody.querySelector(
                `[data-custom-action="${action}"][data-custom-dish-id="${CSS.escape(customDishId)}"]`
            );
            (nextButton || cartClose).focus();
            return;
        }

        const button = event.target.closest("[data-cart-action]");
        if (!button) {
            return;
        }

        const action = button.dataset.cartAction;

        if (action === "retry") {
            reloadDishes();
            return;
        }

        if (action === "go-menu") {
            closeCart();
            if (state.activeMenu) {
                scrollToMenu();
            } else {
                scrollToMenuChoice();
            }
            return;
        }

        const dishId = Number(button.dataset.dishId);
        if (!dishId) {
            return;
        }

        if (action === "increase") {
            changeQuantity(dishId, 1);
        } else if (action === "decrease") {
            changeQuantity(dishId, -1);
        } else if (action === "remove") {
            removeFromCart(dishId);
        }

        const nextButton = cartBody.querySelector(
            `[data-cart-action="${action}"][data-dish-id="${dishId}"]`
        );

        (nextButton || cartClose).focus();
    });

    cartFoot.addEventListener("click", (event) => {
        const button = event.target.closest("[data-cart-action]");
        if (button && button.dataset.cartAction === "checkout") {
            openCheckout();
        }
    });

    checkoutBackdrop.addEventListener("click", () => closeCheckout());
    checkoutClose.addEventListener("click", () => closeCheckout());

    checkoutBack.addEventListener("click", () => {
        closeCheckout({ restoreFocus: false });
        openCart();
    });

    checkoutForm.addEventListener("submit", handleCheckoutSubmit);

    customerName.addEventListener("input", () => {
        state.checkoutDraft.name = customerName.value;
        clearFieldError(customerName, nameError);
    });

    customerPhone.addEventListener("input", () => {
        state.checkoutDraft.phone = customerPhone.value;
        clearFieldError(customerPhone, phoneError);
    });

    customerComment.addEventListener("input", () => {
        state.checkoutDraft.comment = customerComment.value;
    });

    buyerOptions.forEach((option) => {
        option.addEventListener("change", () => {
            if (!option.checked) {
                return;
            }
            state.checkoutDraft.buyer = option.value;
            clearFieldError(null, buyerError);
            buyerOptions.forEach((item) => item.removeAttribute("aria-invalid"));
        });
    });

    document.addEventListener("keydown", (event) => {
        if (event.key !== "Escape") {
            return;
        }

        if (isMobileNavOpen()) {
            event.preventDefault();
            closeMobileNav();
        } else if (state.isCheckoutOpen) {
            event.preventDefault();
            closeCheckout();
        } else if (state.isCustomDishOpen) {
            event.preventDefault();
            closeCustomDishPanel();
        } else if (state.isCartOpen) {
            event.preventDefault();
            closeCart();
        }
    });

    window.addEventListener("storage", (event) => {
        if (event.key === CUSTOM_DISHES_STORAGE_KEY) {
            state.customDishes = loadCustomDishes();
            updateCartUI();
            return;
        }
        if (event.key !== CART_STORAGE_KEY) {
            return;
        }

        state.cart = loadCart();

        if (state.menuLoaded) {
            reconcileCart();
        }

        updateCartUI();
    });
}

async function init() {
    state.cart = loadCart();
    state.customDishes = loadCustomDishes();
    initPhoneInput();
    applyStaticCopy();

    // The welcome block is normally replaced by /api/settings. Apply the
    // built-in copy for the detected language first so a Spanish visitor never
    // sees the Russian fallback markup while that request is in flight.
    if (!state.settings.heroCopy) {
        state.settings.heroCopy = defaultHeroCopy();
        updateHeroCopy();
    }

    if (window.FoodServiceLangBoot) {
        window.FoodServiceLangBoot.reveal();
    }

    // Bind the language switch before loading settings so a manual choice can
    // still be saved if the settings request is slow or unavailable.
    langCore.bind("[data-lang-option]", async (language) => {
        if (language === currentLanguage) {
            return;
        }

        const switchId = ++languageSwitchId;
        const scrollPosition = currentScrollPosition();

        currentLanguage = language;
        langCore.applyDocument(language);
        applyStaticCopy();

        // Filter names are localized by the public API. Reload them in the
        // selected language without touching the cart, the active menu or the
        // active filter. Dish names, descriptions and ingredient names come
        // from the public catalog and are refreshed the same way; the cart
        // keeps only dish IDs and quantities, so it is never rewritten here.
        const updates = [
            loadSettings(language, { preserveScroll: true }),
            refreshCatalogAndMenu(language),
            loadIngredients(language)
        ];
        if (state.activeMenu) {
            updates.push(loadCategories(state.activeMenu, language));
        }

        await Promise.all(updates);

        // Only the latest switch restores the position, so quick RU/ES clicks
        // cannot move the page back to an older offset.
        if (switchId === languageSwitchId) {
            restoreScrollPosition(scrollPosition);
        }
    });

    await loadSettings();
    updateCartUI();
    bindEvents();
    updateMenuChoiceUI();
    renderMenuHeading();
    renderMenuPlaceholder();
    scheduleHashScroll();
    loadCatalog();
    loadIngredients();
}

init();
