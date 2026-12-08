"use strict";

const DEFAULT_BRAND_NAME = "Tatiana al sabor";
const cartCore = window.FoodServiceCart;
const CART_STORAGE_KEY = cartCore.key;
const langCore = window.FoodServiceLang;
const CHECKOUT_NAME_MAX_LENGTH = 100;

// Static gallery chrome only. The wording mirrors the home page labels in
// menu.js so navigation and footer stay identical on both pages. The selected
// language itself comes from the shared lang-core.js storage.
const GALLERY_TEXT = {
    ru: {
        navMenu: "Меню",
        navGallery: "Галерея",
        navContacts: "Контакты",
        navCoverage: "Зоны работы",
        navHowItWorks: "Как это работает",
        navCart: "Корзина",
        installApp: "Установить приложение",
        videoBadge: "Видео",
        viewGrid: "Сетка",
        viewList: "Список",
        unitG: "г",
        priceOnRequest: "Стоимость уточняется",
        footerTagline: "Домашняя кухня с понятным составом и аккуратной подачей.",
        footerOrders: "Заказы принимаются на сайте.",
        footerMenu: "К меню",
        cartGoMenu: "Перейти к меню",
        cartSubmit: "Отправить",
        cartEyebrow: "Ваш заказ",
        cartTitle: "Корзина",
        cartPricePerPortion: "за порцию",
        cartTotalPortions: "Всего порций",
        portionOne: "порция",
        portionFew: "порции",
        portionMany: "порций",
        cartRemove: "Удалить",
        cartFootHintPrices: "Стоимость и наличие проверим при отправке заказа.",
        cartFootHint: "Наличие проверим при отправке заказа.",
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
        pageTitle: "Галерея мероприятий — Tatiana al sabor",
        pageDescription: "Фотографии банкетов, свадеб и праздников, которые мы оформили. Галерея мероприятий Tatiana al sabor.",
        skipToGallery: "Перейти к галерее",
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
        galleryViewGroup: "Режим отображения галереи",
        galleryLightbox: "Просмотр галереи",
        lightboxClose: "Закрыть просмотр",
        lightboxPrev: "Предыдущий элемент",
        lightboxNext: "Следующий элемент",
        lightboxPlay: "Воспроизвести видео",
        videoUnsupported: "Этот браузер не поддерживает формат видео. Попробуйте Safari на iPhone или Mac.",
        noscript: "Для просмотра галереи включите JavaScript.",
        backHome: "на главную",
        galleryLoading: "Загружаем галерею…",
        galleryLoadError: "Не удалось загрузить галерею. Обновите страницу и попробуйте ещё раз.",
        galleryEmpty: "Фотографии и видео мероприятий скоро появятся здесь.",
        videoEvent: "Видео мероприятия",
        photoEvent: "Фотография мероприятия",
        openVideo: "Открыть видео",
        open: "Открыть",
        counter: "{current} из {total}",
        cartClose: "Закрыть корзину",
        cartLoadingTitle: "Загружаем меню",
        cartLoadingText: "Это займёт несколько секунд.",
        cartUnavailableTitle: "Меню недоступно",
        cartUnavailableText: "Не удалось загрузить блюда. Проверьте соединение и попробуйте снова.",
        retry: "Повторить",
        dishFallback: "Блюдо",
        dishQuantityAria: "Количество блюда «{name}»",
        decreaseDishAria: "Уменьшить количество «{name}»",
        increaseDishAria: "Увеличить количество «{name}»",
        galleryEyebrow: "Наши мероприятия",
        galleryTitle: "Вкусные",
        galleryTitleAccent: "воспоминания",
        galleryLead: "Свадьбы, дни рождения и юбилеи, для которых мы готовили и накрывали столы. Нажмите на фотографию, чтобы рассмотреть её крупнее."
    },
    es: {
        navMenu: "Menú",
        navGallery: "Galería",
        navContacts: "Contactos",
        navCoverage: "Zonas de cobertura",
        navHowItWorks: "Cómo funciona",
        navCart: "Carrito",
        installApp: "Instalar la aplicación",
        videoBadge: "Video",
        viewGrid: "Grilla",
        viewList: "Lista",
        unitG: "g",
        priceOnRequest: "Precio a consultar",
        footerTagline: "Cocina casera con una composición clara y una presentación cuidada.",
        footerOrders: "Los pedidos se realizan en el sitio web.",
        footerMenu: "Ir al menú",
        cartGoMenu: "Ir al menú",
        cartSubmit: "Enviar",
        cartEyebrow: "Tu pedido",
        cartTitle: "Carrito",
        cartPricePerPortion: "por porción",
        cartTotalPortions: "Total de porciones",
        portionOne: "porción",
        portionFew: "porciones",
        portionMany: "porciones",
        cartRemove: "Eliminar",
        cartFootHintPrices: "Verificaremos el precio y la disponibilidad al enviar el pedido.",
        cartFootHint: "Confirmaremos la disponibilidad al enviar el pedido.",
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
        pageTitle: "Galería de eventos — Tatiana al sabor",
        pageDescription: "Fotografías de banquetes, bodas y celebraciones que organizamos. Galería de eventos de Tatiana al sabor.",
        skipToGallery: "Ir a la galería",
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
        galleryViewGroup: "Modo de visualización de la galería",
        galleryLightbox: "Ver galería",
        lightboxClose: "Cerrar la vista",
        lightboxPrev: "Elemento anterior",
        lightboxNext: "Elemento siguiente",
        lightboxPlay: "Reproducir video",
        videoUnsupported: "Este navegador no admite el formato de video. Probá Safari en iPhone o Mac.",
        noscript: "Activá JavaScript para ver la galería.",
        backHome: "al inicio",
        galleryLoading: "Cargando la galería…",
        galleryLoadError: "No se pudo cargar la galería. Actualizá la página e intentá de nuevo.",
        galleryEmpty: "Las fotos y videos de eventos aparecerán aquí pronto.",
        videoEvent: "Video del evento",
        photoEvent: "Fotografía del evento",
        openVideo: "Abrir video",
        open: "Abrir",
        counter: "{current} de {total}",
        cartClose: "Cerrar el carrito",
        cartLoadingTitle: "Cargando el menú",
        cartLoadingText: "Tardará unos segundos.",
        cartUnavailableTitle: "Menú no disponible",
        cartUnavailableText: "No se pudieron cargar los platos. Revisá la conexión e intentá de nuevo.",
        retry: "Reintentar",
        dishFallback: "Plato",
        dishQuantityAria: "Cantidad del plato «{name}»",
        decreaseDishAria: "Reducir la cantidad de «{name}»",
        increaseDishAria: "Aumentar la cantidad de «{name}»",
        galleryEyebrow: "Nuestros eventos",
        galleryTitle: "Deliciosos",
        galleryTitleAccent: "recuerdos",
        galleryLead: "Bodas, cumpleaños y aniversarios para los que preparamos la comida y armamos las mesas. Elegí una fotografía para verla más de cerca."
    }
};

let currentLanguage = langCore.current();
langCore.applyDocument(currentLanguage);

function galleryText(key) {
    const dictionary = GALLERY_TEXT[currentLanguage] || GALLERY_TEXT.ru;
    return dictionary[key] ?? GALLERY_TEXT.ru[key] ?? "";
}

function galleryTextWith(key, replacements = {}) {
    return Object.entries(replacements).reduce(
        (text, [name, value]) => text.replaceAll(`{${name}}`, value),
        galleryText(key)
    );
}

function defaultGalleryCopy() {
    return {
        eyebrow: galleryText("galleryEyebrow"),
        title: galleryText("galleryTitle"),
        title_accent: galleryText("galleryTitleAccent"),
        lead: galleryText("galleryLead")
    };
}

function phoneLabels() {
    return {
        search: galleryText("checkoutCountrySearch"),
        popular: galleryText("checkoutCountryPopular"),
        all: galleryText("checkoutCountryAll"),
        noResults: galleryText("checkoutCountryNoResults"),
        selectCountry: galleryText("checkoutCountrySelect")
    };
}

// The international phone component keeps its own country list and formatting
// state. It is created once so closing the checkout does not lose the selected
// country or the typed draft.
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

const galleryGrid = document.querySelector("#gallery-grid");
const galleryStatus = document.querySelector("#gallery-status");
const galleryViewButtons = document.querySelectorAll("[data-gallery-view]");
const lightbox = document.querySelector("#gallery-lightbox");
const lightboxImage = document.querySelector("[data-lightbox-image]");
const lightboxVideo = document.querySelector("[data-lightbox-video]");
const lightboxPlay = document.querySelector("[data-lightbox-play]");
const lightboxVideoError = document.querySelector("[data-lightbox-video-error]");
const lightboxCaption = document.querySelector("[data-lightbox-caption]");
const lightboxCounter = document.querySelector("[data-lightbox-counter]");
const lightboxClose = document.querySelector("[data-lightbox-close]");
const lightboxPrev = document.querySelector("[data-lightbox-prev]");
const lightboxNext = document.querySelector("[data-lightbox-next]");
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
const cartOpenButtons = document.querySelectorAll("[data-open-cart]");
const mobileNav = document.querySelector("#mobile-nav");
const mobileNavToggle = document.querySelector("[data-mobile-nav-toggle]");
const mobileNavClose = document.querySelector("[data-mobile-nav-close]");
const mobileNavLinks = document.querySelectorAll("[data-mobile-nav-link]");
const mobileNavMedia = window.matchMedia("(max-width: 760px)");

const state = {
    photos: [],
    index: -1,
    lastFocus: null,
    touchStartX: 0,
    touchStartY: 0,
    cart: [],
    dishIndex: new Map(),
    catalogLoaded: false,
    catalogLoading: false,
    catalogError: null,
    isCartOpen: false,
    isCheckoutOpen: false,
    isSubmitting: false,
    checkoutDraft: {
        name: "",
        phone: "",
        buyer: "",
        comment: ""
    },
    showPrices: true,
    currency: "RUB"
};

let phoneInput = null;
let lastCartTrigger = null;
let lastCheckoutTrigger = null;
let brandingRequestId = 0;
let catalogRequestId = 0;

function isVideoItem(item) {
    return Boolean(item && item.kind === "video" && item.video_url);
}

function escapeHtml(value) {
    return String(value ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

function toast(message, type = "info") {
    if (!toastStack) {
        return;
    }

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

function normalizeBrandName(value) {
    const name = String(value ?? "").trim();
    return name || DEFAULT_BRAND_NAME;
}

function readCopyField(source, key) {
    return source && typeof source[key] === "string" ? source[key] : "";
}

// The gallery title block mirrors the home page welcome block: the public API
// returns effective texts, where an empty string means the administrator
// intentionally hid that element. Text is always assigned via textContent so
// the stored values can never inject markup.
function applyGalleryCopy(value) {
    if (!value || typeof value !== "object") {
        return;
    }

    const eyebrowText = readCopyField(value, "eyebrow");
    const titleText = readCopyField(value, "title");
    const titleAccentText = readCopyField(value, "title_accent");
    const leadText = readCopyField(value, "lead");

    const eyebrow = document.querySelector("[data-gallery-eyebrow]");
    if (eyebrow) {
        eyebrow.textContent = eyebrowText;
        eyebrow.hidden = eyebrowText === "";
    }

    const title = document.querySelector("[data-gallery-title]");
    if (title) {
        const main = Array.from(title.childNodes).find(
            (node) => node.nodeType === Node.TEXT_NODE && node.nodeValue.trim() !== ""
        );
        const accent = title.querySelector("em");
        const hasTitle = titleText !== "";
        const hasAccent = titleAccentText !== "";

        if (main) {
            // Both title parts share one line, so a separating space is needed
            // only when they are shown together.
            main.nodeValue = hasTitle
                ? (hasAccent ? `${titleText} ` : titleText)
                : "";
        }
        if (accent) {
            accent.textContent = titleAccentText;
            accent.hidden = !hasAccent;
        }
        title.hidden = !hasTitle && !hasAccent;
    }

    const lead = document.querySelector("[data-gallery-lead]");
    if (lead) {
        lead.textContent = leadText;
        lead.hidden = leadText === "";
    }

    // When every title element is hidden, hide the wrapper as well so no empty
    // margin remains above the gallery toolbar.
    const head = document.querySelector("[data-gallery-head]");
    if (head) {
        head.hidden = eyebrowText === ""
            && titleText === ""
            && titleAccentText === ""
            && leadText === "";
    }
}

// The checkout modal lives in gallery.html, so its labels, placeholders and
// the hint are updated here instead of being re-rendered. Form values are never
// touched, which keeps the visitor's draft while the language changes.
function applyCheckoutCopy() {
    if (checkoutEyebrow) {
        checkoutEyebrow.textContent = galleryText("checkoutEyebrow");
    }
    if (checkoutTitle) {
        checkoutTitle.textContent = galleryText("checkoutTitle");
    }
    if (checkoutClose) {
        checkoutClose.setAttribute("aria-label", galleryText("checkoutClose"));
    }
    if (customerNameLabel) {
        customerNameLabel.textContent = galleryText("checkoutNameLabel");
    }
    if (customerName) {
        customerName.placeholder = galleryText("checkoutNamePlaceholder");
    }
    if (customerPhoneLabel) {
        customerPhoneLabel.textContent = galleryText("checkoutPhoneLabel");
    }
    if (customerPhone) {
        customerPhone.placeholder = galleryText("checkoutPhonePlaceholder");
    }
    if (phoneInput) {
        phoneInput.setLanguage(currentLanguage);
        phoneInput.setLabels(phoneLabels());
    }
    if (buyerLegend) {
        buyerLegend.textContent = galleryText("checkoutBuyerLabel");
    }
    if (buyerSelfLabel) {
        buyerSelfLabel.textContent = galleryText("checkoutBuyerSelf");
    }
    if (buyerCompanyLabel) {
        buyerCompanyLabel.textContent = galleryText("checkoutBuyerCompany");
    }
    if (buyerWarning) {
        buyerWarning.textContent = galleryText("checkoutBuyerWarning");
    }
    if (customerCommentLabel) {
        customerCommentLabel.textContent = galleryText("checkoutCommentLabel");
    }
    if (customerComment) {
        customerComment.placeholder = galleryText("checkoutCommentPlaceholder");
    }
    if (checkoutBack) {
        checkoutBack.textContent = galleryText("checkoutBack");
    }
    if (checkoutSubmit) {
        checkoutSubmit.textContent = galleryText(
            state.isSubmitting ? "checkoutSubmitting" : "checkoutSubmit"
        );
    }
    if (checkoutHint) {
        checkoutHint.textContent = galleryText(
            showPrices() ? "checkoutHintPrices" : "checkoutHintNoPrices"
        );
    }

    // Re-translate visible checkout errors in place; the entered form values
    // stay untouched.
    [nameError, phoneError, buyerError, checkoutError].forEach((element) => {
        if (element && !element.hidden && element.dataset.textKey) {
            element.textContent = galleryText(element.dataset.textKey);
        }
    });

    if (state.isCheckoutOpen) {
        renderCheckoutSummary();
    }
}

// Localizes only fixed interface labels. Gallery photos, videos and their
// descriptions are user content and are never touched here.
function applyStaticCopy() {
    document.title = galleryText("pageTitle");
    const pageDescription = document.querySelector('meta[name="description"]');
    if (pageDescription) {
        pageDescription.setAttribute("content", galleryText("pageDescription"));
    }

    const navLabels = [
        ["/#menu", galleryText("navMenu")],
        ["/gallery", galleryText("navGallery")],
        ["/#contacts", galleryText("navContacts")],
        ["/coverage", galleryText("navCoverage")],
        ["/#how-it-works", galleryText("navHowItWorks")]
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
        label.textContent = galleryText("navCart");
    });

    const cartEyebrow = document.querySelector("#cart-drawer .cart-head .eyebrow");
    if (cartEyebrow) {
        cartEyebrow.textContent = galleryText("cartEyebrow");
    }

    const cartTitle = document.querySelector("#cart-title");
    if (cartTitle) {
        cartTitle.textContent = galleryText("cartTitle");
    }

    applyCheckoutCopy();

    const viewLabels = {
        grid: galleryText("viewGrid"),
        list: galleryText("viewList")
    };
    galleryViewButtons.forEach((button) => {
        const label = button.querySelector("span");
        if (label && viewLabels[button.dataset.galleryView]) {
            label.textContent = viewLabels[button.dataset.galleryView];
        }
    });

    // Keep already rendered video cards localized when the visitor switches
    // language; the cards themselves and their media are left untouched.
    document.querySelectorAll(".gallery-video-badge").forEach((badge) => {
        badge.textContent = galleryText("videoBadge");
    });

    const footerTagline = document.querySelector(".footer-brand p");
    if (footerTagline) {
        footerTagline.textContent = galleryText("footerTagline");
    }

    const footerOrders = document.querySelector(".footer-meta p");
    if (footerOrders) {
        footerOrders.textContent = galleryText("footerOrders");
    }

    const footerMenu = document.querySelector('.footer-meta a[href="/#menu"]');
    if (footerMenu) {
        footerMenu.textContent = galleryText("footerMenu");
    }

    // Keep an already open cart localized when the visitor switches language.
    // Only the labels are redrawn; the stored cart contents stay untouched.
    if (state.isCartOpen) {
        renderCartDrawer();
    }

    document.querySelectorAll("[data-i18n]").forEach((element) => {
        element.textContent = galleryText(element.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-aria-label]").forEach((element) => {
        element.setAttribute("aria-label", galleryText(element.dataset.i18nAriaLabel));
    });

    if (mobileNavToggle) {
        mobileNavToggle.setAttribute(
            "aria-label",
            galleryText(isMobileNavOpen() ? "navClose" : "navOpen")
        );
    }
}

function latestStoredLanguage() {
    try {
        const stored = langCore.normalize(localStorage.getItem(langCore.key));
        if (stored) {
            return stored;
        }
    } catch (error) {
        // Storage may be unavailable; lang-core keeps the last active choice.
    }

    return langCore.current();
}

function syncLanguage() {
    const language = latestStoredLanguage();
    if (language === currentLanguage) {
        return;
    }

    currentLanguage = language;
    langCore.applyDocument(language);
    applyStaticCopy();
    applyGalleryCopy(defaultGalleryCopy());
    loadBranding(language);
    loadCartCatalog(language);
}

function updateCartCounters() {
    const count = state.cart.reduce((total, item) => {
        const quantity = Number(item && item.quantity);
        return Number.isInteger(quantity) && quantity > 0 ? total + quantity : total;
    }, 0);

    document.querySelectorAll("[data-cart-count]").forEach((counter) => {
        counter.textContent = String(count);
    });
}

function getDish(dishId) {
    return state.dishIndex.get(dishId) || null;
}

function getCartDetails() {
    return cartCore.cartDetails(state.cart, getDish);
}

function showPrices() {
    return state.showPrices !== false;
}

function hasPrice(value) {
    return cartCore.hasPrice(value);
}

function formatMoney(value) {
    return cartCore.formatMoney(value, state.currency, currentLanguage);
}

function formatPrice(value) {
    return cartCore.formatPrice(
        value,
        state.currency,
        galleryText("priceOnRequest"),
        currentLanguage
    );
}

function persistCart() {
    state.cart = cartCore.normalizeCart(state.cart);
    cartCore.writeCart(state.cart);
}

function reconcileCart() {
    if (!state.catalogLoaded) {
        return;
    }

    const availableIds = new Set(state.dishIndex.keys());
    const before = state.cart.length;

    state.cart = state.cart.filter((item) => availableIds.has(item.dishId));

    if (state.cart.length !== before) {
        persistCart();
        updateCartCounters();
    }
}

async function loadCartCatalog(language = currentLanguage) {
    const requestId = ++catalogRequestId;
    state.catalogLoading = true;
    state.catalogError = null;

    if (state.isCartOpen) {
        renderCartDrawer();
    }

    try {
        const response = await fetch(
            `/api/dishes?lang=${encodeURIComponent(language)}`,
            { cache: "no-store" }
        );
        if (!response.ok) {
            throw new Error(`Ошибка ${response.status}`);
        }

        const dishes = await response.json();
        if (!Array.isArray(dishes)) {
            throw new Error("Некорректный ответ сервера");
        }

        // A slower response for a previous language must not replace the
        // catalogue that belongs to the language selected last.
        if (requestId !== catalogRequestId) {
            return;
        }

        state.dishIndex = new Map();

        for (const dish of dishes) {
            const dishId = Number(dish && dish.id);
            if (Number.isInteger(dishId) && dishId > 0) {
                state.dishIndex.set(dishId, dish);
            }
        }

        state.catalogLoaded = true;
        reconcileCart();
    } catch (error) {
        if (requestId === catalogRequestId) {
            state.catalogError = error;
        }
    } finally {
        if (requestId === catalogRequestId) {
            state.catalogLoading = false;

            if (state.isCartOpen) {
                renderCartDrawer();
            }
        }
    }
}

function cartItemHtml(item) {
    const dish = item.dish;
    const dishName = String(dish.name || "").trim() || galleryText("dishFallback");
    const metaParts = [];

    if (showPrices() && hasPrice(dish.price)) {
        metaParts.push(`${formatMoney(dish.price)} ${galleryText("cartPricePerPortion")}`);
    }
    if (Number(dish.weight_grams) > 0) {
        metaParts.unshift(`${dish.weight_grams} ${galleryText("unitG")}`);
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
                <h3 class="cart-item-title">${escapeHtml(dishName)}</h3>
                ${metaHtml}
                ${lineTotalHtml}
            </div>

            <div class="cart-item-controls">
                <div class="quantity-control" aria-label="${escapeHtml(galleryTextWith("dishQuantityAria", { name: dishName }))}">
                    <button
                        class="quantity-button"
                        type="button"
                        data-cart-action="decrease"
                        data-dish-id="${dish.id}"
                        aria-label="${escapeHtml(galleryTextWith("decreaseDishAria", { name: dishName }))}"
                    >−</button>
                    <span class="quantity-value">${item.quantity}</span>
                    <button
                        class="quantity-button"
                        type="button"
                        data-cart-action="increase"
                        data-dish-id="${dish.id}"
                        aria-label="${escapeHtml(galleryTextWith("increaseDishAria", { name: dishName }))}"
                    >+</button>
                </div>

                <button
                    class="cart-remove"
                    type="button"
                    data-cart-action="remove"
                    data-dish-id="${dish.id}"
                >${galleryText("cartRemove")}</button>
            </div>
        </div>
    `;
}

function renderCartDrawer() {
    if (!state.catalogLoaded) {
        if (state.catalogLoading) {
            cartBody.innerHTML = `
                <div class="cart-empty">
                    <div class="cart-empty-icon" aria-hidden="true">⏳</div>
                    <h3>${escapeHtml(galleryText("cartLoadingTitle"))}</h3>
                    <p>${escapeHtml(galleryText("cartLoadingText"))}</p>
                </div>
            `;
            cartFoot.innerHTML = "";
            return;
        }

        cartBody.innerHTML = `
            <div class="cart-empty">
                <div class="cart-empty-icon" aria-hidden="true">🍽️</div>
                <h3>${escapeHtml(galleryText("cartUnavailableTitle"))}</h3>
                <p>${escapeHtml(galleryText("cartUnavailableText"))}</p>
                <button class="button button-ghost" type="button" data-cart-action="retry">${escapeHtml(galleryText("retry"))}</button>
            </div>
        `;
        cartFoot.innerHTML = "";
        return;
    }

    const details = getCartDetails();

    if (details.items.length === 0) {
        cartBody.innerHTML = `
            <div class="cart-empty">
                <div class="cart-empty-icon" aria-hidden="true">🌿</div>
                <h3>${galleryText("cartEmptyTitle")}</h3>
                <p>${galleryText("cartEmptyText")}</p>
                <a class="button button-ghost" href="/#menu">${galleryText("cartGoMenu")}</a>
            </div>
        `;
        cartFoot.innerHTML = "";
        return;
    }

    cartBody.innerHTML = details.items.map(cartItemHtml).join("");

    cartFoot.innerHTML = `
        <div class="cart-total">
            <span class="cart-total-label">${galleryText("cartTotalPortions")}: ${details.totalQuantity}</span>
            ${showPrices() ? `<span class="cart-total-value">${formatPrice(details.total)}</span>` : ""}
        </div>
        <button class="button button-primary" type="button" data-cart-action="checkout">
            ${galleryText("cartSubmit")}
        </button>
        <p class="cart-foot-hint">${
            showPrices()
                ? galleryText("cartFootHintPrices")
                : galleryText("cartFootHint")
        }</p>
    `;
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

function portionCountLabel(count) {
    const noun = currentLanguage === "es"
        ? galleryText(count === 1 ? "portionOne" : "portionMany")
        : plural(count, galleryText("portionOne"), galleryText("portionFew"), galleryText("portionMany"));

    return `${count} ${noun}`;
}

function renderCheckoutSummary() {
    const details = getCartDetails();

    if (details.items.length === 0) {
        checkoutSummary.innerHTML = `<p class="checkout-summary-title">${escapeHtml(galleryText("checkoutEmpty"))}</p>`;
        return;
    }

    const portionLabel = portionCountLabel(details.totalQuantity);

    checkoutSummary.innerHTML = `
        <p class="checkout-summary-title">
            ${escapeHtml(galleryText("checkoutSummaryTitle"))} · ${portionLabel}
        </p>
        <ul class="checkout-summary-list">
            ${details.items.map((item) => `
                <li class="checkout-summary-row">
                    <span>${escapeHtml(item.dish.name)} × ${item.quantity}</span>
                    ${showPrices() ? `<strong>${formatPrice(item.lineTotal)}</strong>` : ""}
                </li>
            `).join("")}
        </ul>
        ${showPrices() ? `
            <div class="checkout-summary-total">
                <span>${escapeHtml(galleryText("checkoutTotal"))}</span>
                <span>${formatPrice(details.total)}</span>
            </div>
        ` : ""}
    `;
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
        errorElement.textContent = galleryText(textKey);
    }
    if (input) {
        input.setAttribute("aria-invalid", "true");
    }
}

function setCheckoutError(textKey) {
    checkoutError.hidden = false;
    checkoutError.dataset.textKey = textKey;
    checkoutError.textContent = galleryText(textKey);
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
    checkoutSubmit.textContent = galleryText(
        submitting ? "checkoutSubmitting" : "checkoutSubmit"
    );
}

function syncScrollLock() {
    document.body.classList.toggle(
        "no-scroll",
        state.isCartOpen || state.isCheckoutOpen || !lightbox.hidden
    );
}

function openCheckout() {
    if (state.cart.length === 0) {
        toast(galleryText("checkoutToastEmpty"), "error");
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
        const target = lastCheckoutTrigger && lastCheckoutTrigger.isConnected
            ? lastCheckoutTrigger
            : document.querySelector(".site-nav [data-open-cart]");
        target?.focus();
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

    if (state.cart.length === 0) {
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
                await loadCartCatalog();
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
        state.checkoutDraft = { name: "", phone: "", buyer: "", comment: "" };
        persistCart();
        updateCartCounters();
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

function changeQuantity(dishId, delta) {
    const item = state.cart.find((entry) => entry.dishId === dishId);
    if (!item) {
        return;
    }

    item.quantity += delta;

    if (item.quantity <= 0) {
        state.cart = state.cart.filter((entry) => entry.dishId !== dishId);
    }

    persistCart();
    updateCartCounters();
    renderCartDrawer();
}

function removeFromCart(dishId) {
    state.cart = state.cart.filter((entry) => entry.dishId !== dishId);
    persistCart();
    updateCartCounters();
    renderCartDrawer();
}

function openCart() {
    if (!cartDrawer) {
        return;
    }

    const active = document.activeElement;
    lastCartTrigger = active instanceof HTMLElement
        ? (mobileNav && mobileNav.contains(active) ? mobileNavToggle : active)
        : null;

    state.isCartOpen = true;
    cartDrawer.hidden = false;
    cartBackdrop.hidden = false;

    if (!state.catalogLoaded && !state.catalogLoading && !state.catalogError) {
        loadCartCatalog();
    }

    renderCartDrawer();
    syncScrollLock();
    cartClose.focus();
}

function closeCart({ restoreFocus = true } = {}) {
    if (!state.isCartOpen) {
        return;
    }

    state.isCartOpen = false;
    cartDrawer.hidden = true;
    cartBackdrop.hidden = true;
    syncScrollLock();

    if (restoreFocus && lastCartTrigger && lastCartTrigger.isConnected) {
        lastCartTrigger.focus();
    }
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
        galleryText(open ? "navClose" : "navOpen")
    );

    if (open) {
        mobileNavClose?.focus();
    } else if (restoreFocus && mobileNavMedia.matches) {
        mobileNavToggle.focus();
    }
}

function closeMobileNav(options = {}) {
    if (!isMobileNavOpen()) {
        return;
    }
    setMobileNavState(false, options);
}

function setGalleryView(view) {
    const nextView = view === "list" ? "list" : "grid";
    galleryGrid.classList.toggle("is-list", nextView === "list");

    galleryViewButtons.forEach((button) => {
        const active = button.dataset.galleryView === nextView;
        button.setAttribute("aria-pressed", active ? "true" : "false");
    });
}

async function loadBranding(language = currentLanguage) {
    const requestId = ++brandingRequestId;
    let brandName = DEFAULT_BRAND_NAME;
    let logoUrl = "";
    let showLogo = false;

    try {
        const response = await fetch(
            `/api/settings?lang=${encodeURIComponent(language)}`,
            { cache: "no-store" }
        );
        if (response.ok) {
            const data = await response.json();
            // A slower response for a previous language must not overwrite the
            // gallery title block of the language selected last.
            if (requestId !== brandingRequestId) {
                return;
            }
            brandName = normalizeBrandName(data.brand_name);
            logoUrl = typeof data.logo_url === "string" ? data.logo_url : "";
            showLogo = data.show_logo === true && logoUrl !== "";
            state.showPrices = data.show_prices !== false;
            state.currency = cartCore.normalizeCurrency(data.currency);
            applyGalleryCopy(data.gallery_copy);
        } else if (requestId !== brandingRequestId) {
            return;
        }
    } catch (error) {
        // The gallery still works with the default brand if settings fail.
    }

    applyCheckoutCopy();

    document.querySelectorAll("[data-brand-name]").forEach((element) => {
        element.textContent = brandName;
        element.title = brandName;
    });

    const brandLink = document.querySelector("[data-brand-link]");
    if (brandLink) {
        brandLink.setAttribute("aria-label", `${brandName} — ${galleryText("backHome")}`);
    }

    const mark = document.querySelector("[data-brand-mark]");
    const image = mark ? mark.querySelector("[data-brand-logo]") : null;
    if (!mark || !image) {
        return;
    }

    image.addEventListener("error", () => {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
    }, { once: true });

    if (!showLogo) {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
        return;
    }

    image.src = logoUrl;
    image.hidden = false;
    mark.hidden = false;
}

function removeEmptyState() {
    const existingEmpty = document.querySelector(".gallery-empty");
    if (existingEmpty) {
        existingEmpty.remove();
    }
}

function renderPhotos() {
    galleryGrid.innerHTML = "";
    galleryGrid.setAttribute("aria-busy", "false");
    removeEmptyState();

    if (state.photos.length === 0) {
        galleryGrid.hidden = true;
        galleryStatus.classList.remove("is-error");
        galleryStatus.textContent = "";
        const empty = document.createElement("div");
        empty.className = "gallery-empty";
        empty.textContent = galleryText("galleryEmpty");
        galleryGrid.after(empty);
        return;
    }

    galleryGrid.hidden = false;

    state.photos.forEach((photo, index) => {
        const video = isVideoItem(photo);
        const description = String(photo.description || "").trim();
        const fallbackLabel = video
            ? `${galleryText("videoEvent")} ${index + 1}`
            : `${galleryText("photoEvent")} ${index + 1}`;
        const label = description || fallbackLabel;

        const card = document.createElement("button");
        card.type = "button";
        card.className = "gallery-card";
        card.classList.toggle("is-video", video);
        card.classList.toggle("has-caption", Boolean(description));
        card.dataset.galleryIndex = String(index);
        card.setAttribute(
            "aria-label",
            video ? `${galleryText("openVideo")}: ${label}` : `${galleryText("open")}: ${label}`
        );

        const image = document.createElement("img");
        image.className = "gallery-card-image";
        // Videos expose their poster in url as well; the original video is
        // never referenced by a gallery card.
        image.src = video ? (photo.poster_url || photo.url) : photo.url;
        image.alt = label;
        image.loading = index < 4 ? "eager" : "lazy";
        image.decoding = "async";
        card.appendChild(image);

        if (video) {
            const badge = document.createElement("span");
            badge.className = "gallery-video-badge";
            badge.textContent = galleryText("videoBadge");
            card.appendChild(badge);

            const play = document.createElement("span");
            play.className = "gallery-card-play";
            play.dataset.galleryPlay = "true";
            play.setAttribute("aria-hidden", "true");
            play.textContent = "▶";
            card.appendChild(play);
        }

        if (description) {
            const caption = document.createElement("span");
            caption.className = "gallery-card-caption";
            caption.textContent = description;
            card.appendChild(caption);
        }

        galleryGrid.appendChild(card);
    });
}

async function loadGallery() {
    galleryGrid.setAttribute("aria-busy", "true");
    galleryStatus.classList.remove("is-error");
    galleryStatus.textContent = galleryText("galleryLoading");

    try {
        const response = await fetch("/api/gallery", { cache: "no-store" });
        if (!response.ok) {
            throw new Error(`Ошибка ${response.status}`);
        }
        const data = await response.json();
        state.photos = Array.isArray(data.photos) ? data.photos : [];
        galleryStatus.textContent = "";
        renderPhotos();
    } catch (error) {
        removeEmptyState();
        galleryGrid.setAttribute("aria-busy", "false");
        galleryGrid.innerHTML = "";
        galleryGrid.hidden = true;
        galleryStatus.classList.add("is-error");
        galleryStatus.textContent = galleryText("galleryLoadError");
    }
}

function stopLightboxVideo() {
    if (!lightboxVideo) {
        return;
    }

    lightboxVideo.pause();
    lightboxVideo.removeAttribute("src");
    lightboxVideo.removeAttribute("poster");
    lightboxVideo.load();
    lightboxVideo.hidden = true;
    if (lightboxVideoError) {
        lightboxVideoError.hidden = true;
    }
}

function startLightboxVideo() {
    const photo = state.photos[state.index];
    if (!lightboxVideo || !isVideoItem(photo) || lightboxVideo.getAttribute("src")) {
        return;
    }

    if (lightboxVideoError) {
        lightboxVideoError.hidden = true;
    }
    lightboxVideo.poster = photo.poster_url || photo.url;
    lightboxVideo.src = photo.video_url;
    lightboxVideo.hidden = false;
    lightboxImage.hidden = true;
    if (lightboxPlay) {
        lightboxPlay.hidden = true;
    }

    const playback = lightboxVideo.play();
    if (playback && typeof playback.catch === "function") {
        playback.catch(() => {
            if (lightboxPlay) {
                lightboxPlay.hidden = false;
            }
        });
    }
}

function updateLightbox() {
    const photo = state.photos[state.index];
    if (!photo) {
        return;
    }

    stopLightboxVideo();
    const video = isVideoItem(photo);
    const description = String(photo.description || "").trim();

    lightboxImage.hidden = false;
    lightboxImage.src = video ? (photo.poster_url || photo.url) : photo.url;
    lightboxImage.alt = description || (video ? galleryText("videoEvent") : galleryText("photoEvent"));
    lightboxCaption.textContent = description;
    lightboxCaption.hidden = description === "";
    lightboxCounter.textContent = galleryTextWith("counter", {
        current: state.index + 1,
        total: state.photos.length
    });

    if (lightboxPlay) {
        lightboxPlay.hidden = !video;
    }

    const multiple = state.photos.length > 1;
    lightboxPrev.hidden = !multiple;
    lightboxNext.hidden = !multiple;
}

function openLightbox(index, { playVideo = false } = {}) {
    if (!state.photos[index]) {
        return;
    }

    state.index = index;
    state.lastFocus = document.activeElement;
    updateLightbox();
    lightbox.hidden = false;
    syncScrollLock();
    if (playVideo && isVideoItem(state.photos[index])) {
        startLightboxVideo();
    }
    lightboxClose.focus();
}

function closeLightbox() {
    if (lightbox.hidden) {
        return;
    }

    stopLightboxVideo();
    lightbox.hidden = true;
    lightboxImage.removeAttribute("src");
    syncScrollLock();
    state.index = -1;

    if (state.lastFocus && typeof state.lastFocus.focus === "function") {
        state.lastFocus.focus();
    }
}

function stepLightbox(direction) {
    if (state.photos.length < 2 || state.index < 0) {
        return;
    }

    const next = (state.index + direction + state.photos.length) % state.photos.length;
    state.index = next;
    updateLightbox();
}

galleryViewButtons.forEach((button) => {
    button.addEventListener("click", () => setGalleryView(button.dataset.galleryView));
});

galleryGrid.addEventListener("click", (event) => {
    const card = event.target.closest("[data-gallery-index]");
    if (!card) {
        return;
    }
    const index = Number(card.dataset.galleryIndex);
    if (!Number.isInteger(index)) {
        return;
    }
    const playRequested = Boolean(event.target.closest("[data-gallery-play]"));
    openLightbox(index, { playVideo: playRequested });
});

cartOpenButtons.forEach((button) => {
    button.addEventListener("click", (event) => {
        event.preventDefault();
        openCart();
    });
});

if (cartClose) {
    cartClose.addEventListener("click", () => closeCart());
}

if (cartBackdrop) {
    cartBackdrop.addEventListener("click", () => closeCart());
}

if (cartBody) {
    cartBody.addEventListener("click", (event) => {
        const button = event.target.closest("[data-cart-action]");
        if (!button) {
            return;
        }

        const action = button.dataset.cartAction;

        if (action === "retry") {
            loadCartCatalog();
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
}

if (cartFoot) {
    cartFoot.addEventListener("click", (event) => {
        const button = event.target.closest("[data-cart-action]");
        if (button && button.dataset.cartAction === "checkout") {
            openCheckout();
        }
    });
}

if (checkoutBackdrop) {
    checkoutBackdrop.addEventListener("click", () => closeCheckout());
}

if (checkoutClose) {
    checkoutClose.addEventListener("click", () => closeCheckout());
}

if (checkoutBack) {
    checkoutBack.addEventListener("click", () => {
        closeCheckout({ restoreFocus: false });
        openCart();
    });
}

if (checkoutForm) {
    checkoutForm.addEventListener("submit", handleCheckoutSubmit);
}

if (customerName) {
    customerName.addEventListener("input", () => {
        state.checkoutDraft.name = customerName.value;
        clearFieldError(customerName, nameError);
    });
}

if (customerPhone) {
    customerPhone.addEventListener("input", () => {
        state.checkoutDraft.phone = customerPhone.value;
        clearFieldError(customerPhone, phoneError);
    });
}

if (customerComment) {
    customerComment.addEventListener("input", () => {
        state.checkoutDraft.comment = customerComment.value;
    });
}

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

if (mobileNavToggle) {
    mobileNavToggle.addEventListener("click", () => {
        if (isMobileNavOpen()) {
            closeMobileNav();
        } else {
            setMobileNavState(true);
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
    syncLanguage();
    state.cart = cartCore.readCart();
    updateCartCounters();

    if (state.isCartOpen) {
        reconcileCart();
        renderCartDrawer();
    }
});

window.addEventListener("storage", (event) => {
    if (event.key === langCore.key) {
        syncLanguage();
        return;
    }

    if (event.key !== CART_STORAGE_KEY) {
        return;
    }

    state.cart = cartCore.readCart();
    updateCartCounters();
    reconcileCart();

    if (state.isCartOpen) {
        renderCartDrawer();
    }
});

if (lightboxPlay) {
    lightboxPlay.addEventListener("click", startLightboxVideo);
}

if (lightboxVideo) {
    lightboxVideo.addEventListener("error", () => {
        if (!lightboxVideo.getAttribute("src")) {
            return;
        }
        lightboxVideo.pause();
        lightboxVideo.removeAttribute("src");
        lightboxVideo.load();
        lightboxVideo.hidden = true;
        lightboxImage.hidden = false;
        if (lightboxPlay) {
            lightboxPlay.hidden = false;
        }
        if (lightboxVideoError) {
            lightboxVideoError.hidden = false;
        }
    });
    lightboxVideo.addEventListener("play", () => {
        if (lightboxVideoError) {
            lightboxVideoError.hidden = true;
        }
    });
}

lightboxClose.addEventListener("click", closeLightbox);
lightboxPrev.addEventListener("click", () => stepLightbox(-1));
lightboxNext.addEventListener("click", () => stepLightbox(1));

lightbox.addEventListener("click", (event) => {
    if (event.target === lightbox) {
        closeLightbox();
    }
});

document.addEventListener("keydown", (event) => {
    if (lightbox.hidden) {
        if (event.key === "Escape") {
            if (isMobileNavOpen()) {
                event.preventDefault();
                closeMobileNav();
            } else if (state.isCheckoutOpen) {
                event.preventDefault();
                closeCheckout();
            } else if (state.isCartOpen) {
                event.preventDefault();
                closeCart();
            }
        }
        return;
    }

    if (event.key === "Escape") {
        event.preventDefault();
        closeLightbox();
    } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        stepLightbox(-1);
    } else if (event.key === "ArrowRight") {
        event.preventDefault();
        stepLightbox(1);
    }
});

// Horizontal swipe on touch screens mirrors the arrow buttons.
lightbox.addEventListener("touchstart", (event) => {
    const touch = event.changedTouches[0];
    state.touchStartX = touch.clientX;
    state.touchStartY = touch.clientY;
}, { passive: true });

lightbox.addEventListener("touchend", (event) => {
    const touch = event.changedTouches[0];
    const deltaX = touch.clientX - state.touchStartX;
    const deltaY = touch.clientY - state.touchStartY;

    if (Math.abs(deltaX) < 48 || Math.abs(deltaX) <= Math.abs(deltaY)) {
        return;
    }
    stepLightbox(deltaX > 0 ? -1 : 1);
}, { passive: true });

langCore.bind("[data-lang-option]", (language) => {
    currentLanguage = language;
    applyStaticCopy();
    applyGalleryCopy(defaultGalleryCopy());
    loadBranding(language);
    loadCartCatalog(language);
});

state.cart = cartCore.readCart();
initPhoneInput();
applyStaticCopy();
// The title block is normally replaced by /api/settings. Apply the built-in
// copy first so a Spanish visitor never sees the Russian fallback while that
// request is in flight.
applyGalleryCopy(defaultGalleryCopy());
if (window.FoodServiceLangBoot) {
    window.FoodServiceLangBoot.reveal();
}
setGalleryView("grid");
updateCartCounters();
loadBranding();
loadCartCatalog();
loadGallery();
