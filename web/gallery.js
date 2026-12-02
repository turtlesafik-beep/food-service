"use strict";

const DEFAULT_BRAND_NAME = "Tatiana al sabor";
const cartCore = window.FoodServiceCart;
const CART_STORAGE_KEY = cartCore.key;
const langCore = window.FoodServiceLang;

// Static gallery chrome only. The wording mirrors the home page labels in
// menu.js so navigation and footer stay identical on both pages. The selected
// language itself comes from the shared lang-core.js storage.
const GALLERY_TEXT = {
    ru: {
        navMenu: "Меню",
        navGallery: "Галерея",
        navContacts: "Контакты",
        navHowItWorks: "Как это работает",
        navCart: "Корзина",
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
        cartRemove: "Удалить",
        cartFootHintPrices: "Стоимость и наличие проверим при отправке на главной странице.",
        cartFootHint: "Наличие проверим при отправке на главной странице.",
        cartEmptyTitle: "В корзине пока пусто",
        cartEmptyText: "Выберите блюда из меню — они появятся здесь.",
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
        navHowItWorks: "Cómo funciona",
        navCart: "Cesta",
        videoBadge: "Vídeo",
        viewGrid: "Cuadrícula",
        viewList: "Lista",
        unitG: "g",
        priceOnRequest: "Precio a consultar",
        footerTagline: "Cocina casera con ingredientes claros y una presentación cuidada.",
        footerOrders: "Los pedidos se realizan en el sitio web.",
        footerMenu: "Ir al menú",
        cartGoMenu: "Ir al menú",
        cartSubmit: "Enviar",
        cartEyebrow: "Tu pedido",
        cartTitle: "Carrito",
        cartPricePerPortion: "por porción",
        cartTotalPortions: "Total de porciones",
        cartRemove: "Eliminar",
        cartFootHintPrices: "Comprobaremos el precio y la disponibilidad al enviar el pedido en la página principal.",
        cartFootHint: "Confirmaremos la disponibilidad al enviar el pedido en la página principal.",
        cartEmptyTitle: "El carrito está vacío",
        cartEmptyText: "Elige platos del menú y aparecerán aquí.",
        pageTitle: "Galería de eventos — Tatiana al sabor",
        pageDescription: "Fotografías de banquetes, bodas y celebraciones que hemos organizado. Galería de eventos de Tatiana al sabor.",
        skipToGallery: "Ir a la galería",
        navMain: "Navegación principal",
        languageGroup: "Idioma del sitio",
        langRussian: "Idioma ruso",
        langSpanish: "Español",
        cartOpen: "Abrir la cesta",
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
        lightboxPlay: "Reproducir vídeo",
        videoUnsupported: "Este navegador no admite el formato de vídeo. Prueba Safari en iPhone o Mac.",
        noscript: "Activa JavaScript para ver la galería.",
        backHome: "al inicio",
        galleryLoading: "Cargando la galería…",
        galleryLoadError: "No se pudo cargar la galería. Actualiza la página e inténtalo de nuevo.",
        galleryEmpty: "Las fotos y vídeos de eventos aparecerán aquí pronto.",
        videoEvent: "Vídeo del evento",
        photoEvent: "Fotografía del evento",
        openVideo: "Abrir vídeo",
        open: "Abrir",
        counter: "{current} de {total}",
        cartClose: "Cerrar la cesta",
        cartLoadingTitle: "Cargando el menú",
        cartLoadingText: "Tardará unos segundos.",
        cartUnavailableTitle: "Menú no disponible",
        cartUnavailableText: "No se pudieron cargar los platos. Comprueba la conexión e inténtalo de nuevo.",
        retry: "Reintentar",
        dishFallback: "Plato",
        dishQuantityAria: "Cantidad del plato «{name}»",
        decreaseDishAria: "Reducir la cantidad de «{name}»",
        increaseDishAria: "Aumentar la cantidad de «{name}»",
        galleryEyebrow: "Nuestros eventos",
        galleryTitle: "Deliciosos",
        galleryTitleAccent: "recuerdos",
        galleryLead: "Bodas, cumpleaños y aniversarios para los que preparamos la comida y montamos las mesas. Elige una fotografía para verla más de cerca."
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
    showPrices: true,
    currency: "RUB"
};

let lastCartTrigger = null;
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
        ".site-nav [data-open-cart] > span:first-child, .mobile-nav [data-open-cart] > span:first-child"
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
    return cartCore.formatMoney(value, state.currency);
}

function formatPrice(value) {
    return cartCore.formatPrice(value, state.currency, galleryText("priceOnRequest"));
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
        <a class="button button-primary" href="/#menu">${galleryText("cartSubmit")}</a>
        <p class="cart-foot-hint">${
            showPrices()
                ? galleryText("cartFootHintPrices")
                : galleryText("cartFootHint")
        }</p>
    `;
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
    document.body.classList.add("no-scroll");
    cartClose.focus();
}

function closeCart({ restoreFocus = true } = {}) {
    if (!state.isCartOpen) {
        return;
    }

    state.isCartOpen = false;
    cartDrawer.hidden = true;
    cartBackdrop.hidden = true;
    document.body.classList.toggle("no-scroll", !lightbox.hidden);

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
    document.body.classList.add("no-scroll");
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
    document.body.classList.toggle("no-scroll", state.isCartOpen);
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
