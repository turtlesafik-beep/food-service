"use strict";

const pageTitle = document.querySelector("#page-title");
const pageContent = document.querySelector("#page-content");
const navButtons = document.querySelectorAll(".nav-button");
const modalRoot = document.querySelector("#modal-root");
const toastRoot = document.querySelector("#toast-root");
const themeToggle = document.querySelector("[data-theme-toggle]");
const themeColorMeta = document.querySelector('meta[name="theme-color"]');
const navMenu = document.querySelector("#primary-navigation");
const mobileNavToggle = document.querySelector("#mobile-nav-toggle");
const mobileNavLabel = document.querySelector("#mobile-nav-toggle-label");

const THEME_STORAGE_KEY = "tatiana-admin-theme";
const THEME_TRANSITION_CLASS = "theme-transition";
const THEME_TRANSITION_MS = 400;

let themeTransitionTimer = 0;

function currentTheme() {
    return document.documentElement.dataset.theme === "light" ? "light" : "dark";
}

function applyTheme(theme, persist = true) {
    const normalized = theme === "light" ? "light" : "dark";
    const isLight = normalized === "light";

    document.documentElement.dataset.theme = normalized;

    if (themeColorMeta) {
        themeColorMeta.setAttribute("content", isLight ? "#f6f1e8" : "#0e1116");
    }

    if (themeToggle) {
        themeToggle.setAttribute("aria-pressed", String(isLight));
        themeToggle.setAttribute("aria-label", isLight ? "Включить тёмную тему" : "Включить светлую тему");

        const icon = themeToggle.querySelector(".theme-toggle-icon");
        const label = themeToggle.querySelector(".theme-toggle-label");

        if (icon) {
            icon.textContent = isLight ? "☾" : "☀";
        }

        if (label) {
            label.textContent = isLight ? "Тёмная тема" : "Светлая тема";
        }
    }

    if (persist) {
        try {
            localStorage.setItem(THEME_STORAGE_KEY, normalized);
        } catch (error) {
            // localStorage может быть недоступен в приватном режиме.
        }
    }
}

function initTheme() {
    let storedTheme = "";

    try {
        storedTheme = localStorage.getItem(THEME_STORAGE_KEY) || "";
    } catch (error) {
        storedTheme = "";
    }

    applyTheme(storedTheme === "light" ? "light" : "dark", false);
}

function prefersReducedMotion() {
    return Boolean(window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches);
}

function switchTheme(theme) {
    const commit = () => applyTheme(theme);

    if (prefersReducedMotion()) {
        commit();
        return;
    }

    // Перекрёстное затухание сглаживает всю страницу, включая градиенты,
    // которые нельзя анимировать через CSS-переменные.
    if (typeof document.startViewTransition === "function") {
        document.startViewTransition(commit);
        return;
    }

    // Фолбэк для браузеров без View Transitions: на время переключения
    // включаем transition для цветов и убираем класс, когда анимация закончится.
    const root = document.documentElement;
    root.classList.add(THEME_TRANSITION_CLASS);
    commit();

    window.clearTimeout(themeTransitionTimer);
    themeTransitionTimer = window.setTimeout(() => {
        root.classList.remove(THEME_TRANSITION_CLASS);
    }, THEME_TRANSITION_MS);
}

initTheme();

if (themeToggle) {
    themeToggle.addEventListener("click", () => {
        switchTheme(currentTheme() === "light" ? "dark" : "light");
    });
}

window.addEventListener("storage", (event) => {
    if (event.key === THEME_STORAGE_KEY) {
        applyTheme(event.newValue === "light" ? "light" : "dark", false);
    }
});

const UNIT_LABELS = {
    g: "г",
    ml: "мл",
    pcs: "шт"
};

const UNIT_OPTIONS = ["g", "ml", "pcs"];

// Пакетный ввод: единицу пишем словами, а в API уходит только g/ml/pcs.
const BULK_UNIT_ALIASES = new Map([
    ["g", "g"],
    ["gr", "g"],
    ["gram", "g"],
    ["grams", "g"],
    ["г", "g"],
    ["гр", "g"],
    ["грамм", "g"],
    ["грамма", "g"],
    ["граммов", "g"],
    ["ml", "ml"],
    ["мл", "ml"],
    ["миллилитр", "ml"],
    ["миллилитра", "ml"],
    ["миллилитров", "ml"],
    ["pcs", "pcs"],
    ["pc", "pcs"],
    ["шт", "pcs"],
    ["штука", "pcs"],
    ["штуки", "pcs"],
    ["штук", "pcs"],
    ["ед", "pcs"]
]);

const BULK_INGREDIENT_EXAMPLE = [
    "Картошка | Potato | г",
    "Молоко | Leche | мл",
    "Яйцо | Huevo | шт",
    "Соль | Sal | г"
].join("\n");

const INGREDIENT_NAME_MAX_LENGTH = 120;

const DEFAULT_DISH_EMOJI = "🍽️";

const DISH_PHOTO_MAX_SIDE = 1600;
const DISH_PHOTO_QUALITY = 0.82;
const DISH_PHOTO_REENCODE_BYTES = 1.2 * 1024 * 1024;

const MENU_TYPE_LABELS = {
    home: "Домашнее меню",
    banquet: "Банкетное меню",
    both: "Оба меню",
    hidden: "Скрыто"
};

const CATEGORY_MENU_LABELS = {
    home: "Домашнее меню",
    banquet: "Банкетное меню"
};

const DISH_FILTERS = [
    { value: "all", label: "Все" },
    { value: "home", label: "Домашнее меню" },
    { value: "banquet", label: "Банкетное меню" },
    { value: "both", label: "Оба меню" },
    { value: "hidden", label: "Скрытые" }
];

const CURRENCY_OPTIONS = [
    { value: "RUB", label: "RUB — российский рубль (₽)" },
    { value: "USD", label: "USD — доллар США ($)" },
    { value: "ARS", label: "ARS — аргентинское песо" }
];

const EMOJI_CATEGORIES = [
    {
        id: "meat",
        label: "Мясо и птица",
        emojis: [
            { char: "🍗", name: "Куриная ножка" },
            { char: "🍖", name: "Мясо на кости" },
            { char: "🥩", name: "Стейк" },
            { char: "🥓", name: "Бекон" },
            { char: "🦃", name: "Индейка" },
            { char: "🐔", name: "Курица" },
            { char: "🐖", name: "Свинина" },
            { char: "🐄", name: "Говядина" },
            { char: "🦆", name: "Утка" },
            { char: "🐇", name: "Кролик" }
        ]
    },
    {
        id: "fish",
        label: "Рыба и морепродукты",
        emojis: [
            { char: "🐟", name: "Рыба" },
            { char: "🐠", name: "Тропическая рыба" },
            { char: "🐡", name: "Рыба-шар" },
            { char: "🦈", name: "Акула" },
            { char: "🐙", name: "Осьминог" },
            { char: "🦑", name: "Кальмар" },
            { char: "🦐", name: "Креветка" },
            { char: "🦞", name: "Лобстер" },
            { char: "🦀", name: "Краб" }
        ]
    },
    {
        id: "vegetables",
        label: "Овощи",
        emojis: [
            { char: "🥦", name: "Брокколи" },
            { char: "🥕", name: "Морковь" },
            { char: "🥒", name: "Огурец" },
            { char: "🍅", name: "Помидор" },
            { char: "🍆", name: "Баклажан" },
            { char: "🥔", name: "Картофель" },
            { char: "🌽", name: "Кукуруза" },
            { char: "🫑", name: "Болгарский перец" },
            { char: "🌶️", name: "Острый перец" },
            { char: "🧄", name: "Чеснок" },
            { char: "🧅", name: "Лук" },
            { char: "🍄", name: "Грибы" },
            { char: "🥑", name: "Авокадо" }
        ]
    },
    {
        id: "fruits",
        label: "Фрукты и ягоды",
        emojis: [
            { char: "🍎", name: "Яблоко" },
            { char: "🍐", name: "Груша" },
            { char: "🍊", name: "Мандарин" },
            { char: "🍋", name: "Лимон" },
            { char: "🍌", name: "Банан" },
            { char: "🍉", name: "Арбуз" },
            { char: "🍇", name: "Виноград" },
            { char: "🍓", name: "Клубника" },
            { char: "🫐", name: "Голубика" },
            { char: "🍒", name: "Вишня" },
            { char: "🍑", name: "Персик" },
            { char: "🥝", name: "Киви" },
            { char: "🍍", name: "Ананас" }
        ]
    },
    {
        id: "ready",
        label: "Готовые блюда",
        emojis: [
            { char: "🍲", name: "Суп" },
            { char: "🍛", name: "Карри" },
            { char: "🍜", name: "Лапша" },
            { char: "🍝", name: "Паста" },
            { char: "🍕", name: "Пицца" },
            { char: "🍔", name: "Бургер" },
            { char: "🌮", name: "Тако" },
            { char: "🌯", name: "Буритто" },
            { char: "🥙", name: "Шаурма" },
            { char: "🍣", name: "Суши" },
            { char: "🍱", name: "Бенто" },
            { char: "🍚", name: "Рис" },
            { char: "🥘", name: "Рагу" },
            { char: "🍳", name: "Яичница" },
            { char: "🥞", name: "Блины" },
            { char: "🥗", name: "Салат" }
        ]
    },
    {
        id: "bakery",
        label: "Выпечка и десерты",
        emojis: [
            { char: "🍞", name: "Хлеб" },
            { char: "🥖", name: "Багет" },
            { char: "🥐", name: "Круассан" },
            { char: "🥨", name: "Крендель" },
            { char: "🧁", name: "Капкейк" },
            { char: "🎂", name: "Торт" },
            { char: "🍰", name: "Кусок торта" },
            { char: "🍪", name: "Печенье" },
            { char: "🍩", name: "Пончик" },
            { char: "🥧", name: "Пирог" },
            { char: "🍫", name: "Шоколад" },
            { char: "🍦", name: "Мороженое" },
            { char: "🍨", name: "Мороженое в креманке" }
        ]
    },
    {
        id: "drinks",
        label: "Напитки",
        emojis: [
            { char: "☕", name: "Кофе" },
            { char: "🍵", name: "Чай" },
            { char: "🥤", name: "Газировка" },
            { char: "🧃", name: "Сок" },
            { char: "🧋", name: "Бабл-ти" },
            { char: "🍺", name: "Пиво" },
            { char: "🍷", name: "Вино" },
            { char: "🥂", name: "Шампанское" },
            { char: "🍸", name: "Коктейль" },
            { char: "🍹", name: "Тропический коктейль" },
            { char: "🥛", name: "Молоко" }
        ]
    },
    {
        id: "other",
        label: "Прочее",
        emojis: [
            { char: "🍽️", name: "Тарелка (по умолчанию)" },
            { char: "🥄", name: "Ложка" },
            { char: "🍴", name: "Вилка и нож" },
            { char: "🥢", name: "Палочки" },
            { char: "🔪", name: "Нож" },
            { char: "🧂", name: "Соль" },
            { char: "🧈", name: "Масло" },
            { char: "🧀", name: "Сыр" },
            { char: "🥚", name: "Яйцо" },
            { char: "🥜", name: "Орехи" },
            { char: "🍯", name: "Мёд" },
            { char: "🥣", name: "Миска" }
        ]
    }
];

const state = {
    page: "dishes",
    dishes: [],
    dishesFilter: "all",
    dishesQuery: "",
    ingredients: [],
    ingredientsQuery: "",
    ingredientUnusedOnly: false,
    ingredientUntranslatedOnly: false,
    ingredientByKey: new Map(),
    categories: {
        home: [],
        banquet: []
    },
    orders: {
        items: [],
        offset: 0,
        limit: 20,
        q: ""
    },
    overview: {
        days: 30,
        data: null,
        requestId: 0,
        chartSeries: {
            orders: true,
            total: true
        }
    },
    gallery: {
        photos: [],
        pending: []
    },
    backups: {
        restore: null,
        safety: null,
        safetyConfirmed: false,
        applying: false
    }
};

let closeModal = () => {};

function unitLabel(unit) {
    return UNIT_LABELS[unit] || unit;
}

function menuTypeLabel(menuType) {
    return MENU_TYPE_LABELS[menuType] || MENU_TYPE_LABELS.home;
}

// Русское склонение для счётчиков: 1 блюдо / 2 блюда / 5 блюд.
function pluralizeRu(count, one, few, many) {
    const value = Math.abs(Number(count) || 0);
    const mod100 = value % 100;
    const mod10 = value % 10;

    if (mod100 > 10 && mod100 < 20) {
        return many;
    }
    if (mod10 === 1) {
        return one;
    }
    if (mod10 >= 2 && mod10 <= 4) {
        return few;
    }
    return many;
}

function dishCountNoun(count) {
    return pluralizeRu(count, "блюдо", "блюда", "блюд");
}

function usedInDishesLabel(count) {
    return `в ${count} ${pluralizeRu(count, "блюде", "блюдах", "блюдах")}`;
}

function normalizeName(value) {
    return String(value || "")
        .trim()
        .replace(/\s+/g, " ")
        .toLowerCase();
}

function escapeHtml(value) {
    return String(value ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

function hasPrice(value) {
    return value !== null && value !== undefined && value !== "" && Number.isFinite(Number(value));
}

function formatAmount(value) {
    const number = Number(value) || 0;
    return number.toLocaleString("ru-RU");
}

function formatPrice(value) {
    return hasPrice(value) ? formatAmount(value) : "Стоимость уточняется";
}

function formatMoney(value, currency) {
    if (!hasPrice(value)) {
        return "—";
    }

    const symbol = currency === "RUB"
        ? "₽"
        : currency === "USD"
            ? "$"
            : currency || "";
    const suffix = symbol ? `\u00A0${symbol}` : "";

    return `${formatAmount(value)}${suffix}`;
}

function formatCompactAmount(value) {
    const number = Number(value) || 0;
    const absolute = Math.abs(number);

    if (absolute >= 1000000) {
        return `${(number / 1000000).toLocaleString("ru-RU", { maximumFractionDigits: 1 })}\u00A0млн`;
    }
    if (absolute >= 1000) {
        return `${(number / 1000).toLocaleString("ru-RU", { maximumFractionDigits: 1 })}\u00A0тыс.`;
    }
    return formatAmount(number);
}

function formatQuantity(value) {
    const number = Number(value) || 0;
    return number.toLocaleString("ru-RU", { maximumFractionDigits: 3 });
}

function formatDate(value) {
    if (!value) {
        return "—";
    }

    let iso = String(value);
    if (!iso.includes("T")) {
        iso = iso.replace(" ", "T") + "Z";
    }

    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return value;
    }

    return date.toLocaleString("ru-RU", {
        day: "2-digit",
        month: "2-digit",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit"
    });
}

function humanizeError(message) {
    if (!message) {
        return "Неизвестная ошибка";
    }

    const exact = {
        "dish name is required": "Укажите название блюда.",
        "dish price cannot be negative": "Цена не может быть отрицательной.",
        "dish weight must be greater than zero": "Вес должен быть больше нуля.",
        "invalid menu type": "Выберите корректную принадлежность к меню.",
        "ingredient name is required": "Укажите название ингредиента.",
        "ingredient quantity must be greater than zero": "Количество должно быть больше нуля.",
        "invalid ingredient unit": "Недопустимая единица измерения.",
        "category name is required": "Укажите название категории.",
        "invalid category menu type": "Выберите домашнее или банкетное меню.",
        "category not found": "Категория не найдена. Обновите список.",
        "invalid category id": "Некорректная категория.",
        "categories are not available for this menu type": "Для этого типа меню категории недоступны.",
        "recipe must contain at least one ingredient": "В рецепте должен быть хотя бы один ингредиент.",
        "cannot publish a dish without ingredients": "Нельзя опубликовать блюдо без рецепта. Добавьте ингредиенты.",
        "is_available is required": "Укажите статус публикации.",
        "dish not found": "Блюдо не найдено. Обновите список.",
        "ingredient not found": "Ингредиент не найден. Обновите список.",
        "Invalid JSON": "Некорректные данные формы.",
        "Order not found": "Заказ не найден. Возможно, он уже был удалён.",
        "Invalid order ID": "Некорректный идентификатор заказа.",
        "Failed to delete order": "Не удалось удалить заказ. Попробуйте ещё раз.",
        "Failed to export orders": "Не удалось сформировать Excel-файл. Попробуйте ещё раз.",
        "Failed to get analytics overview": "Не удалось загрузить аналитику. Попробуйте ещё раз.",
        "invalid days, expected 7, 30 or 90": "Некорректный период аналитики.",
        "start_date and end_date are required": "Укажите дату начала и дату окончания периода.",
        "invalid start_date, expected YYYY-MM-DD": "Некорректная дата начала периода.",
        "invalid end_date, expected YYYY-MM-DD": "Некорректная дата окончания периода.",
        "start_date must not be after end_date": "Дата начала не может быть позже даты окончания.",
        "invalid currency": "Выберите корректную валюту.",
        "Unauthorized": "Требуется авторизация."
    };

    if (exact[message]) {
        return exact[message];
    }

    let match = message.match(/^ingredient "(.+)" already exists with unit "(.+)", cannot use unit "(.+)"$/);
    if (match) {
        return `Ингредиент «${match[1]}» уже есть с единицей «${unitLabel(match[2])}». Нельзя использовать «${unitLabel(match[3])}».`;
    }

    match = message.match(/^ingredient "(.+)" already exists$/);
    if (match) {
        return `Ингредиент «${match[1]}» уже существует.`;
    }

    match = message.match(/^cannot change unit: ingredient is used in (\d+) dish\(es\)$/);
    if (match) {
        return `Нельзя изменить единицу: ингредиент используется в ${match[1]} блюд(ах).`;
    }

    match = message.match(/^cannot delete ingredient: it is used in (\d+) dish\(es\)$/);
    if (match) {
        return `Нельзя удалить: ингредиент используется в ${match[1]} блюд(ах).`;
    }

    match = message.match(/^duplicate ingredient: (.+)$/);
    if (match) {
        return `Ингредиент «${match[1]}» указан дважды.`;
    }

    match = message.match(/^category "(.+)" already exists$/);
    if (match) {
        return `Категория «${match[1]}» уже существует в этом меню.`;
    }

    match = message.match(/^category not found: (\d+)$/);
    if (match) {
        return "Категория не найдена. Обновите список.";
    }

    match = message.match(/^category (\d+) is not available for this menu type$/);
    if (match) {
        return "Категория не подходит к выбранному типу меню.";
    }

    return message;
}

async function api(path, options = {}) {
    const headers = new Headers(options.headers || {});
    const isFormData = options.body instanceof FormData;

    if (options.body !== undefined && !isFormData && !headers.has("Content-Type")) {
        headers.set("Content-Type", "application/json");
    }

    let response;

    try {
        response = await fetch(path, { ...options, headers, cache: "no-store" });
    } catch (error) {
        throw new Error("Не удалось связаться с сервером.");
    }

    if (response.status === 401) {
        const error = new Error("Требуется авторизация. Введите логин и пароль в окне браузера и обновите страницу.");
        error.status = 401;
        throw error;
    }

    if (!response.ok) {
        const text = (await response.text()).trim();
        const error = new Error(text || `Ошибка ${response.status}`);
        error.status = response.status;
        throw error;
    }

    if (response.status === 204) {
        return null;
    }

    const text = await response.text();
    return text ? JSON.parse(text) : null;
}

function formatBytes(value) {
    const bytes = Number(value) || 0;
    if (bytes < 1024) {
        return `${bytes} Б`;
    }

    const units = ["КБ", "МБ", "ГБ"];
    let size = bytes / 1024;
    let unit = units[0];

    for (let i = 1; i < units.length && size >= 1024; i += 1) {
        size /= 1024;
        unit = units[i];
    }

    return `${size.toLocaleString("ru-RU", { maximumFractionDigits: 1 })} ${unit}`;
}

function backupFilename(isoDate) {
    const date = isoDate ? new Date(isoDate) : new Date();
    const value = Number.isNaN(date.getTime()) ? new Date() : date;
    const stamp = value.toISOString().replace(/[-:]/g, "").replace(/\.\d{3}Z$/, "Z");
    return `food-service-backup-${stamp}.zip`;
}

function startBackupDownload(sessionId, isoDate) {
    const link = document.createElement("a");
    link.href = `/api/admin/backups/${encodeURIComponent(sessionId)}/download`;
    link.download = backupFilename(isoDate);
    link.style.display = "none";
    document.body.appendChild(link);
    link.click();
    link.remove();
}

function uploadRestoreArchive(file, onProgress) {
    return new Promise((resolve, reject) => {
        const request = new XMLHttpRequest();
        request.open("POST", "/api/admin/restores/validate");
        request.responseType = "text";
        request.setRequestHeader("Content-Type", "application/zip");

        request.upload.addEventListener("progress", (event) => {
            if (event.lengthComputable && typeof onProgress === "function") {
                onProgress(Math.round((event.loaded / event.total) * 100));
            }
        });

        request.addEventListener("load", () => {
            let payload = null;
            const text = (request.responseText || "").trim();
            if (text) {
                try {
                    payload = JSON.parse(text);
                } catch (error) {
                    payload = null;
                }
            }

            if (request.status >= 200 && request.status < 300 && payload) {
                resolve(payload);
                return;
            }

            if (request.status === 401) {
                reject(new Error("Требуется авторизация. Обновите страницу и введите логин и пароль."));
                return;
            }

            reject(new Error(text || `Ошибка проверки архива (${request.status}).`));
        });

        request.addEventListener("error", () => {
            reject(new Error("Не удалось загрузить архив на сервер."));
        });

        request.send(file);
    });
}

function toast(message, type = "info") {
    const element = document.createElement("div");
    element.className = `toast toast-${type}`;
    element.textContent = humanizeError(message);
    toastRoot.appendChild(element);

    window.setTimeout(() => {
        element.classList.add("toast-leaving");
        window.setTimeout(() => element.remove(), 220);
    }, 3800);
}

// Показывает то же изображение крупнее, не запрашивая новую копию с сервера:
// используется уже загруженный URL миниатюры, поэтому нагрузка не растёт.
function openPhotoLightbox(src, alt = "") {
    const photoURL = String(src || "").trim();
    if (!photoURL) {
        return;
    }

    const previousFocus = document.activeElement;

    const overlay = document.createElement("div");
    overlay.className = "photo-lightbox";
    overlay.setAttribute("role", "dialog");
    overlay.setAttribute("aria-modal", "true");
    overlay.setAttribute("aria-label", "Просмотр фотографии");

    const figure = document.createElement("figure");
    figure.className = "photo-lightbox-figure";

    const image = document.createElement("img");
    image.className = "photo-lightbox-image";
    image.src = photoURL;
    image.alt = alt || "Фотография блюда";

    const closeButton = document.createElement("button");
    closeButton.type = "button";
    closeButton.className = "photo-lightbox-close";
    closeButton.setAttribute("aria-label", "Закрыть");
    closeButton.textContent = "×";

    figure.appendChild(image);
    overlay.appendChild(figure);
    overlay.appendChild(closeButton);
    document.body.appendChild(overlay);
    document.body.classList.add("modal-open");

    const close = () => {
        overlay.remove();
        document.removeEventListener("keydown", onKeyDown, true);
        if (!document.querySelector(".modal-overlay, .photo-lightbox")) {
            document.body.classList.remove("modal-open");
        }
        if (previousFocus instanceof HTMLElement && previousFocus.isConnected) {
            previousFocus.focus({ preventScroll: true });
        }
    };

    const onKeyDown = (event) => {
        if (event.key === "Escape") {
            event.preventDefault();
            event.stopPropagation();
            close();
        }
    };

    document.addEventListener("keydown", onKeyDown, true);

    overlay.addEventListener("click", (event) => {
        if (event.target === overlay || event.target.closest(".photo-lightbox-close")) {
            close();
        }
    });

    image.addEventListener("error", () => {
        toast("Не удалось открыть фотографию", "error");
        close();
    }, { once: true });

    closeButton.focus({ preventScroll: true });
}

function openModal({ title, body, submitLabel = "Сохранить", onSubmit = null, wide = false, footer = "" }) {
    closeModal();

    const overlay = document.createElement("div");
    overlay.className = "modal-overlay";

    const isForm = typeof onSubmit === "function";
    const tag = isForm ? "form" : "div";

    const footerHtml = isForm
        ? `<button type="button" class="secondary-button" data-close>Отмена</button>
           <button type="submit" class="primary-button" id="modal-submit">${escapeHtml(submitLabel)}</button>`
        : `${footer}
           <button type="button" class="secondary-button" data-close>Закрыть</button>`;

    overlay.innerHTML = `
        <div class="modal ${wide ? "modal-wide" : ""}" role="dialog" aria-modal="true">
            <div class="modal-header">
                <h2>${escapeHtml(title)}</h2>
                <button type="button" class="modal-close" data-close aria-label="Закрыть">×</button>
            </div>
            <${tag} class="modal-form" id="modal-form">
                <div class="modal-body">${body}</div>
                <div class="modal-error" id="modal-error" hidden></div>
                <div class="modal-footer">${footerHtml}</div>
            </${tag}>
        </div>
    `;

    modalRoot.appendChild(overlay);
    document.body.classList.add("modal-open");

    const form = overlay.querySelector("#modal-form");
    const errorBox = overlay.querySelector("#modal-error");
    const submitButton = overlay.querySelector("#modal-submit");

    const close = () => {
        overlay.remove();
        document.body.classList.remove("modal-open");
        document.removeEventListener("keydown", onKeyDown);
        closeModal = () => {};
    };

    const onKeyDown = (event) => {
        if (event.key === "Escape") {
            close();
        }
    };

    closeModal = close;

    overlay.addEventListener("click", (event) => {
        if (event.target === overlay || event.target.closest("[data-close]")) {
            close();
        }
    });

    document.addEventListener("keydown", onKeyDown);

    const showError = (message) => {
        errorBox.hidden = false;
        errorBox.textContent = humanizeError(message);
    };

    const setLoading = (loading) => {
        if (!submitButton) {
            return;
        }
        submitButton.disabled = loading;
        submitButton.textContent = loading ? "Сохраняем..." : submitLabel;
    };

    if (isForm) {
        form.addEventListener("submit", async (event) => {
            event.preventDefault();
            errorBox.hidden = true;
            setLoading(true);

            try {
                const result = await onSubmit(form, { close, showError, setLoading, modal: overlay });
                if (!result || result.keepOpen !== true) {
                    close();
                }
            } catch (error) {
                showError(error.message);
                setLoading(false);
            }
        });
    }

    const firstInput = overlay.querySelector("input, textarea, select");
    if (firstInput) {
        firstInput.focus();
    }

    return { overlay, close, showError, setLoading };
}

async function copyText(text) {
    if (!text) {
        return;
    }

    try {
        if (navigator.clipboard && window.isSecureContext) {
            await navigator.clipboard.writeText(text);
        } else {
            const textarea = document.createElement("textarea");
            textarea.value = text;
            textarea.style.position = "fixed";
            textarea.style.opacity = "0";
            document.body.appendChild(textarea);
            textarea.select();
            document.execCommand("copy");
            textarea.remove();
        }

        toast("Ссылка скопирована", "success");
    } catch (error) {
        toast("Не удалось скопировать ссылку. Выделите её вручную.", "error");
    }
}

function buildOrderLink(token) {
    return `${window.location.origin}/order/${encodeURIComponent(token)}`;
}

async function loadIngredients() {
    state.ingredients = await api("/api/admin/ingredients");
    state.ingredientByKey = new Map(
        state.ingredients.map((ingredient) => [normalizeName(ingredient.name), ingredient])
    );
    return state.ingredients;
}

async function loadCategories() {
    const [home, banquet] = await Promise.all([
        api("/api/categories?menu=home"),
        api("/api/categories?menu=banquet")
    ]);

    state.categories = {
        home: Array.isArray(home) ? home : [],
        banquet: Array.isArray(banquet) ? banquet : []
    };

    return state.categories;
}

async function loadDishes() {
    const tbody = document.querySelector("#dishes-list");
    if (!tbody) {
        return;
    }

    tbody.innerHTML = `<tr><td colspan="6" class="empty-cell">Загрузка блюд...</td></tr>`;

    try {
        const dishes = await api("/api/admin/dishes");
        state.dishes = dishes;
        renderDishesTable();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="6" class="empty-cell error-text">${escapeHtml(humanizeError(error.message))}</td></tr>`;
    }
}

function isDishPublished(dish) {
    return Boolean(dish.is_available) && dish.menu_type !== "hidden";
}

function isDishHidden(dish) {
    return dish.menu_type === "hidden" || !dish.is_available;
}

function matchesQuery(values, query) {
    const normalizedQuery = normalizeName(query);
    if (!normalizedQuery) {
        return true;
    }

    return values.some((value) => normalizeName(value).includes(normalizedQuery));
}

function filteredDishes() {
    const source = state.dishes.filter((dish) =>
        matchesQuery([dish.name, dish.description], state.dishesQuery)
    );

    if (state.dishesFilter === "all") {
        return source;
    }

    if (state.dishesFilter === "hidden") {
        return source.filter(isDishHidden);
    }

    return source.filter((dish) => {
        const matchesMenu = dish.menu_type === state.dishesFilter
            || (dish.menu_type === "both" && ["home", "banquet"].includes(state.dishesFilter));
        return matchesMenu && isDishPublished(dish);
    });
}

function renderDishesTable() {
    const tbody = document.querySelector("#dishes-list");
    if (!tbody) {
        return;
    }

    const dishes = filteredDishes();

    if (dishes.length === 0) {
        let message;
        if (normalizeName(state.dishesQuery)) {
            message = `Ничего не найдено по запросу «${escapeHtml(state.dishesQuery)}».`;
        } else if (state.dishesFilter === "all") {
            message = "Блюд пока нет. Нажмите «Добавить блюдо».";
        } else {
            message = "В этой категории блюд пока нет.";
        }
        tbody.innerHTML = `<tr><td colspan="6" class="empty-cell">${message}</td></tr>`;
        return;
    }

    tbody.innerHTML = dishes.map((dish) => {
        const published = isDishPublished(dish);

        const status = published
            ? `<span class="status-badge status-published">Опубликовано</span>`
            : `<span class="status-badge status-hidden">Не опубликовано</span>`;

        const recipe = dish.has_recipe
            ? `<span class="status-badge status-ok">Есть</span>`
            : `<span class="status-badge status-warning">Нет</span>`;

        const menuType = dish.menu_type || "home";
        const description = String(dish.description || "").trim();
        const photoURL = String(dish.photo_url || "").trim();
        const emoji = String(dish.emoji || "").trim() || DEFAULT_DISH_EMOJI;

        return `
            <tr>
                <td class="cell-primary" data-label="Блюдо">
                    <div class="cell-value">
                        <div class="dish-list-main">
                            <div class="dish-list-photo${photoURL ? " has-image" : ""}">
                                <span class="dish-list-photo-fallback" aria-hidden="true">${escapeHtml(emoji)}</span>
                                ${photoURL ? `<img src="${escapeHtml(photoURL)}" alt="" loading="lazy">` : ""}
                            </div>
                            <div class="dish-list-copy">
                                <div class="dish-name">${escapeHtml(dish.name)}</div>
                                ${description ? `<div class="muted small">${escapeHtml(description)}</div>` : ""}
                                <span class="menu-type-badge menu-type-${escapeHtml(menuType)}">${escapeHtml(menuTypeLabel(menuType))}</span>
                            </div>
                        </div>
                    </div>
                </td>
                <td data-label="Вес">
                    <div class="cell-value">${dish.weight_grams ? `${dish.weight_grams} г` : "—"}</div>
                </td>
                <td data-label="Цена">
                    <div class="cell-value">${formatPrice(dish.price)}</div>
                </td>
                <td data-label="Рецепт">
                    <div class="cell-value">${recipe}</div>
                </td>
                <td data-label="Статус">
                    <div class="cell-value">${status}</div>
                </td>
                <td class="actions-cell" data-label="Действия">
                    <div class="cell-value">
                        <button class="action-button" data-action="edit" data-id="${dish.id}">
                            Редактировать
                        </button>
                        <button class="action-button" data-action="toggle" data-id="${dish.id}">
                            ${published ? "Скрыть" : "Опубликовать"}
                        </button>
                        <button class="action-button action-danger" data-action="delete" data-id="${dish.id}">
                            Удалить
                        </button>
                    </div>
                </td>
            </tr>
        `;
    }).join("");

    tbody.querySelectorAll(".dish-list-photo img").forEach((image) => {
        image.addEventListener("error", () => {
            image.closest(".dish-list-photo")?.classList.remove("has-image");
            image.remove();
        }, { once: true });
    });

    tbody.querySelectorAll(".dish-list-photo.has-image").forEach((photo) => {
        const image = photo.querySelector("img");
        if (!image) {
            return;
        }

        const openPhoto = () => openPhotoLightbox(image.getAttribute("src"), image.alt);

        photo.setAttribute("role", "button");
        photo.tabIndex = 0;
        photo.setAttribute("aria-label", "Открыть фотографию блюда крупнее");
        photo.addEventListener("click", openPhoto);
        photo.addEventListener("keydown", (event) => {
            if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                openPhoto();
            }
        });
    });
}

async function handleDishAction(event) {
    const button = event.target.closest("button[data-action]");
    if (!button) {
        return;
    }

    const dish = state.dishes.find((item) => item.id === Number(button.dataset.id));
    if (!dish) {
        return;
    }

    if (button.dataset.action === "edit") {
        await openDishForm(dish);
    } else if (button.dataset.action === "toggle") {
        await toggleDish(dish);
    } else if (button.dataset.action === "delete") {
        await deleteDish(dish);
    }
}

async function toggleDish(dish) {
    const published = isDishPublished(dish);

    try {
        await api(`/api/admin/dishes/${dish.id}`, {
            method: "PATCH",
            body: JSON.stringify({ is_available: !published })
        });

        toast(published ? "Блюдо скрыто" : "Блюдо опубликовано", "success");
        await loadDishes();
    } catch (error) {
        toast(error.message, "error");
    }
}

async function deleteDish(dish) {
    const confirmed = window.confirm(
        `Удалить блюдо «${dish.name}»?\n\nОно исчезнет из меню. Старые заказы сохранятся.`
    );

    if (!confirmed) {
        return;
    }

    try {
        await api(`/api/admin/dishes/${dish.id}`, { method: "DELETE" });
        toast("Блюдо удалено", "success");
        await loadDishes();
    } catch (error) {
        toast(error.message, "error");
    }
}

async function openDishForm(dish) {
    try {
        await Promise.all([loadIngredients(), loadCategories()]);

        let recipe = [];
        if (dish) {
            recipe = await api(`/api/admin/dishes/${dish.id}/recipe`);
        }

        renderDishForm(dish, recipe, state.categories);
    } catch (error) {
        toast(error.message, "error");
    }
}

function recipeRowHtml(item) {
    const unitOptions = UNIT_OPTIONS.map((unit) => {
        const selected = item.unit === unit ? "selected" : "";
        return `<option value="${unit}" ${selected}>${unitLabel(unit)}</option>`;
    }).join("");

    return `
        <div class="recipe-row">
            <input
                class="recipe-name"
                list="ingredient-options"
                value="${escapeHtml(item.name || "")}"
                placeholder="Ингредиент"
                autocomplete="off"
            >
            <input
                class="recipe-quantity"
                type="number"
                min="0.001"
                step="0.001"
                value="${item.quantity ?? ""}"
                placeholder="Кол-во"
            >
            <select class="recipe-unit">${unitOptions}</select>
            <button type="button" class="icon-button recipe-remove" title="Удалить ингредиент">×</button>
        </div>
    `;
}

function syncRecipeRow(row) {
    const nameInput = row.querySelector(".recipe-name");
    const unitSelect = row.querySelector(".recipe-unit");
    const ingredient = state.ingredientByKey.get(normalizeName(nameInput.value));

    if (ingredient) {
        unitSelect.value = ingredient.unit;
        unitSelect.disabled = true;
        unitSelect.title = "Единица измерения задаётся в справочнике ингредиентов";
        row.classList.add("recipe-row-locked");
    } else {
        unitSelect.disabled = false;
        unitSelect.title = "";
        row.classList.remove("recipe-row-locked");
    }
}

function addRecipeRow(container, item = { name: "", quantity: "", unit: "g" }) {
    const wrapper = document.createElement("div");
    wrapper.innerHTML = recipeRowHtml(item).trim();
    const row = wrapper.firstElementChild;
    container.appendChild(row);
    syncRecipeRow(row);
    return row;
}

function setupEmojiPicker(overlay, initialEmoji) {
    const field = overlay.querySelector("#dish-emoji-field");
    const trigger = overlay.querySelector("#dish-emoji-button");
    const currentDisplay = overlay.querySelector("#dish-emoji-current");
    const hiddenInput = overlay.querySelector("#dish-emoji");
    const picker = overlay.querySelector("#dish-emoji-picker");
    const categoriesBox = overlay.querySelector("#dish-emoji-categories");
    const grid = overlay.querySelector("#dish-emoji-grid");
    const closeButton = overlay.querySelector("#dish-emoji-close");
    const closeInsideButton = overlay.querySelector("#dish-emoji-close-inside");
    const resetButton = overlay.querySelector("#dish-emoji-reset");
    const resetInsideButton = overlay.querySelector("#dish-emoji-reset-inside");

    if (!field || !trigger || !currentDisplay || !hiddenInput || !picker || !categoriesBox || !grid) {
        return;
    }

    let activeCategoryId = EMOJI_CATEGORIES[0].id;
    let isOpen = false;

    function findCategoryId(emoji) {
        const category = EMOJI_CATEGORIES.find((item) =>
            item.emojis.some((entry) => entry.char === emoji)
        );
        return category ? category.id : EMOJI_CATEGORIES[0].id;
    }

    function updateSelectedEmoji(emoji) {
        hiddenInput.value = emoji;
        currentDisplay.textContent = emoji;
    }

    function renderCategories() {
        categoriesBox.innerHTML = EMOJI_CATEGORIES.map((category) => `
            <button
                type="button"
                class="emoji-category ${category.id === activeCategoryId ? "active" : ""}"
                data-category="${category.id}"
                role="tab"
                aria-selected="${category.id === activeCategoryId}"
            >${escapeHtml(category.label)}</button>
        `).join("");
    }

    function renderGrid() {
        const category = EMOJI_CATEGORIES.find((item) => item.id === activeCategoryId) || EMOJI_CATEGORIES[0];
        const selectedEmoji = hiddenInput.value;

        grid.innerHTML = category.emojis.map((entry) => {
            const selected = entry.char === selectedEmoji;

            return `
                <button
                    type="button"
                    class="emoji-option ${selected ? "selected" : ""}"
                    data-emoji="${escapeHtml(entry.char)}"
                    title="${escapeHtml(entry.name)}"
                    aria-label="${escapeHtml(entry.name)}"
                    aria-selected="${selected}"
                    role="option"
                >
                    <span class="emoji-option-char">${entry.char}</span>
                </button>
            `;
        }).join("");
    }

    function updateCategoryButtons() {
        categoriesBox.querySelectorAll("[data-category]").forEach((button) => {
            const active = button.dataset.category === activeCategoryId;
            button.classList.toggle("active", active);
            button.setAttribute("aria-selected", String(active));
        });
    }

    function focusGridOption() {
        const target = grid.querySelector(".emoji-option.selected") || grid.querySelector(".emoji-option");
        if (target) {
            target.focus();
        }
    }

    function setActiveCategory(categoryId) {
        activeCategoryId = categoryId;
        updateCategoryButtons();
        renderGrid();
        focusGridOption();
    }

    function openPicker() {
        if (isOpen) {
            return;
        }

        isOpen = true;
        activeCategoryId = findCategoryId(hiddenInput.value);
        renderCategories();
        renderGrid();
        picker.hidden = false;
        trigger.setAttribute("aria-expanded", "true");
        focusGridOption();
        picker.scrollIntoView({ block: "nearest" });
    }

    function closePicker() {
        if (!isOpen) {
            return;
        }

        isOpen = false;
        picker.hidden = true;
        trigger.setAttribute("aria-expanded", "false");
    }

    function chooseEmoji(emoji) {
        updateSelectedEmoji(emoji);
        closePicker();
        trigger.focus();
    }

    function resetEmoji() {
        updateSelectedEmoji(DEFAULT_DISH_EMOJI);
        closePicker();
        trigger.focus();
    }

    updateSelectedEmoji(initialEmoji);
    trigger.setAttribute("aria-expanded", "false");

    trigger.addEventListener("click", () => {
        if (isOpen) {
            closePicker();
        } else {
            openPicker();
        }
    });

    if (resetButton) {
        resetButton.addEventListener("click", resetEmoji);
    }
    if (resetInsideButton) {
        resetInsideButton.addEventListener("click", resetEmoji);
    }
    if (closeButton) {
        closeButton.addEventListener("click", closePicker);
    }
    if (closeInsideButton) {
        closeInsideButton.addEventListener("click", closePicker);
    }

    categoriesBox.addEventListener("click", (event) => {
        const button = event.target.closest("[data-category]");
        if (button) {
            setActiveCategory(button.dataset.category);
        }
    });

    grid.addEventListener("click", (event) => {
        const button = event.target.closest(".emoji-option");
        if (button) {
            chooseEmoji(button.dataset.emoji);
        }
    });

    field.addEventListener("keydown", (event) => {
        if (event.key === "Escape" && isOpen) {
            event.stopPropagation();
            closePicker();
            trigger.focus();
        }
    });

    overlay.addEventListener("click", (event) => {
        if (!isOpen) {
            return;
        }

        // composedPath фиксирует путь события до возможной перерисовки DOM.
        // contains(event.target) ломается, если target уже отсоединён от DOM.
        const clickedInsideField = typeof event.composedPath === "function"
            ? event.composedPath().includes(field)
            : field.contains(event.target);

        if (!clickedInsideField) {
            closePicker();
        }
    });
}

async function loadDishPhotoSource(file) {
    if (typeof createImageBitmap === "function") {
        try {
            const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
            return {
                image: bitmap,
                width: bitmap.width,
                height: bitmap.height,
                dispose: () => {
                    if (typeof bitmap.close === "function") {
                        bitmap.close();
                    }
                }
            };
        } catch (error) {
            // Некоторые браузеры не поддерживают опцию ориентации.
            // Ниже используем обычный Image с автоматической ориентацией.
        }
    }

    return new Promise((resolve, reject) => {
        const url = URL.createObjectURL(file);
        const image = new Image();

        image.onload = () => resolve({
            image,
            width: image.naturalWidth,
            height: image.naturalHeight,
            dispose: () => URL.revokeObjectURL(url)
        });
        image.onerror = () => {
            URL.revokeObjectURL(url);
            reject(new Error("Не удалось прочитать изображение."));
        };
        image.src = url;
    });
}

function canvasToJpegBlob(canvas, quality) {
    return new Promise((resolve) => {
        if (typeof canvas.toBlob !== "function") {
            resolve(null);
            return;
        }
        canvas.toBlob((blob) => resolve(blob), "image/jpeg", quality);
    });
}

// Уменьшает фото перед отправкой, чтобы админка не грузила многомегабайтные
// оригиналы с телефона. Любая ошибка возвращает исходный файл: серверная
// проверка размера и типа остаётся последней линией защиты.
async function prepareDishPhoto(file) {
    const type = String(file.type || "").toLowerCase();
    if (!["image/jpeg", "image/png", "image/webp"].includes(type)) {
        return file;
    }

    let source;
    try {
        source = await loadDishPhotoSource(file);
    } catch (error) {
        return file;
    }

    try {
        const longestSide = Math.max(source.width, source.height);
        const needsResize = longestSide > DISH_PHOTO_MAX_SIDE;
        const needsReencode = file.size > DISH_PHOTO_REENCODE_BYTES;

        if (!needsResize && !needsReencode) {
            return file;
        }

        const scale = needsResize ? DISH_PHOTO_MAX_SIDE / longestSide : 1;
        const width = Math.max(1, Math.round(source.width * scale));
        const height = Math.max(1, Math.round(source.height * scale));

        const canvas = document.createElement("canvas");
        canvas.width = width;
        canvas.height = height;

        const context = canvas.getContext("2d");
        if (!context) {
            return file;
        }

        context.imageSmoothingEnabled = true;
        context.imageSmoothingQuality = "high";
        // Прозрачный PNG на белом фоне выглядит предсказуемее, чем на чёрном.
        context.fillStyle = "#ffffff";
        context.fillRect(0, 0, width, height);
        context.drawImage(source.image, 0, 0, width, height);

        let blob = await canvasToJpegBlob(canvas, DISH_PHOTO_QUALITY);
        if (blob && blob.size > 1.5 * 1024 * 1024) {
            blob = await canvasToJpegBlob(canvas, 0.7);
        }

        if (!blob || blob.size >= file.size) {
            return file;
        }

        const baseName = String(file.name || "dish-photo").replace(/\.[^.]+$/, "") || "dish-photo";
        return new File([blob], `${baseName}.jpg`, {
            type: "image/jpeg",
            lastModified: Date.now()
        });
    } catch (error) {
        return file;
    } finally {
        source.dispose();
    }
}

function renderDishForm(dish, recipe, categories = state.categories) {
    const isEditing = Boolean(dish);
    const selectedCategoryIds = new Set(
        (Array.isArray(dish?.category_ids) ? dish.category_ids : []).map(Number)
    );
    const rows = recipe.length > 0 ? recipe : [{ name: "", quantity: "", unit: "g" }];
    const currentEmoji = String(dish?.emoji || "").trim() || DEFAULT_DISH_EMOJI;
    const currentMenuType = dish?.menu_type || "home";
    const previousMenuType = ["home", "banquet", "both"].includes(dish?.previous_menu_type)
        ? dish.previous_menu_type
        : "";
    const previousMenuHint = currentMenuType === "hidden" && previousMenuType
        ? ` Прежнее меню: «${escapeHtml(menuTypeLabel(previousMenuType))}».`
        : "";

    function categoryMenuTypes(menuType) {
        if (menuType === "both") {
            return ["home", "banquet"];
        }
        if (menuType === "home" || menuType === "banquet") {
            return [menuType];
        }
        if (menuType === "hidden") {
            const previous = ["home", "banquet", "both"].includes(previousMenuType)
                ? previousMenuType
                : "home";
            return previous === "both" ? ["home", "banquet"] : [previous];
        }
        return [];
    }
    const existingPhotoURL = String(dish?.photo_url || "").trim();
    let selectedPhotoFile = null;
    let removeExistingPhoto = false;
    let selectedPhotoPreviewURL = "";
    let photoPreparePromise = null;
    let photoSelectionToken = 0;

    const datalist = state.ingredients.map((ingredient) => (
        `<option value="${escapeHtml(ingredient.name)}"></option>`
    )).join("");

    const body = `
        <div class="form-grid">
            <div class="form-field form-field-wide">
                <label for="dish-name">Название *</label>
                <input id="dish-name" name="name" maxlength="120" required value="${escapeHtml(dish?.name || "")}">
            </div>

            <div class="form-field form-field-wide">
                <label for="dish-description">Описание</label>
                <textarea id="dish-description" name="description" rows="3" maxlength="1000">${escapeHtml(dish?.description || "")}</textarea>
            </div>

            <div class="form-field">
                <label for="dish-weight">Вес порции, г</label>
                <input id="dish-weight" name="weight" type="number" min="1" step="1" value="${dish?.weight_grams ?? ""}">
            </div>

            <div class="form-field">
                <label for="dish-price">Цена</label>
                <input id="dish-price" name="price" type="number" min="0" step="1" placeholder="Не указана" value="${dish?.price ?? ""}">
            </div>

            <div class="form-field form-field-wide">
                <label for="dish-menu-type">Принадлежность к меню *</label>
                <select id="dish-menu-type" name="menu_type">
                    ${DISH_FILTERS.filter((filter) => filter.value !== "all").map((filter) => `
                        <option value="${filter.value}" ${filter.value === currentMenuType ? "selected" : ""}>
                            ${filter.label}
                        </option>
                    `).join("")}
                </select>
                <p class="hint">
                    «Скрыто» автоматически снимает блюдо с публикации и убирает его из публичного каталога.
                    Чтобы вернуть блюдо, выберите домашнее, банкетное или оба меню.${previousMenuHint}
                </p>
            </div>

            <div class="form-field form-field-wide" id="dish-categories-field">
                <label>Категории</label>
                <p class="hint" id="dish-categories-hint">
                    Можно выбрать несколько категорий или не выбирать ни одной.
                </p>
                <div class="category-choice-list" id="dish-category-options"></div>
            </div>

            <div class="form-field form-field-wide emoji-field" id="dish-emoji-field">
                <label for="dish-emoji-button">Эмодзи блюда</label>

                <div class="emoji-control">
                    <button
                        type="button"
                        class="emoji-trigger"
                        id="dish-emoji-button"
                        aria-haspopup="dialog"
                        aria-expanded="false"
                        aria-controls="dish-emoji-picker"
                    >
                        <span class="emoji-current" id="dish-emoji-current" aria-hidden="true">${escapeHtml(currentEmoji)}</span>
                        <span class="emoji-trigger-text">Выбрать эмодзи</span>
                        <span class="emoji-trigger-chevron" aria-hidden="true">▾</span>
                    </button>

                    <button type="button" class="secondary-button emoji-reset" id="dish-emoji-reset">
                        Сбросить
                    </button>
                </div>

                <input type="hidden" id="dish-emoji" name="emoji" value="${escapeHtml(currentEmoji)}">

                <p class="hint">Нажмите на поле и выберите картинку из каталога.</p>

                <div
                    class="emoji-picker"
                    id="dish-emoji-picker"
                    role="dialog"
                    aria-label="Выбор эмодзи"
                    hidden
                >
                    <div class="emoji-picker-header">
                        <div>
                            <div class="emoji-picker-title">Выберите эмодзи</div>
                            <div class="emoji-picker-subtitle">Каталог продуктов, блюд и напитков</div>
                        </div>
                        <button type="button" class="modal-close emoji-picker-close" id="dish-emoji-close" aria-label="Закрыть выбор эмодзи">×</button>
                    </div>

                    <div class="emoji-categories" id="dish-emoji-categories" role="tablist" aria-label="Категории эмодзи"></div>
                    <div class="emoji-grid" id="dish-emoji-grid" role="listbox" aria-label="Эмодзи"></div>

                    <div class="emoji-picker-footer">
                        <button type="button" class="secondary-button" id="dish-emoji-reset-inside">
                            Сбросить на ${DEFAULT_DISH_EMOJI}
                        </button>
                        <button type="button" class="secondary-button" id="dish-emoji-close-inside">
                            Закрыть
                        </button>
                    </div>
                </div>
            </div>

            <div class="form-field form-field-wide dish-photo-field" id="dish-photo-field">
                <label for="dish-photo-input">Фотография блюда</label>

                <div class="dish-photo-editor">
                    <div class="dish-photo-preview" id="dish-photo-preview">
                        ${existingPhotoURL
                            ? `<img src="${escapeHtml(existingPhotoURL)}" alt="Фотография блюда">`
                            : `<div class="dish-photo-empty">Фото не добавлено</div>`}
                    </div>

                    <div class="dish-photo-controls">
                        <input id="dish-photo-input" type="file" accept="image/jpeg,image/png,image/webp">
                        <button type="button" class="secondary-button" id="dish-photo-remove" disabled>
                            Удалить фото
                        </button>
                        <p class="hint">
                            JPEG, PNG или WebP, до 20 МБ. Фото при необходимости уменьшается до 1600 px перед загрузкой.
                        </p>
                    </div>
                </div>
            </div>

            <div class="form-field form-field-checkbox">
                <label class="checkbox-label">
                    <input id="dish-available" type="checkbox" ${!dish || dish.is_available ? "checked" : ""}>
                    Показывать клиентам
                </label>
                <p class="hint">Блюдо без рецепта нельзя опубликовать.</p>
            </div>
        </div>

        <div class="recipe-section">
            <div class="section-heading">
                <h3>Рецепт и продукты</h3>
                <button type="button" class="secondary-button" id="add-recipe-row">+ Ингредиент</button>
            </div>
            <p class="hint">
                Количество указывается на одну порцию. Итоговый список продуктов для клиента считается автоматически.
            </p>
            <div id="recipe-rows" class="recipe-rows"></div>
            <datalist id="ingredient-options">${datalist}</datalist>
        </div>
    `;

    const { overlay } = openModal({
        title: isEditing ? "Редактировать блюдо" : "Новое блюдо",
        body,
        submitLabel: "Сохранить",
        wide: true,
        onSubmit: async (form) => {
            const name = form.querySelector("#dish-name").value.trim();
            const description = form.querySelector("#dish-description").value.trim();
            const weightRaw = form.querySelector("#dish-weight").value.trim();
            const priceRaw = form.querySelector("#dish-price").value.trim();
            const emoji = form.querySelector("#dish-emoji").value.trim();
            const menuType = form.querySelector("#dish-menu-type").value;
            let isAvailable = form.querySelector("#dish-available").checked;

            if (menuType === "hidden") {
                isAvailable = false;
            }

            if (!name) {
                throw new Error("Укажите название блюда.");
            }
            if (!MENU_TYPE_LABELS[menuType]) {
                throw new Error("Выберите принадлежность к меню.");
            }

            let price = null;
            if (priceRaw !== "") {
                price = Number(priceRaw);
                if (!Number.isFinite(price) || price < 0) {
                    throw new Error("Цена не может быть отрицательной.");
                }
            }

            let weightGrams = null;
            if (weightRaw !== "") {
                weightGrams = Number(weightRaw);
                if (!Number.isFinite(weightGrams) || weightGrams <= 0) {
                    throw new Error("Вес должен быть больше нуля.");
                }
            }

            const ingredients = [];

            for (const row of form.querySelectorAll(".recipe-row")) {
                const ingredientName = row.querySelector(".recipe-name").value.trim();
                const quantityRaw = row.querySelector(".recipe-quantity").value.trim();
                const unit = row.querySelector(".recipe-unit").value;

                if (!ingredientName && !quantityRaw) {
                    continue;
                }
                if (!ingredientName) {
                    throw new Error("Укажите название ингредиента.");
                }
                if (quantityRaw === "") {
                    throw new Error(`Укажите количество для «${ingredientName}».`);
                }

                const quantity = Number(quantityRaw);
                if (!Number.isFinite(quantity) || quantity <= 0) {
                    throw new Error(`Количество для «${ingredientName}» должно быть больше нуля.`);
                }

                ingredients.push({
                    name: ingredientName,
                    quantity,
                    unit
                });
            }

            if (isAvailable && ingredients.length === 0) {
                throw new Error("Добавьте хотя бы один ингредиент или снимите публикацию.");
            }

            const allowedCategoryMenus = categoryMenuTypes(menuType);
            const allowedCategoryIds = new Set();

            for (const allowedMenu of allowedCategoryMenus) {
                for (const category of categories[allowedMenu] || []) {
                    allowedCategoryIds.add(Number(category.id));
                }
            }

            const categoryIds = [...selectedCategoryIds]
                .filter((categoryId) => allowedCategoryIds.has(categoryId));

            const payload = {
                name,
                description,
                weight_grams: weightGrams,
                price,
                emoji: emoji || DEFAULT_DISH_EMOJI,
                is_available: isAvailable,
                menu_type: menuType,
                category_ids: categoryIds,
                ingredients
            };

            let savedDishId = dish?.id;
            let savedMessage = "";

            if (isEditing) {
                await api(`/api/admin/dishes/${dish.id}`, {
                    method: "PUT",
                    body: JSON.stringify(payload)
                });
                savedMessage = "Блюдо сохранено";
            } else {
                const created = await api("/api/admin/dishes", {
                    method: "POST",
                    body: JSON.stringify(payload)
                });
                savedDishId = created.id;
                savedMessage = "Блюдо добавлено";
            }

            if (photoPreparePromise) {
                await photoPreparePromise;
            }

            let photoError = "";

            if (selectedPhotoFile) {
                try {
                    const formData = new FormData();
                    formData.append("photo", selectedPhotoFile, selectedPhotoFile.name || "dish-photo");
                    await api(`/api/admin/dishes/${savedDishId}/photo`, {
                        method: "POST",
                        body: formData
                    });
                } catch (error) {
                    photoError = error.message;
                }
            } else if (removeExistingPhoto && existingPhotoURL) {
                try {
                    await api(`/api/admin/dishes/${savedDishId}/photo`, {
                        method: "DELETE"
                    });
                } catch (error) {
                    photoError = error.message;
                }
            }

            toast(savedMessage, "success");

            if (photoError) {
                toast(`Фото не сохранено: ${humanizeError(photoError)}`, "error");
            }

            if (state.page === "dishes") {
                await loadDishes();
            }
        }
    });

    setupEmojiPicker(overlay, currentEmoji);

    const menuTypeSelect = overlay.querySelector("#dish-menu-type");
    const availableCheckbox = overlay.querySelector("#dish-available");

    function syncVisibilityControls() {
        if (!menuTypeSelect || !availableCheckbox) {
            return;
        }

        const hidden = menuTypeSelect.value === "hidden";
        availableCheckbox.disabled = hidden;

        if (hidden) {
            availableCheckbox.checked = false;
        }
    }

    if (menuTypeSelect && availableCheckbox) {
        menuTypeSelect.addEventListener("change", () => {
            if (menuTypeSelect.value !== "hidden") {
                availableCheckbox.checked = true;
            }
            syncVisibilityControls();
            renderCategoryChoices();
        });
        syncVisibilityControls();
    }

    const categoryOptions = overlay.querySelector("#dish-category-options");
    const categoriesHint = overlay.querySelector("#dish-categories-hint");

    function renderCategoryChoices() {
        if (!categoryOptions || !menuTypeSelect) {
            return;
        }

        const menuTypes = categoryMenuTypes(menuTypeSelect.value);

        if (menuTypes.length === 0) {
            categoryOptions.innerHTML = `<p class="hint">Для этого типа меню категории недоступны.</p>`;
            return;
        }

        categoryOptions.innerHTML = menuTypes.map((menuType) => {
            const list = categories[menuType] || [];
            const heading = menuTypes.length > 1
                ? `<div class="category-choice-title">${escapeHtml(CATEGORY_MENU_LABELS[menuType])}</div>`
                : "";

            if (list.length === 0) {
                return `
                    <div class="category-choice-group">
                        ${heading}
                        <p class="hint">Категорий этого меню пока нет. Добавьте их во вкладке «Фильтры».</p>
                    </div>
                `;
            }

            const options = list.map((category) => {
                const categoryId = Number(category.id);
                const checked = selectedCategoryIds.has(categoryId) ? "checked" : "";

                return `
                    <label class="category-choice">
                        <input type="checkbox" data-category-id="${categoryId}" ${checked}>
                        <span>${escapeHtml(category.name)}</span>
                    </label>
                `;
            }).join("");

            return `
                <div class="category-choice-group">
                    ${heading}
                    <div class="category-choice-items">${options}</div>
                </div>
            `;
        }).join("");

        if (categoriesHint) {
            if (menuTypeSelect.value === "hidden") {
                categoriesHint.textContent = "Блюдо скрыто: категории не показываются клиентам. Доступны категории прежнего меню.";
            } else if (menuTypes.length > 1) {
                categoriesHint.textContent = "Доступны категории домашнего и банкетного меню. Можно выбрать несколько.";
            } else {
                categoriesHint.textContent = `Доступны категории меню «${CATEGORY_MENU_LABELS[menuTypes[0]]}». Можно выбрать несколько.`;
            }
        }
    }

    if (categoryOptions) {
        categoryOptions.addEventListener("change", (event) => {
            const input = event.target.closest("[data-category-id]");
            if (!input) {
                return;
            }

            const categoryId = Number(input.dataset.categoryId);
            if (input.checked) {
                selectedCategoryIds.add(categoryId);
            } else {
                selectedCategoryIds.delete(categoryId);
            }
        });

        renderCategoryChoices();
    }

    const photoInput = overlay.querySelector("#dish-photo-input");
    const photoPreview = overlay.querySelector("#dish-photo-preview");
    const photoRemoveButton = overlay.querySelector("#dish-photo-remove");

    function revokeSelectedPhotoPreview() {
        if (selectedPhotoPreviewURL) {
            URL.revokeObjectURL(selectedPhotoPreviewURL);
            selectedPhotoPreviewURL = "";
        }
    }

    function updatePhotoRemoveButton() {
        if (!photoRemoveButton) {
            return;
        }

        if (selectedPhotoFile) {
            photoRemoveButton.disabled = false;
            photoRemoveButton.textContent = "Отменить выбор";
        } else if (existingPhotoURL && !removeExistingPhoto) {
            photoRemoveButton.disabled = false;
            photoRemoveButton.textContent = "Удалить фото";
        } else if (removeExistingPhoto) {
            photoRemoveButton.disabled = false;
            photoRemoveButton.textContent = "Вернуть фото";
        } else {
            photoRemoveButton.disabled = true;
            photoRemoveButton.textContent = "Удалить фото";
        }
    }

    function renderPhotoPreview() {
        if (!photoPreview) {
            return;
        }

        revokeSelectedPhotoPreview();

        let url = "";
        if (selectedPhotoFile) {
            selectedPhotoPreviewURL = URL.createObjectURL(selectedPhotoFile);
            url = selectedPhotoPreviewURL;
        } else if (existingPhotoURL && !removeExistingPhoto) {
            url = existingPhotoURL;
        }

        if (url) {
            photoPreview.innerHTML = `<img src="${escapeHtml(url)}" alt="Фотография блюда">`;
            const image = photoPreview.querySelector("img");
            if (image) {
                image.addEventListener("error", () => {
                    photoPreview.innerHTML = `<div class="dish-photo-empty">Не удалось загрузить фото</div>`;
                }, { once: true });
            }
        } else {
            photoPreview.innerHTML = `
                <div class="dish-photo-empty">
                    ${removeExistingPhoto ? "Фото будет удалено после сохранения" : "Фото не добавлено"}
                </div>
            `;
        }

        updatePhotoRemoveButton();
    }

    if (photoInput) {
        photoInput.addEventListener("change", () => {
            const token = ++photoSelectionToken;
            const file = photoInput.files && photoInput.files[0] ? photoInput.files[0] : null;

            photoPreparePromise = null;

            if (!file) {
                selectedPhotoFile = null;
                photoInput.disabled = false;
                renderPhotoPreview();
                return;
            }

            const allowedTypes = ["image/jpeg", "image/png", "image/webp"];
            if (file.type && !allowedTypes.includes(file.type)) {
                photoInput.value = "";
                toast("Поддерживаются только JPEG, PNG и WebP.", "error");
                return;
            }

            if (file.size > 20 * 1024 * 1024) {
                photoInput.value = "";
                toast("Файл слишком большой. Максимум 20 МБ.", "error");
                return;
            }

            // Сразу показываем выбранный файл, а сжатие выполняем в фоне.
            // Если оно не удастся, на сервер уйдёт оригинал.
            selectedPhotoFile = file;
            removeExistingPhoto = false;
            renderPhotoPreview();
            photoInput.disabled = true;

            photoPreparePromise = prepareDishPhoto(file).then((prepared) => {
                if (token !== photoSelectionToken) {
                    return;
                }
                if (prepared !== file) {
                    selectedPhotoFile = prepared;
                    renderPhotoPreview();
                }
            }).catch(() => {
                // Ошибка подготовки не должна мешать сохранить блюдо с оригиналом.
            }).finally(() => {
                if (token === photoSelectionToken) {
                    photoPreparePromise = null;
                    photoInput.disabled = false;
                }
            });
        });
    }

    if (photoRemoveButton) {
        photoRemoveButton.addEventListener("click", () => {
            // Отменяем незавершённое сжатие, чтобы его результат не вернул файл.
            photoSelectionToken += 1;
            photoPreparePromise = null;
            if (photoInput) {
                photoInput.disabled = false;
            }

            if (selectedPhotoFile) {
                selectedPhotoFile = null;
                if (photoInput) {
                    photoInput.value = "";
                }
                removeExistingPhoto = false;
            } else if (existingPhotoURL && !removeExistingPhoto) {
                removeExistingPhoto = true;
            } else if (removeExistingPhoto) {
                removeExistingPhoto = false;
            }

            renderPhotoPreview();
        });
    }

    renderPhotoPreview();

    const rowsContainer = overlay.querySelector("#recipe-rows");
    rows.forEach((item) => addRecipeRow(rowsContainer, item));

    overlay.querySelector("#add-recipe-row").addEventListener("click", () => {
        const row = addRecipeRow(rowsContainer);
        row.querySelector(".recipe-name").focus();
    });

    rowsContainer.addEventListener("input", (event) => {
        const row = event.target.closest(".recipe-row");
        if (row && event.target.classList.contains("recipe-name")) {
            syncRecipeRow(row);
        }
    });

    rowsContainer.addEventListener("click", (event) => {
        const removeButton = event.target.closest(".recipe-remove");
        if (removeButton) {
            removeButton.closest(".recipe-row").remove();
        }
    });
}

async function renderDishesPage() {
    const filterButtons = DISH_FILTERS.map((filter) => `
        <button
            type="button"
            class="filter-button ${filter.value === state.dishesFilter ? "active" : ""}"
            data-dish-filter="${filter.value}"
            role="tab"
            aria-selected="${filter.value === state.dishesFilter}"
        >${filter.label}</button>
    `).join("");

    pageContent.innerHTML = `
        <div class="page-actions search-actions">
            <form id="dish-search-form" class="search-form" role="search">
                <input
                    id="dish-search-input"
                    type="search"
                    placeholder="Поиск блюд по названию или описанию"
                    value="${escapeHtml(state.dishesQuery)}"
                    aria-label="Поиск блюд"
                    autocomplete="off"
                >
            </form>
        </div>

        <div class="page-actions dishes-actions">
            <div class="dish-filters" id="dish-filters" role="tablist" aria-label="Фильтр блюд по меню">
                ${filterButtons}
            </div>

            <button class="primary-button" id="add-dish-button">+ Добавить блюдо</button>
        </div>

        <div class="table-container">
            <table class="dishes-table">
                <thead>
                    <tr>
                        <th>Блюдо</th>
                        <th>Вес</th>
                        <th>Цена</th>
                        <th>Рецепт</th>
                        <th>Статус</th>
                        <th>Действия</th>
                    </tr>
                </thead>
                <tbody id="dishes-list">
                    <tr><td colspan="6" class="empty-cell">Загрузка блюд...</td></tr>
                </tbody>
            </table>
        </div>
    `;

    pageContent.querySelector("#add-dish-button").addEventListener("click", () => openDishForm(null));
    pageContent.querySelector("#dishes-list").addEventListener("click", handleDishAction);

    const searchInput = pageContent.querySelector("#dish-search-input");
    pageContent.querySelector("#dish-search-form").addEventListener("submit", (event) => {
        event.preventDefault();
    });
    searchInput.addEventListener("input", () => {
        state.dishesQuery = searchInput.value;
        renderDishesTable();
    });

    pageContent.querySelector("#dish-filters").addEventListener("click", (event) => {
        const button = event.target.closest("[data-dish-filter]");
        if (!button) {
            return;
        }

        const filter = button.dataset.dishFilter;
        if (filter === state.dishesFilter) {
            return;
        }

        state.dishesFilter = filter;

        pageContent.querySelectorAll("[data-dish-filter]").forEach((filterButton) => {
            const active = filterButton.dataset.dishFilter === filter;
            filterButton.classList.toggle("active", active);
            filterButton.setAttribute("aria-selected", String(active));
        });

        renderDishesTable();
    });

    await loadDishes();
}

async function loadIngredientsPage() {
    const tbody = document.querySelector("#ingredients-list");
    if (!tbody) {
        return;
    }

    tbody.innerHTML = `<tr><td colspan="4" class="empty-cell">Загрузка ингредиентов...</td></tr>`;

    try {
        const ingredients = await loadIngredients();
        renderIngredientsTable(ingredients);
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="4" class="empty-cell error-text">${escapeHtml(humanizeError(error.message))}</td></tr>`;
    }
}

// Перевод хранится прямо в названии как "Русский | Español" — та же схема,
// которую разбирает settings.LocalizeText на сервере. Делим по первому "|" и
// считаем перевод заполненным, только если справа есть текст.
function ingredientHasTranslation(name) {
    const value = String(name || "");
    const index = value.indexOf("|");
    return index >= 0 && value.slice(index + 1).trim() !== "";
}

function ingredientIsUnused(ingredient) {
    return (Number(ingredient.dish_count) || 0) === 0;
}

// Общая проверка для таблицы и для счётчиков в чипах. overrides позволяют
// посчитать facet-значение: сколько записей покажет чип с учётом поиска и
// второго фильтра, но без учёта самого себя.
function filteredIngredients(ingredients, overrides = {}) {
    const unusedOnly = overrides.unusedOnly ?? state.ingredientUnusedOnly;
    const untranslatedOnly = overrides.untranslatedOnly ?? state.ingredientUntranslatedOnly;

    return ingredients.filter((ingredient) =>
        matchesQuery([ingredient.name], state.ingredientsQuery)
        && (!unusedOnly || ingredientIsUnused(ingredient))
        && (!untranslatedOnly || !ingredientHasTranslation(ingredient.name))
    );
}

function ingredientFilterCounts(ingredients) {
    return {
        unused: filteredIngredients(ingredients, {
            unusedOnly: true,
            untranslatedOnly: state.ingredientUntranslatedOnly
        }).length,
        untranslated: filteredIngredients(ingredients, {
            unusedOnly: state.ingredientUnusedOnly,
            untranslatedOnly: true
        }).length
    };
}

// Подтягивает состояние и счётчики чипов к текущим фильтрам. Вызывается из
// renderIngredientsTable, поэтому работает и после загрузки списка, и после
// добавления, редактирования и удаления ингредиента.
function syncIngredientFilterChips(ingredients) {
    const container = document.querySelector("#ingredient-filters");
    if (!container) {
        return;
    }

    const counts = ingredientFilterCounts(ingredients);

    container.querySelectorAll("[data-ingredient-filter]").forEach((button) => {
        const filter = button.dataset.ingredientFilter;
        const active = filter === "unused"
            ? state.ingredientUnusedOnly
            : state.ingredientUntranslatedOnly;
        const count = counts[filter] || 0;

        button.classList.toggle("active", active);
        button.setAttribute("aria-pressed", String(active));
        // Нулевой неактивный чип отключаем, чтобы не уводить в пустую таблицу.
        // Активный чип не блокируем, иначе из фильтра нельзя будет выйти.
        button.disabled = count === 0 && !active;

        const badge = button.querySelector("[data-filter-count]");
        if (badge) {
            badge.textContent = String(count);
        }
    });
}

function renderIngredientsTable(ingredients) {
    const tbody = document.querySelector("#ingredients-list");
    if (!tbody) {
        return;
    }

    const visible = filteredIngredients(ingredients);

    syncIngredientFilterChips(ingredients);

    if (visible.length === 0) {
        let message;
        if (normalizeName(state.ingredientsQuery)) {
            message = `Ничего не найдено по запросу «${escapeHtml(state.ingredientsQuery)}».`;
        } else if (state.ingredientUnusedOnly || state.ingredientUntranslatedOnly) {
            message = `Нет ингредиентов под выбранные фильтры.<br>
                <button type="button" class="secondary-button empty-cell-action" data-action="reset-filters">Сбросить фильтры</button>`;
        } else {
            message = "Ингредиентов пока нет.";
        }
        tbody.innerHTML = `<tr><td colspan="4" class="empty-cell">${message}</td></tr>`;
        return;
    }

    tbody.innerHTML = visible.map((ingredient) => {
        const dishCount = Number(ingredient.dish_count) || 0;
        const usage = dishCount > 0
            ? `<button class="action-button ingredient-usage-button" data-action="usage" data-id="${ingredient.id}" aria-label="Показать блюда, где используется ингредиент ${escapeHtml(ingredient.name)}">
                   ${dishCount} ${dishCountNoun(dishCount)}
               </button>`
            : `<span class="muted">—</span>`;

        return `
        <tr>
            <td class="cell-primary" data-label="Название">
                <div class="cell-value cell-title">${escapeHtml(ingredient.name)}</div>
            </td>
            <td data-label="Единица">
                <div class="cell-value">${unitLabel(ingredient.unit)}</div>
            </td>
            <td data-label="Блюда">
                <div class="cell-value">${usage}</div>
            </td>
            <td class="actions-cell" data-label="Действия">
                <div class="cell-value">
                    <button class="action-button" data-action="edit" data-id="${ingredient.id}">
                        Редактировать
                    </button>
                    <button class="action-button action-danger" data-action="delete" data-id="${ingredient.id}">
                        Удалить
                    </button>
                </div>
            </td>
        </tr>
    `;
    }).join("");
}

async function handleIngredientAction(event) {
    const button = event.target.closest("button[data-action]");
    if (!button) {
        return;
    }

    if (button.dataset.action === "reset-filters") {
        state.ingredientUnusedOnly = false;
        state.ingredientUntranslatedOnly = false;
        renderIngredientsTable(state.ingredients);
        return;
    }

    const ingredient = state.ingredients.find((item) => item.id === Number(button.dataset.id));
    if (!ingredient) {
        return;
    }

    if (button.dataset.action === "edit") {
        openIngredientForm(ingredient);
    } else if (button.dataset.action === "usage") {
        await openIngredientUsage(ingredient);
    } else if (button.dataset.action === "delete") {
        await deleteIngredient(ingredient);
    }
}

function openIngredientForm(ingredient) {
    const isEditing = Boolean(ingredient);

    const unitOptions = UNIT_OPTIONS.map((unit) => {
        const selected = (ingredient?.unit || "g") === unit ? "selected" : "";
        return `<option value="${unit}" ${selected}>${unitLabel(unit)}</option>`;
    }).join("");

    const body = `
        <div class="form-grid">
            <div class="form-field form-field-wide">
                <label for="ingredient-name">Название *</label>
                <input id="ingredient-name" maxlength="120" required value="${escapeHtml(ingredient?.name || "")}">
            </div>

            <div class="form-field">
                <label for="ingredient-unit">Единица измерения *</label>
                <select id="ingredient-unit">${unitOptions}</select>
            </div>
        </div>
        <p class="hint">
            Единицу нельзя изменить, если ингредиент уже используется в рецептах. Сначала уберите его из блюд.
        </p>
    `;

    openModal({
        title: isEditing ? "Редактировать ингредиент" : "Новый ингредиент",
        body,
        submitLabel: "Сохранить",
        onSubmit: async (form) => {
            const name = form.querySelector("#ingredient-name").value.trim();
            const unit = form.querySelector("#ingredient-unit").value;

            if (!name) {
                throw new Error("Укажите название ингредиента.");
            }

            const payload = { name, unit };

            if (isEditing) {
                await api(`/api/admin/ingredients/${ingredient.id}`, {
                    method: "PUT",
                    body: JSON.stringify(payload)
                });
                toast("Ингредиент сохранён", "success");
            } else {
                await api("/api/admin/ingredients", {
                    method: "POST",
                    body: JSON.stringify(payload)
                });
                toast("Ингредиент добавлен", "success");
            }

            if (state.page === "ingredients") {
                await loadIngredientsPage();
            }
        }
    });
}

async function fetchIngredientUsage(ingredient) {
    const payload = await api(`/api/admin/ingredients/${ingredient.id}/usage`);
    return Array.isArray(payload?.dishes) ? payload.dishes : [];
}

async function openIngredientUsage(ingredient) {
    try {
        const dishes = await fetchIngredientUsage(ingredient);
        if (dishes.length === 0) {
            toast(`Ингредиент «${ingredient.name}» не используется в блюдах.`, "info");
            return;
        }

        showIngredientUsageModal(ingredient, dishes);
    } catch (error) {
        toast(error.message, "error");
    }
}

function showIngredientUsageModal(ingredient, dishes) {
    const items = dishes.map((dish) => {
        const menuType = dish.menu_type || "home";
        const published = Boolean(dish.is_available) && menuType !== "hidden";
        const emoji = String(dish.emoji || "").trim() || DEFAULT_DISH_EMOJI;
        const status = published
            ? `<span class="status-badge status-published">Опубликовано</span>`
            : `<span class="status-badge status-hidden">Не опубликовано</span>`;

        return `
            <li class="ingredient-usage-item">
                <div class="ingredient-usage-main">
                    <span class="ingredient-usage-emoji" aria-hidden="true">${escapeHtml(emoji)}</span>
                    <div class="ingredient-usage-copy">
                        <div class="ingredient-usage-name">${escapeHtml(dish.name)}</div>
                        <div class="ingredient-usage-meta">
                            <span class="menu-type-badge menu-type-${escapeHtml(menuType)}">${escapeHtml(menuTypeLabel(menuType))}</span>
                            ${status}
                        </div>
                    </div>
                </div>
                <button type="button" class="action-button" data-open-dish="${dish.id}" aria-label="Открыть блюдо ${escapeHtml(dish.name)}">Открыть блюдо</button>
            </li>
        `;
    }).join("");

    const body = `
        <p class="ingredient-usage-intro">
            Ингредиент «<strong>${escapeHtml(ingredient.name)}</strong>» нельзя удалить,
            пока он используется ${usedInDishesLabel(dishes.length)}.
            Уберите его из рецепта или удалите блюдо.
        </p>
        <ul class="ingredient-usage-list">${items}</ul>
    `;

    const modal = openModal({
        title: "Ингредиент используется в блюдах",
        body
    });

    modal.overlay.addEventListener("click", async (event) => {
        const button = event.target.closest("[data-open-dish]");
        if (!button) {
            return;
        }

        const dishID = Number(button.dataset.openDish);
        button.disabled = true;
        modal.close();

        await navigate("dishes");

        const dish = state.dishes.find((item) => item.id === dishID);
        if (dish) {
            await openDishForm(dish);
        } else {
            toast("Не удалось открыть блюдо. Обновите список и попробуйте ещё раз.", "error");
        }
    });
}

async function deleteIngredient(ingredient) {
    // Проверяем использование заранее, чтобы вместо непонятной ошибки
    // показать список блюд с возможностью сразу открыть нужное.
    try {
        const usage = await fetchIngredientUsage(ingredient);
        if (usage.length > 0) {
            showIngredientUsageModal(ingredient, usage);
            return;
        }
    } catch (error) {
        // Если проверка не удалась, пробуем обычное удаление и покажем
        // серверную ошибку, как раньше.
    }

    const confirmed = window.confirm(`Удалить ингредиент «${ingredient.name}»?`);
    if (!confirmed) {
        return;
    }

    try {
        await api(`/api/admin/ingredients/${ingredient.id}`, { method: "DELETE" });
        toast("Ингредиент удалён", "success");
        await loadIngredientsPage();
    } catch (error) {
        if (error.status === 409) {
            try {
                const dishes = await fetchIngredientUsage(ingredient);
                if (dishes.length > 0) {
                    showIngredientUsageModal(ingredient, dishes);
                    return;
                }
            } catch (usageError) {
                // Показываем исходную ошибку ниже.
            }
        }

        toast(error.message, "error");
    }
}

function bulkUnitFromToken(token) {
    const key = String(token || "")
        .trim()
        .toLowerCase()
        .replace(/\s+/g, " ")
        .replace(/\.+$/, "");

    return BULK_UNIT_ALIASES.get(key) || "";
}

// Русская часть хранимого названия "Картошка | Potato" — до первого "|",
// ровно как это делает settings.LocalizeText на сервере.
// В справочнике количество не хранится, поэтому числовой столбец из
// скопированного рецепта просто отбрасываем, а не считаем переводом.
function isBulkQuantityToken(token) {
    return /^\d+(?:[.,]\d+)?$/.test(String(token || "").trim());
}

function bulkRussianPart(name) {
    const value = String(name || "");
    const index = value.indexOf("|");
    return (index >= 0 ? value.slice(0, index) : value).trim();
}

function parseBulkIngredientLine(line) {
    const result = {
        ru: "",
        translation: "",
        unit: "",
        nameError: "",
        unitError: ""
    };

    let namePart = String(line || "").trim();
    let rawUnit = "";

    let columns = null;
    if (namePart.includes("\t")) {
        columns = namePart.split("\t");
    } else if (namePart.includes(";")) {
        columns = namePart.split(";");
    }

    if (columns) {
        columns = columns.map((column) => column.trim());
        while (columns.length > 1 && columns[columns.length - 1] === "") {
            columns.pop();
        }

        if (columns.length > 1) {
            const last = columns[columns.length - 1];
            const unit = bulkUnitFromToken(last);

            if (unit) {
                result.unit = unit;
                columns.pop();
            } else if (columns.length >= 3) {
                rawUnit = last;
                columns.pop();
            }
        }

        if (columns.length > 1 && isBulkQuantityToken(columns[columns.length - 1])) {
            columns.pop();
        }

        namePart = columns.length > 1
            ? `${columns[0]} | ${columns.slice(1).join(" | ")}`
            : (columns[0] || "");
    } else {
        const pipeParts = namePart.split("|").map((part) => part.trim());
        if (pipeParts.length > 1) {
            const unit = bulkUnitFromToken(pipeParts[pipeParts.length - 1]);

            if (unit) {
                result.unit = unit;
                pipeParts.pop();
            }
        }

        if (pipeParts.length > 1 && isBulkQuantityToken(pipeParts[pipeParts.length - 1])) {
            pipeParts.pop();
        }

        namePart = pipeParts.join(" | ");

        if (!result.unit) {
            const match = namePart.match(/^(.*\S)\s+(\S+)$/);
            if (match) {
                const unit = bulkUnitFromToken(match[2]);
                if (unit) {
                    result.unit = unit;
                    namePart = match[1];
                }
            }
        }
    }

    const pipeIndex = namePart.indexOf("|");
    if (pipeIndex >= 0) {
        result.ru = namePart.slice(0, pipeIndex).trim();
        result.translation = namePart.slice(pipeIndex + 1).trim();
    } else {
        result.ru = namePart.trim();
    }

    const storedName = result.translation
        ? `${result.ru} | ${result.translation}`
        : result.ru;

    if (!result.ru) {
        result.nameError = "Укажите название ингредиента.";
    } else if (storedName.length > INGREDIENT_NAME_MAX_LENGTH) {
        result.nameError = `Название длиннее ${INGREDIENT_NAME_MAX_LENGTH} символов.`;
    }

    if (!result.unit) {
        result.unitError = rawUnit
            ? `Неизвестная единица «${rawUnit}». Выберите г, мл или шт.`
            : "Укажите единицу: г, мл или шт.";
    }

    return result;
}

function findSimilarIngredient(ruKey) {
    return state.ingredients.find((ingredient) =>
        normalizeName(bulkRussianPart(ingredient.name)) === ruKey
    ) || null;
}

// Пересчитывает статусы строк: новый / уже есть / похожий / повтор / ошибка.
function refreshBulkRows(rows) {
    const seenExact = new Set();
    const seenRu = new Set();

    for (const row of rows) {
        row.name = row.translation
            ? `${row.ru} | ${row.translation}`
            : row.ru;

        const error = row.nameError || row.unitError;
        if (error) {
            row.status = "error";
            row.statusLabel = error;
            continue;
        }

        const exactKey = normalizeName(row.name);
        const ruKey = normalizeName(row.ru);
        const existing = state.ingredientByKey.get(exactKey);

        if (existing) {
            row.status = "existing";
            row.statusLabel = existing.unit === row.unit
                ? "уже есть"
                : `уже есть с единицей «${unitLabel(existing.unit)}»`;
        } else if (seenExact.has(exactKey)) {
            row.status = "duplicate";
            row.statusLabel = "повтор строки в списке";
        } else if (seenRu.has(ruKey)) {
            row.status = "duplicate";
            row.statusLabel = "похожее название уже есть в списке";
        } else {
            const similar = findSimilarIngredient(ruKey);

            if (similar) {
                row.status = "similar";
                row.statusLabel = `похожий ингредиент: «${similar.name}»`;
            } else {
                row.status = "new";
                row.statusLabel = row.translation
                    ? "новый"
                    : "новый, без перевода";
            }
        }

        seenExact.add(exactKey);
        seenRu.add(ruKey);
    }
}

function parseBulkIngredients(text) {
    const rows = [];
    let nextId = 1;

    for (const line of String(text || "").split(/\r?\n/)) {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith("#")) {
            continue;
        }

        const parsed = parseBulkIngredientLine(line);

        rows.push({
            id: nextId,
            ru: parsed.ru,
            translation: parsed.translation,
            unit: parsed.unit,
            nameError: parsed.nameError,
            unitError: parsed.unitError,
            name: "",
            status: "",
            statusLabel: ""
        });
        nextId += 1;
    }

    refreshBulkRows(rows);
    return rows;
}

function bulkStatusBadge(row) {
    const statusClass = {
        new: "bulk-status-new",
        existing: "bulk-status-muted",
        similar: "bulk-status-warning",
        duplicate: "bulk-status-warning",
        error: "bulk-status-error"
    }[row.status] || "bulk-status-muted";

    return `<span class="bulk-status ${statusClass}">${escapeHtml(row.statusLabel)}</span>`;
}

function bulkPreviewHtml(rows) {
    if (rows.length === 0) {
        return `<p class="hint bulk-preview-empty">Вставьте список — здесь появится предпросмотр.</p>`;
    }

    const unitOptions = (selected) => ["", ...UNIT_OPTIONS].map((unit) => {
        const label = unit ? unitLabel(unit) : "—";
        const isSelected = unit === selected ? "selected" : "";
        return `<option value="${unit}" ${isSelected}>${label}</option>`;
    }).join("");

    const body = rows.map((row) => `
        <tr class="bulk-preview-row${row.status === "error" ? " is-error" : ""}">
            <td class="bulk-preview-name">${escapeHtml(row.ru || "—")}</td>
            <td class="bulk-preview-translation">${row.translation
                ? escapeHtml(row.translation)
                : `<span class="bulk-preview-empty-value">—</span>`}</td>
            <td class="bulk-preview-unit">
                <select class="bulk-unit-select" data-id="${row.id}" aria-label="Единица измерения">
                    ${unitOptions(row.unit)}
                </select>
            </td>
            <td class="bulk-preview-status">${bulkStatusBadge(row)}</td>
            <td class="bulk-preview-remove">
                <button type="button" class="icon-button bulk-remove" data-id="${row.id}" title="Убрать строку" aria-label="Убрать строку">×</button>
            </td>
        </tr>
    `).join("");

    return `
        <div class="table-container bulk-preview-container">
            <table class="bulk-preview-table">
                <thead>
                    <tr>
                        <th>Название</th>
                        <th>Перевод</th>
                        <th>Единица</th>
                        <th>Статус</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody>${body}</tbody>
            </table>
        </div>
    `;
}

function bulkPreviewSummary(rows) {
    if (rows.length === 0) {
        return "";
    }

    let toAdd = 0;
    let skipped = 0;
    let errors = 0;

    for (const row of rows) {
        if (row.status === "new") {
            toAdd += 1;
        } else if (row.status === "error") {
            errors += 1;
        } else {
            skipped += 1;
        }
    }

    const parts = [`К добавлению: ${toAdd}`];
    if (skipped > 0) {
        parts.push(`пропущено: ${skipped}`);
    }
    if (errors > 0) {
        parts.push(`с ошибками: ${errors}`);
    }

    return parts.join(" · ");
}

async function openBulkIngredientForm() {
    try {
        await loadIngredients();
    } catch (error) {
        toast(error.message, "error");
        return;
    }

    let rows = [];

    const body = `
        <div class="form-grid">
            <div class="form-field form-field-wide">
                <label for="bulk-ingredient-text">Список ингредиентов</label>
                <textarea
                    id="bulk-ingredient-text"
                    rows="7"
                    spellcheck="false"
                    placeholder="Одна строка — один ингредиент: Название | Перевод | Единица"
                ></textarea>
                <p class="hint">
                    Формат: <code>Название | Перевод | Единица</code>. Перевод можно не указывать.
                    Единица обязательна: <code>г</code>, <code>мл</code> или <code>шт</code>.
                    Можно вставить из Excel — колонки «Название», «Перевод», «Единица».
                </p>
                <p class="hint">
                    Пример:<br>
                    ${escapeHtml(BULK_INGREDIENT_EXAMPLE).replaceAll("\n", "<br>")}
                </p>
            </div>

            <div class="form-field form-field-wide">
                <div id="bulk-ingredient-preview"></div>
                <p class="hint" id="bulk-ingredient-summary"></p>
            </div>
        </div>
    `;

    const { overlay } = openModal({
        title: "Добавить ингредиенты списком",
        body,
        submitLabel: "Добавить",
        wide: true,
        onSubmit: async (form, { setLoading }) => {
            const toCreate = rows.filter((row) => row.status === "new");

            if (toCreate.length === 0) {
                throw new Error("Нет новых ингредиентов для добавления.");
            }

            setLoading(true);

            const errors = [];
            let created = 0;

            for (const row of toCreate) {
                try {
                    await api("/api/admin/ingredients", {
                        method: "POST",
                        body: JSON.stringify({ name: row.name, unit: row.unit })
                    });
                    created += 1;
                } catch (error) {
                    errors.push(`${row.name}: ${humanizeError(error.message)}`);
                }
            }

            if (created === 0) {
                throw new Error(errors[0] || "Не удалось добавить ингредиенты.");
            }

            const skipped = rows.filter((row) => row.status !== "new" && row.status !== "error").length;
            const withoutTranslation = toCreate.filter((row) => !row.translation).length;

            await loadIngredientsPage();

            const parts = [`Добавлено: ${created}`];
            if (skipped > 0) {
                parts.push(`пропущено: ${skipped}`);
            }
            if (withoutTranslation > 0) {
                parts.push(`без перевода: ${withoutTranslation}`);
            }

            toast(parts.join(" · "), "success");

            if (errors.length > 0) {
                toast(`Не удалось добавить ${errors.length}: ${errors[0]}`, "error");
            }
        }
    });

    const textarea = overlay.querySelector("#bulk-ingredient-text");
    const preview = overlay.querySelector("#bulk-ingredient-preview");
    const summary = overlay.querySelector("#bulk-ingredient-summary");
    const submitButton = overlay.querySelector("#modal-submit");

    const updateControls = () => {
        const toAdd = rows.filter((row) => row.status === "new").length;
        const hasErrors = rows.some((row) => row.status === "error");

        if (submitButton) {
            submitButton.textContent = toAdd > 0 ? `Добавить ${toAdd}` : "Добавить";
            submitButton.disabled = toAdd === 0 || hasErrors;
        }

        if (summary) {
            const text = bulkPreviewSummary(rows);
            summary.textContent = hasErrors && text
                ? `${text} — исправьте ошибки или уберите строки`
                : text;
        }
    };

    const renderPreview = () => {
        if (preview) {
            preview.innerHTML = bulkPreviewHtml(rows);
        }
        updateControls();
    };

    const reparse = () => {
        rows = parseBulkIngredients(textarea ? textarea.value : "");
        renderPreview();
    };

    if (textarea) {
        textarea.addEventListener("input", reparse);
    }

    if (preview) {
        preview.addEventListener("change", (event) => {
            const select = event.target.closest(".bulk-unit-select");
            if (!select) {
                return;
            }

            const row = rows.find((item) => item.id === Number(select.dataset.id));
            if (!row) {
                return;
            }

            row.unit = select.value;
            row.unitError = row.unit ? "" : "Укажите единицу: г, мл или шт.";
            refreshBulkRows(rows);

            const rowElement = select.closest("tr");
            if (rowElement) {
                rowElement.classList.toggle("is-error", row.status === "error");
                const statusCell = rowElement.querySelector(".bulk-preview-status");
                if (statusCell) {
                    statusCell.innerHTML = bulkStatusBadge(row);
                }
            }

            updateControls();
        });

        preview.addEventListener("click", (event) => {
            const button = event.target.closest(".bulk-remove");
            if (!button) {
                return;
            }

            rows = rows.filter((item) => item.id !== Number(button.dataset.id));
            refreshBulkRows(rows);
            renderPreview();
        });
    }

    if (textarea) {
        textarea.focus();
    }
    renderPreview();
}

async function renderIngredientsPage() {
    pageContent.innerHTML = `
        <div class="page-actions search-actions">
            <form id="ingredient-search-form" class="search-form" role="search">
                <input
                    id="ingredient-search-input"
                    type="search"
                    placeholder="Поиск ингредиентов по названию"
                    value="${escapeHtml(state.ingredientsQuery)}"
                    aria-label="Поиск ингредиентов"
                    autocomplete="off"
                >
            </form>
        </div>

        <div class="page-actions ingredient-toolbar">
            <div class="dish-filters ingredient-filters" id="ingredient-filters">
                <button
                    type="button"
                    class="filter-button"
                    data-ingredient-filter="unused"
                    aria-pressed="${state.ingredientUnusedOnly}"
                >Не используются <span class="filter-count" data-filter-count="unused">0</span></button>
                <button
                    type="button"
                    class="filter-button"
                    data-ingredient-filter="untranslated"
                    aria-pressed="${state.ingredientUntranslatedOnly}"
                >Без перевода <span class="filter-count" data-filter-count="untranslated">0</span></button>
            </div>

            <div class="ingredient-actions">
                <button class="secondary-button" id="add-ingredient-bulk-button">+ Добавить списком</button>
                <button class="primary-button" id="add-ingredient-button">+ Добавить ингредиент</button>
            </div>
        </div>

        <div class="table-container">
            <table class="dishes-table">
                <thead>
                    <tr>
                        <th>Название</th>
                        <th>Единица</th>
                        <th>Блюда</th>
                        <th>Действия</th>
                    </tr>
                </thead>
                <tbody id="ingredients-list">
                    <tr><td colspan="4" class="empty-cell">Загрузка ингредиентов...</td></tr>
                </tbody>
            </table>
        </div>

        <p class="hint page-hint">
            Единицу измерения нельзя изменить, если ингредиент уже используется в рецептах.
            Нажмите на количество блюд, чтобы посмотреть, где используется ингредиент.
        </p>
    `;

    pageContent.querySelector("#add-ingredient-button").addEventListener("click", () => openIngredientForm(null));
    pageContent.querySelector("#add-ingredient-bulk-button").addEventListener("click", () => openBulkIngredientForm());
    pageContent.querySelector("#ingredients-list").addEventListener("click", handleIngredientAction);

    const searchInput = pageContent.querySelector("#ingredient-search-input");
    pageContent.querySelector("#ingredient-search-form").addEventListener("submit", (event) => {
        event.preventDefault();
    });
    searchInput.addEventListener("input", () => {
        state.ingredientsQuery = searchInput.value;
        renderIngredientsTable(state.ingredients);
    });

    pageContent.querySelector("#ingredient-filters").addEventListener("click", (event) => {
        const button = event.target.closest("[data-ingredient-filter]");
        if (!button) {
            return;
        }

        const filter = button.dataset.ingredientFilter;
        if (filter === "unused") {
            state.ingredientUnusedOnly = !state.ingredientUnusedOnly;
        } else if (filter === "untranslated") {
            state.ingredientUntranslatedOnly = !state.ingredientUntranslatedOnly;
        }

        renderIngredientsTable(state.ingredients);
    });

    await loadIngredientsPage();
}

function renderCategoriesTable(menu, categories) {
    const tbody = document.querySelector(`#categories-${menu}-list`);
    if (!tbody) {
        return;
    }

    if (categories.length === 0) {
        tbody.innerHTML = `<tr><td colspan="3" class="empty-cell">Категорий пока нет. Нажмите «Добавить».</td></tr>`;
        return;
    }

    tbody.innerHTML = categories.map((category) => {
        const usage = Number(category.dish_count) || 0;

        return `
            <tr>
                <td class="cell-primary" data-label="Название">
                    <div class="cell-value cell-title">${escapeHtml(category.name)}</div>
                </td>
                <td data-label="Блюд">
                    <div class="cell-value">${usage > 0 ? usage : "—"}</div>
                </td>
                <td class="actions-cell" data-label="Действия">
                    <div class="cell-value">
                        <button class="action-button" data-action="edit" data-id="${category.id}" data-menu="${menu}">
                            Редактировать
                        </button>
                        <button class="action-button action-danger" data-action="delete" data-id="${category.id}" data-menu="${menu}">
                            Удалить
                        </button>
                    </div>
                </td>
            </tr>
        `;
    }).join("");
}

async function loadCategoriesPage() {
    const bodies = ["home", "banquet"]
        .map((menu) => document.querySelector(`#categories-${menu}-list`))
        .filter(Boolean);

    bodies.forEach((tbody) => {
        tbody.innerHTML = `<tr><td colspan="3" class="empty-cell">Загрузка категорий...</td></tr>`;
    });

    try {
        const categories = await loadCategories();
        renderCategoriesTable("home", categories.home);
        renderCategoriesTable("banquet", categories.banquet);
    } catch (error) {
        bodies.forEach((tbody) => {
            tbody.innerHTML = `<tr><td colspan="3" class="empty-cell error-text">${escapeHtml(humanizeError(error.message))}</td></tr>`;
        });
    }
}

async function handleCategoryAction(event) {
    const button = event.target.closest("button[data-action]");
    if (!button) {
        return;
    }

    const menu = button.dataset.menu;
    const category = (state.categories[menu] || [])
        .find((item) => item.id === Number(button.dataset.id));

    if (!category) {
        return;
    }

    if (button.dataset.action === "edit") {
        openCategoryForm(category, menu);
    } else if (button.dataset.action === "delete") {
        await deleteCategory(category, menu);
    }
}

function openCategoryForm(category, menu) {
    const isEditing = Boolean(category);
    const menuLabel = CATEGORY_MENU_LABELS[menu] || "";

    const body = `
        <div class="form-grid">
            <div class="form-field form-field-wide">
                <label for="category-name">Название *</label>
                <input id="category-name" maxlength="120" required value="${escapeHtml(category?.name || "")}">
            </div>
        </div>
        <p class="hint">
            Категория относится к меню «${escapeHtml(menuLabel)}». Одинаковые названия в другом меню считаются отдельными категориями.
        </p>
    `;

    openModal({
        title: isEditing ? `Переименовать категорию · ${menuLabel}` : `Новая категория · ${menuLabel}`,
        body,
        submitLabel: "Сохранить",
        onSubmit: async (form) => {
            const name = form.querySelector("#category-name").value.trim();

            if (!name) {
                throw new Error("Укажите название категории.");
            }

            if (isEditing) {
                await api(`/api/admin/categories/${category.id}`, {
                    method: "PUT",
                    body: JSON.stringify({ name })
                });
                toast("Категория сохранена", "success");
            } else {
                await api("/api/admin/categories", {
                    method: "POST",
                    body: JSON.stringify({ name, menu_type: menu })
                });
                toast("Категория добавлена", "success");
            }

            if (state.page === "categories") {
                await loadCategoriesPage();
            }
        }
    });
}

async function deleteCategory(category, menu) {
    const usage = Number(category.dish_count) || 0;
    let message = `Удалить категорию «${category.name}»?`;

    if (usage > 0) {
        message += `\n\nКатегория назначена ${usage} блюд(ам). При удалении она будет снята с этих блюд, сами блюда сохранятся.`;
    }

    if (!window.confirm(message)) {
        return;
    }

    try {
        await api(`/api/admin/categories/${category.id}`, { method: "DELETE" });
        toast("Категория удалена", "success");

        if (state.page === "categories") {
            await loadCategoriesPage();
        }
    } catch (error) {
        toast(error.message, "error");
    }
}

function categoriesGroupHtml(menu) {
    return `
        <section class="category-group">
            <div class="category-group-head">
                <h2>${escapeHtml(CATEGORY_MENU_LABELS[menu])}</h2>
                <button class="primary-button" data-add-category="${menu}">+ Добавить</button>
            </div>

            <div class="table-container">
                <table class="dishes-table">
                    <thead>
                        <tr>
                            <th>Название</th>
                            <th>Блюд</th>
                            <th>Действия</th>
                        </tr>
                    </thead>
                    <tbody id="categories-${menu}-list">
                        <tr><td colspan="3" class="empty-cell">Загрузка категорий...</td></tr>
                    </tbody>
                </table>
            </div>
        </section>
    `;
}

async function renderCategoriesPage() {
    pageContent.innerHTML = `
        <div class="category-groups">
            ${categoriesGroupHtml("home")}
            ${categoriesGroupHtml("banquet")}
        </div>

        <p class="hint page-hint">
            Категории домашнего и банкетного меню независимы. Клиент видит их как фильтры над каталогом выбранного меню.
        </p>
    `;

    pageContent.querySelectorAll("[data-add-category]").forEach((button) => {
        button.addEventListener("click", () => openCategoryForm(null, button.dataset.addCategory));
    });

    ["home", "banquet"].forEach((menu) => {
        pageContent.querySelector(`#categories-${menu}-list`)
            .addEventListener("click", handleCategoryAction);
    });

    await loadCategoriesPage();
}

function renderOrdersTable(orders) {
    const tbody = document.querySelector("#orders-list");
    if (!tbody) {
        return;
    }

    if (orders.length === 0) {
        tbody.innerHTML = `<tr><td colspan="8" class="empty-cell">Заказов пока нет.</td></tr>`;
        return;
    }

    tbody.innerHTML = orders.map((order) => {
        const link = order.token ? buildOrderLink(order.token) : "";
        const linkCell = link
            ? `<a href="${escapeHtml(link)}" target="_blank" rel="noopener">Открыть</a>
               <button class="action-button" data-copy-link="${escapeHtml(link)}">Копировать</button>`
            : `<span class="muted">нет ссылки</span>`;

        const phone = order.customer_phone
            ? `<a href="tel:${escapeHtml(order.customer_phone)}">${escapeHtml(order.customer_phone)}</a>`
            : "—";

        return `
            <tr>
                <td class="cell-primary" data-label="Заказ">
                    <div class="cell-value cell-title"><span class="order-number">#${order.order_id}</span></div>
                </td>
                <td data-label="Дата">
                    <div class="cell-value">${formatDate(order.created_at)}</div>
                </td>
                <td data-label="Клиент">
                    <div class="cell-value">${escapeHtml(order.customer_name || "—")}</div>
                </td>
                <td data-label="Телефон">
                    <div class="cell-value">${phone}</div>
                </td>
                <td data-label="Позиции">
                    <div class="cell-value">${order.item_count}</div>
                </td>
                <td data-label="Сумма">
                    <div class="cell-value">${formatPrice(order.total)}</div>
                </td>
                <td class="order-link-cell" data-label="Ссылка">
                    <div class="cell-value">${linkCell}</div>
                </td>
                <td class="actions-cell" data-label="Действия">
                    <div class="cell-value">
                        <div class="order-row-actions">
                            <button class="action-button" data-action="details" data-id="${order.order_id}">
                                Подробнее
                            </button>
                            <button class="action-button action-danger" data-action="delete" data-id="${order.order_id}">
                                Удалить
                            </button>
                        </div>
                    </div>
                </td>
            </tr>
        `;
    }).join("");
}

async function loadOrders() {
    const tbody = document.querySelector("#orders-list");
    if (!tbody) {
        return;
    }

    tbody.innerHTML = `<tr><td colspan="8" class="empty-cell">Загрузка заказов...</td></tr>`;

    const params = new URLSearchParams({
        limit: String(state.orders.limit),
        offset: String(state.orders.offset)
    });

    if (state.orders.q) {
        params.set("q", state.orders.q);
    }

    try {
        const orders = await api(`/api/admin/orders?${params.toString()}`);
        state.orders.items = orders;
        renderOrdersTable(orders);
        updateOrdersPagination(orders);
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="8" class="empty-cell error-text">${escapeHtml(humanizeError(error.message))}</td></tr>`;
        updateOrdersPagination([]);
    }
}

function updateOrdersPagination(orders) {
    const prev = document.querySelector("#orders-prev");
    const next = document.querySelector("#orders-next");

    if (prev) {
        prev.disabled = state.orders.offset === 0;
    }
    if (next) {
        next.disabled = orders.length < state.orders.limit;
    }
}

async function openOrderDetails(orderId) {
    try {
        const order = await api(`/api/admin/orders/${orderId}`);
        const link = order.token ? buildOrderLink(order.token) : "";

        const items = order.items.map((item) => `
            <tr>
                <td class="cell-primary" data-label="Блюдо">
                    <div class="cell-value cell-title">${escapeHtml(item.dish_name)}</div>
                </td>
                <td data-label="Вес">
                    <div class="cell-value">${item.weight_grams ? `${item.weight_grams} г` : "—"}</div>
                </td>
                <td data-label="Кол-во">
                    <div class="cell-value">${item.quantity}</div>
                </td>
                <td data-label="Цена">
                    <div class="cell-value">${formatPrice(item.unit_price)}</div>
                </td>
                <td data-label="Сумма">
                    <div class="cell-value">${formatPrice(item.line_total)}</div>
                </td>
            </tr>
        `).join("");

        const ingredients = order.ingredients.map((ingredient) => `
            <tr>
                <td class="cell-primary" data-label="Продукт">
                    <div class="cell-value cell-title">${escapeHtml(ingredient.name)}</div>
                </td>
                <td data-label="Количество">
                    <div class="cell-value">${formatQuantity(ingredient.quantity)} ${unitLabel(ingredient.unit)}</div>
                </td>
            </tr>
        `).join("");

        // Customer-authored dishes are a separate order snapshot. They have no
        // price columns and their ingredients never join the shopping list.
        const customDishRows = (Array.isArray(order.custom_dishes) ? order.custom_dishes : [])
            .map((dish) => {
                const customIngredients = Array.isArray(dish.ingredients)
                    ? dish.ingredients
                    : [];
                const customIngredientItems = customIngredients.map((ingredient) => `
                    <div class="custom-dish-ingredient">
                        <span>${escapeHtml(ingredient.name)}</span>
                        <span>${escapeHtml(ingredient.quantity_text)}</span>
                    </div>
                `).join("");

                return `
                    <tr>
                        <td class="cell-primary" data-label="Блюдо">
                            <div class="cell-value">
                                <div class="cell-title">${escapeHtml(dish.name)}</div>
                                ${dish.description ? `<div class="muted small">${escapeHtml(dish.description)}</div>` : ""}
                            </div>
                        </td>
                        <td data-label="Кол-во">
                            <div class="cell-value">${dish.quantity}</div>
                        </td>
                        <td data-label="Ингредиенты">
                            <div class="cell-value custom-dish-ingredients">
                                ${customIngredientItems || `<span class="muted">—</span>`}
                            </div>
                        </td>
                    </tr>
                `;
            }).join("");

        const customDishesBlock = customDishRows
            ? `
                <h3 class="details-title">Блюда клиента</h3>
                <div class="table-container compact-container">
                    <table class="dishes-table compact">
                        <thead>
                            <tr>
                                <th>Блюдо</th>
                                <th>Кол-во</th>
                                <th>Ингредиенты</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${customDishRows}
                        </tbody>
                    </table>
                </div>
            `
            : "";

        const linkBlock = link
            ? `<div class="order-link-block">
                   <div class="muted small">Ссылка для клиента</div>
                   <a href="${escapeHtml(link)}" target="_blank" rel="noopener">${escapeHtml(link)}</a>
                   <button class="action-button" data-copy-link="${escapeHtml(link)}">Копировать</button>
               </div>`
            : `<p class="muted">У этого заказа нет ссылки — он создан до включения ссылок.</p>`;

        const body = `
            <div class="order-meta">
                <div><span class="muted">Клиент:</span> ${escapeHtml(order.customer_name || "—")}</div>
                <div><span class="muted">Телефон:</span> ${escapeHtml(order.customer_phone || "—")}</div>
                <div><span class="muted">Дата:</span> ${formatDate(order.created_at)}</div>
                <div><span class="muted">Комментарий:</span> ${escapeHtml(order.comment || "—")}</div>
            </div>

            ${linkBlock}

            <h3 class="details-title">Блюда</h3>
            <div class="table-container compact-container">
                <table class="dishes-table compact">
                    <thead>
                        <tr>
                            <th>Блюдо</th>
                            <th>Вес</th>
                            <th>Кол-во</th>
                            <th>Цена</th>
                            <th>Сумма</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${items || `<tr><td colspan="5" class="empty-cell">Нет позиций</td></tr>`}
                    </tbody>
                </table>
            </div>

            ${customDishesBlock}

            <h3 class="details-title">Продукты для закупки</h3>
            <div class="table-container compact-container">
                <table class="dishes-table compact">
                    <thead>
                        <tr>
                            <th>Продукт</th>
                            <th>Количество</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${ingredients || `<tr><td colspan="2" class="empty-cell">Нет продуктов</td></tr>`}
                    </tbody>
                </table>
            </div>

            <div class="order-total">
                Итого: <strong>${formatPrice(order.total)}</strong>
            </div>
        `;

        openModal({
            title: `Заказ #${order.order_id}`,
            body,
            wide: true,
            footer: ""
        });
    } catch (error) {
        toast(error.message, "error");
    }
}

async function deleteOrder(orderId, button) {
    const confirmed = window.confirm(
        "Вы действительно хотите удалить этот заказ? Это действие нельзя отменить"
    );

    if (!confirmed) {
        return;
    }

    button.disabled = true;

    try {
        await api(`/api/admin/orders/${orderId}`, { method: "DELETE" });
        toast(`Заказ #${orderId} удалён`, "success");
        await loadOrders();
    } catch (error) {
        toast(error.message, "error");
        button.disabled = false;
    }
}

async function handleOrderAction(event) {
    const button = event.target.closest("button[data-action]");
    if (!button) {
        return;
    }

    if (button.dataset.action === "details") {
        await openOrderDetails(Number(button.dataset.id));
    } else if (button.dataset.action === "delete") {
        await deleteOrder(Number(button.dataset.id), button);
    }
}

function contentDispositionFilename(header) {
    if (!header) {
        return "";
    }

    const utf8 = header.match(/filename\*=UTF-8''([^;]+)/i);
    if (utf8) {
        try {
            return decodeURIComponent(utf8[1]);
        } catch (error) {
            return utf8[1];
        }
    }

    const ascii = header.match(/filename="?([^";]+)"?/i);
    return ascii ? ascii[1] : "";
}

async function handleOrdersExport(event) {
    event.preventDefault();

    const form = event.currentTarget;
    const startInput = form.querySelector("#export-start-date");
    const endInput = form.querySelector("#export-end-date");
    const start = startInput.value;
    const end = endInput.value;

    if (!start || !end) {
        toast("Укажите дату начала и дату окончания периода.", "error");
        return;
    }

    if (start > end) {
        toast("Дата начала не может быть позже даты окончания.", "error");
        return;
    }

    const button = form.querySelector('button[type="submit"]');
    const initialLabel = button.textContent;
    button.disabled = true;
    button.textContent = "Формируем Excel…";

    const params = new URLSearchParams({
        start_date: start,
        end_date: end
    });

    try {
        const response = await fetch(`/api/admin/orders/export?${params.toString()}`, {
            cache: "no-store"
        });

        if (response.status === 401) {
            throw new Error("Требуется авторизация. Введите логин и пароль в окне браузера и обновите страницу.");
        }

        if (!response.ok) {
            const text = (await response.text()).trim();
            throw new Error(text || `Ошибка ${response.status}`);
        }

        const blob = await response.blob();
        const filename = contentDispositionFilename(response.headers.get("Content-Disposition"))
            || `orders_${start}_${end}.xlsx`;
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");

        link.href = url;
        link.download = filename;
        document.body.appendChild(link);
        link.click();
        link.remove();
        window.setTimeout(() => URL.revokeObjectURL(url), 0);

        toast("Excel-файл сформирован и скачивается.", "success");
    } catch (error) {
        toast(humanizeError(error.message), "error");
    } finally {
        button.disabled = false;
        button.textContent = initialLabel;
    }
}

async function renderOrdersPage() {
    pageContent.innerHTML = `
        <div class="page-actions orders-actions">
            <form id="order-search-form" class="search-form">
                <input id="order-search-input" placeholder="Поиск по телефону или имени" value="${escapeHtml(state.orders.q)}">
                <button class="primary-button" type="submit">Найти</button>
            </form>
        </div>

        <section class="export-panel">
            <div class="export-panel-heading">
                <h2>Экспорт заказов в Excel</h2>
                <p class="muted small">Выберите период включительно и скачайте файл с заказами, позициями и ингредиентами.</p>
            </div>
            <form id="orders-export-form" class="export-form">
                <label class="export-field">
                    <span>Дата начала</span>
                    <input id="export-start-date" name="start_date" type="date" required>
                </label>
                <label class="export-field">
                    <span>Дата окончания</span>
                    <input id="export-end-date" name="end_date" type="date" required>
                </label>
                <button class="primary-button" type="submit">Скачать Excel</button>
            </form>
        </section>

        <div class="table-container">
            <table class="dishes-table">
                <thead>
                    <tr>
                        <th>№</th>
                        <th>Дата</th>
                        <th>Клиент</th>
                        <th>Телефон</th>
                        <th>Позиции</th>
                        <th>Сумма</th>
                        <th>Ссылка</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody id="orders-list">
                    <tr><td colspan="8" class="empty-cell">Загрузка заказов...</td></tr>
                </tbody>
            </table>
        </div>

        <div class="pagination">
            <button class="secondary-button" id="orders-prev" type="button">Назад</button>
            <button class="secondary-button" id="orders-next" type="button">Вперёд</button>
        </div>
    `;

    const searchForm = pageContent.querySelector("#order-search-form");
    const searchInput = pageContent.querySelector("#order-search-input");

    searchForm.addEventListener("submit", async (event) => {
        event.preventDefault();
        state.orders.q = searchInput.value.trim();
        state.orders.offset = 0;
        await loadOrders();
    });

    pageContent.querySelector("#orders-export-form").addEventListener("submit", handleOrdersExport);

    pageContent.querySelector("#orders-prev").addEventListener("click", async () => {
        if (state.orders.offset === 0) {
            return;
        }
        state.orders.offset = Math.max(0, state.orders.offset - state.orders.limit);
        await loadOrders();
    });

    pageContent.querySelector("#orders-next").addEventListener("click", async () => {
        state.orders.offset += state.orders.limit;
        await loadOrders();
    });

    pageContent.querySelector("#orders-list").addEventListener("click", handleOrderAction);

    await loadOrders();
}

const OVERVIEW_PERIODS = [7, 30, 90];

function overviewPeriodLabel(days) {
    return `Последние ${days} ${russianPlural(days, "день", "дня", "дней")}`;
}

function russianPlural(count, one, few, many) {
    const value = Math.abs(Number(count) || 0) % 100;
    const last = value % 10;

    if (value > 10 && value < 20) {
        return many;
    }
    if (last > 1 && last < 5) {
        return few;
    }
    if (last === 1) {
        return one;
    }
    return many;
}

function parseOverviewDate(value) {
    const parts = String(value || "").split("-").map(Number);
    if (parts.length !== 3 || parts.some((part) => !Number.isFinite(part))) {
        return null;
    }

    const [year, month, day] = parts;
    const date = new Date(year, month - 1, day);
    return Number.isNaN(date.getTime()) ? null : date;
}

function formatOverviewRange(period) {
    const start = parseOverviewDate(period && period.start);
    const end = parseOverviewDate(period && period.end);

    if (!start || !end) {
        return "—";
    }

    const sameYear = start.getFullYear() === end.getFullYear();
    const sameMonth = sameYear && start.getMonth() === end.getMonth();
    const startText = start.toLocaleDateString("ru-RU", {
        day: "numeric",
        month: "long",
        ...(sameYear ? {} : { year: "numeric" })
    });
    const endText = end.toLocaleDateString("ru-RU", {
        day: "numeric",
        month: "long",
        year: "numeric"
    });

    if (sameMonth) {
        return `${start.getDate()}–${endText}`;
    }
    return `${startText} — ${endText}`;
}

function formatOverviewDateLong(value) {
    const date = parseOverviewDate(value);
    if (!date) {
        return "—";
    }

    return date.toLocaleDateString("ru-RU", {
        weekday: "short",
        day: "numeric",
        month: "long",
        year: "numeric"
    });
}

function formatOverviewDay(value) {
    const date = parseOverviewDate(value);
    if (!date) {
        return value || "";
    }

    return date.toLocaleDateString("ru-RU", {
        day: "numeric",
        month: "short"
    });
}

function niceCeil(value) {
    const number = Number(value) || 0;
    if (number <= 0) {
        return 1;
    }

    const power = Math.pow(10, Math.floor(Math.log10(number)));
    const normalized = number / power;
    const step = normalized <= 1 ? 1 : normalized <= 2 ? 2 : normalized <= 5 ? 5 : 10;

    return step * power;
}

function smoothPath(points) {
    if (points.length === 0) {
        return "";
    }
    if (points.length === 1) {
        return `M ${points[0].x} ${points[0].y}`;
    }

    let path = `M ${points[0].x} ${points[0].y}`;

    for (let index = 0; index < points.length - 1; index += 1) {
        const previous = points[index - 1] || points[index];
        const current = points[index];
        const next = points[index + 1];
        const afterNext = points[index + 2] || next;

        const control1X = current.x + (next.x - previous.x) / 6;
        const control1Y = current.y + (next.y - previous.y) / 6;
        const control2X = next.x - (afterNext.x - current.x) / 6;
        const control2Y = next.y - (afterNext.y - current.y) / 6;

        path += ` C ${control1X} ${control1Y}, ${control2X} ${control2Y}, ${next.x} ${next.y}`;
    }

    return path;
}

function overviewDelta(current, previous) {
    const currentValue = current === null || current === undefined ? null : Number(current);
    const previousValue = previous === null || previous === undefined ? null : Number(previous);

    if (
        currentValue === null ||
        previousValue === null ||
        !Number.isFinite(currentValue) ||
        !Number.isFinite(previousValue)
    ) {
        return null;
    }

    if (previousValue === 0) {
        if (currentValue === 0) {
            return { text: "0%", tone: "flat", title: "Без изменений" };
        }
        return { text: "—", tone: "flat", title: "Нет базы для сравнения" };
    }

    const percent = ((currentValue - previousValue) / previousValue) * 100;
    if (Math.abs(percent) < 0.05) {
        return { text: "0%", tone: "flat", title: "Без изменений" };
    }

    const rounded = Math.abs(percent) >= 100
        ? Math.round(percent)
        : Math.round(percent * 10) / 10;
    const sign = rounded > 0 ? "+" : "−";
    const text = `${sign}${Math.abs(rounded).toLocaleString("ru-RU", {
        maximumFractionDigits: 1
    })}%`;

    return {
        text,
        tone: rounded > 0 ? "up" : "down",
        title: "По сравнению с предыдущим периодом"
    };
}

function overviewDeltaHtml(delta) {
    if (!delta) {
        return "";
    }

    return `<span class="metric-delta is-${delta.tone}" title="${escapeHtml(delta.title || "")}">${escapeHtml(delta.text)}</span>`;
}

function overviewMetricCard(label, value, sub, delta) {
    return `
        <article class="metric-card">
            <div class="metric-card-top">
                <span class="metric-label">${escapeHtml(label)}</span>
                ${overviewDeltaHtml(delta)}
            </div>
            <div class="metric-value">${escapeHtml(value)}</div>
            <div class="metric-sub">${escapeHtml(sub)}</div>
        </article>
    `;
}

function overviewTopDishesHtml(dishes) {
    if (!dishes.length) {
        return `<div class="overview-empty">За выбранный период ещё нет заказанных блюд.</div>`;
    }

    const maxPortions = Math.max(...dishes.map((dish) => Number(dish.portions) || 0), 1);

    return `
        <ol class="dish-ranking">
            ${dishes.map((dish, index) => {
                const portions = Number(dish.portions) || 0;
                const width = Math.max(5, Math.round((portions / maxPortions) * 100));
                return `
                    <li class="dish-ranking-item">
                        <span class="dish-rank ${index < 3 ? "is-top" : ""}">${index + 1}</span>
                        <div class="dish-ranking-body">
                            <div class="dish-ranking-line">
                                <span class="dish-ranking-name" title="${escapeHtml(dish.dish_name)}">${escapeHtml(dish.dish_name)}</span>
                                <span class="dish-ranking-value">${formatQuantity(portions)} ${russianPlural(portions, "порция", "порции", "порций")}</span>
                            </div>
                            <div class="dish-bar-track">
                                <span class="dish-bar-fill" style="--bar:${width}%"></span>
                            </div>
                        </div>
                    </li>
                `;
            }).join("")}
        </ol>
    `;
}

function overviewRecentOrdersHtml(orders) {
    if (!orders.length) {
        return `<div class="overview-empty">За выбранный период заказов пока нет.</div>`;
    }

    return `
        <div class="overview-recent-list">
            ${orders.map((order) => {
                const total = hasPrice(order.total)
                    ? formatMoney(order.total, order.currency)
                    : "Стоимость уточняется";
                const phone = order.customer_phone
                    ? `<a href="tel:${escapeHtml(order.customer_phone)}">${escapeHtml(order.customer_phone)}</a>`
                    : "";

                return `
                    <article class="recent-order">
                        <div class="recent-order-main">
                            <div class="recent-order-head">
                                <span class="order-number">#${order.order_id}</span>
                                <span class="recent-order-date">${formatDate(order.created_at)}</span>
                            </div>
                            <div class="recent-order-customer">
                                ${escapeHtml(order.customer_name || "Без имени")}
                                ${phone ? `<span class="recent-order-phone">· ${phone}</span>` : ""}
                            </div>
                            <div class="recent-order-meta">
                                ${order.item_count} ${russianPlural(order.item_count, "позиция", "позиции", "позиций")}
                                · ${formatQuantity(order.portion_count)} ${russianPlural(order.portion_count, "порция", "порции", "порций")}
                            </div>
                        </div>
                        <div class="recent-order-side">
                            <span class="recent-order-total">${total}</span>
                            <button class="action-button" type="button" data-overview-order="${order.order_id}">
                                Подробнее
                            </button>
                        </div>
                    </article>
                `;
            }).join("")}
        </div>
    `;
}

function overviewNotesHtml(data) {
    const current = data.current;
    const otherCurrencies = (current.currency_breakdown || [])
        .filter((item) => item.currency !== data.currency && item.orders > 0);
    const notes = [];

    if (otherCurrencies.length > 0) {
        const list = otherCurrencies.map((item) => {
            const orders = `${item.orders} ${russianPlural(item.orders, "заказ", "заказа", "заказов")}`;
            return `${escapeHtml(item.currency)} — ${formatMoney(item.total, item.currency)} (${orders})`;
        }).join(", ");

        notes.push(`
            <div class="overview-note">
                Сумма и средний чек показаны в ${escapeHtml(data.currency)}.
                Заказы в других валютах: ${list}.
            </div>
        `);
    }

    if (current.unknown_total_orders > 0) {
        const count = current.unknown_total_orders;
        notes.push(`
            <div class="overview-note">
                ${count} ${russianPlural(count, "заказ", "заказа", "заказов")}
                без известной суммы не ${russianPlural(count, "включён", "включены", "включены")}
                в сумму и средний чек.
            </div>
        `);
    }

    return notes.length > 0
        ? `<div class="overview-notes">${notes.join("")}</div>`
        : "";
}

function overviewLoadingHtml() {
    return `
        <div class="overview-skeleton-page" role="status" aria-label="Загрузка аналитики">
            <div class="metric-grid">
                ${Array.from({ length: 4 }).map(() => `
                    <div class="overview-skeleton overview-skeleton-card"></div>
                `).join("")}
            </div>
            <div class="overview-skeleton overview-skeleton-chart"></div>
            <div class="overview-skeleton overview-skeleton-list"></div>
        </div>
    `;
}

function updateOverviewPeriodButtons() {
    pageContent.querySelectorAll("[data-overview-days]").forEach((button) => {
        const days = Number(button.dataset.overviewDays);
        const active = days === state.overview.days;
        button.classList.toggle("active", active);
        button.setAttribute("aria-pressed", String(active));
    });
}

function setOverviewRangeLabels(data) {
    const value = pageContent.querySelector("#overview-range-value");
    const previous = pageContent.querySelector("#overview-range-previous");

    if (!value || !previous) {
        return;
    }

    if (!data) {
        value.textContent = overviewPeriodLabel(state.overview.days);
        previous.textContent = "Сравнение с предыдущим периодом";
        return;
    }

    value.textContent = formatOverviewRange(data.period);
    previous.textContent = `Сравнение с ${formatOverviewRange(data.previous_period)}`;
}

function renderOverviewChart() {
    const data = state.overview.data;
    const shell = pageContent.querySelector("#overview-chart-shell");

    if (!data || !shell) {
        return;
    }

    const canvas = shell.querySelector(".overview-chart-canvas");
    if (!canvas) {
        return;
    }

    const width = Math.max(Math.round(shell.getBoundingClientRect().width || shell.clientWidth || 0), 260);
    const compact = width < 560;
    const height = compact ? 250 : 300;
    const padding = {
        top: 18,
        right: compact ? 44 : 64,
        bottom: 30,
        left: compact ? 38 : 52
    };
    const plotWidth = Math.max(width - padding.left - padding.right, 10);
    const plotHeight = Math.max(height - padding.top - padding.bottom, 10);
    const series = Array.isArray(data.series) ? data.series : [];
    const count = series.length;
    const visible = state.overview.chartSeries;
    const maxOrdersRaw = series.reduce((max, point) => Math.max(max, Number(point.orders) || 0), 0);
    const maxTotalRaw = series.reduce((max, point) => Math.max(max, Number(point.total) || 0), 0);
    const maxOrders = Math.max(4, Math.ceil(maxOrdersRaw / 4) * 4);
    const maxTotal = niceCeil(maxTotalRaw);
    const baseY = padding.top + plotHeight;

    const xAt = (index) => {
        if (count <= 1) {
            return padding.left + plotWidth / 2;
        }
        return padding.left + (index / (count - 1)) * plotWidth;
    };
    const yOrders = (value) => padding.top + plotHeight - ((Number(value) || 0) / maxOrders) * plotHeight;
    const yTotal = (value) => padding.top + plotHeight - ((Number(value) || 0) / maxTotal) * plotHeight;

    const orderPoints = series.map((point, index) => ({
        x: xAt(index),
        y: yOrders(point.orders)
    }));
    const totalPoints = series.map((point, index) => ({
        x: xAt(index),
        y: yTotal(point.total)
    }));

    const gridCount = 4;
    let svg = `
        <svg viewBox="0 0 ${width} ${height}" width="${width}" height="${height}" role="img"
             aria-label="Динамика заказов и суммы оформленных заказов">
            <defs>
                <linearGradient id="overview-orders-fill" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" class="chart-gradient-start"></stop>
                    <stop offset="100%" class="chart-gradient-end"></stop>
                </linearGradient>
            </defs>
    `;

    for (let step = 0; step <= gridCount; step += 1) {
        const ratio = step / gridCount;
        const y = padding.top + plotHeight * ratio;

        svg += `<line class="chart-grid-line" x1="${padding.left}" x2="${padding.left + plotWidth}" y1="${y}" y2="${y}"></line>`;

        if (visible.orders && (maxOrdersRaw > 0 || step === gridCount)) {
            const label = maxOrders * (1 - ratio);
            svg += `<text class="chart-axis-label" x="${padding.left - 8}" y="${y + 4}" text-anchor="end">${escapeHtml(formatAmount(Math.round(label)))}</text>`;
        }
        if (visible.total && (maxTotalRaw > 0 || step === gridCount)) {
            const label = maxTotal * (1 - ratio);
            svg += `<text class="chart-axis-label chart-axis-total" x="${padding.left + plotWidth + 8}" y="${y + 4}" text-anchor="start">${escapeHtml(formatCompactAmount(Math.round(label)))}</text>`;
        }
    }

    const labelCount = compact ? 4 : 6;
    const labelIndices = new Set();
    if (count <= 1) {
        labelIndices.add(0);
    } else {
        const totalLabels = Math.min(labelCount, count);
        for (let index = 0; index < totalLabels; index += 1) {
            labelIndices.add(Math.round((index * (count - 1)) / (totalLabels - 1)));
        }
    }

    labelIndices.forEach((index) => {
        const point = series[index];
        if (!point) {
            return;
        }
        const x = xAt(index);
        svg += `<text class="chart-axis-label" x="${x}" y="${height - 8}" text-anchor="middle">${escapeHtml(formatOverviewDay(point.date))}</text>`;
    });

    if (visible.orders && count > 0) {
        const area = `${smoothPath(orderPoints)} L ${orderPoints[orderPoints.length - 1].x} ${baseY} L ${orderPoints[0].x} ${baseY} Z`;
        svg += `<path class="chart-area-orders" d="${area}"></path>`;
        svg += `<path class="chart-line-orders" d="${smoothPath(orderPoints)}"></path>`;

        if (count <= 14) {
            orderPoints.forEach((point) => {
                svg += `<circle class="chart-dot-orders" cx="${point.x}" cy="${point.y}" r="3"></circle>`;
            });
        }
    }

    if (visible.total && count > 0) {
        svg += `<path class="chart-line-total" d="${smoothPath(totalPoints)}"></path>`;

        if (count <= 14) {
            totalPoints.forEach((point) => {
                svg += `<circle class="chart-dot-total" cx="${point.x}" cy="${point.y}" r="2.6"></circle>`;
            });
        }
    }

    svg += `
            <g class="chart-hover" opacity="0">
                <line class="chart-hover-line" x1="0" x2="0" y1="${padding.top}" y2="${baseY}"></line>
                <circle class="chart-hover-dot chart-dot-orders" cx="0" cy="0" r="4"></circle>
                <circle class="chart-hover-dot chart-dot-total" cx="0" cy="0" r="4"></circle>
            </g>
        </svg>
    `;

    canvas.innerHTML = svg;

    shell.querySelectorAll(".overview-chart-empty").forEach((element) => element.remove());
    if (!series.some((point) => Number(point.orders) > 0)) {
        const empty = document.createElement("div");
        empty.className = "overview-chart-empty";
        empty.textContent = "За выбранный период заказов нет";
        shell.appendChild(empty);
    }

    const svgElement = canvas.querySelector("svg");
    const tooltip = shell.querySelector(".overview-chart-tooltip");
    const hoverGroup = svgElement.querySelector(".chart-hover");
    const hoverLine = svgElement.querySelector(".chart-hover-line");
    const hoverOrderDot = hoverGroup.querySelector(".chart-dot-orders");
    const hoverTotalDot = hoverGroup.querySelector(".chart-dot-total");

    const hideTooltip = () => {
        hoverGroup.setAttribute("opacity", "0");
        if (tooltip) {
            tooltip.hidden = true;
        }
    };

    const showTooltip = (event) => {
        if (count === 0) {
            return;
        }

        const rect = svgElement.getBoundingClientRect();
        if (!rect.width || !rect.height) {
            return;
        }

        const viewX = (event.clientX - rect.left) * (width / rect.width);
        const ratio = count <= 1 ? 0 : (viewX - padding.left) / plotWidth;
        const index = Math.min(Math.max(Math.round(ratio * (count - 1)), 0), count - 1);
        const point = series[index];
        const x = xAt(index);

        hoverLine.setAttribute("x1", x);
        hoverLine.setAttribute("x2", x);
        hoverGroup.setAttribute("opacity", "1");

        hoverOrderDot.style.display = visible.orders ? "" : "none";
        hoverTotalDot.style.display = visible.total ? "" : "none";
        hoverOrderDot.setAttribute("cx", x);
        hoverOrderDot.setAttribute("cy", yOrders(point.orders));
        hoverTotalDot.setAttribute("cx", x);
        hoverTotalDot.setAttribute("cy", yTotal(point.total));

        if (tooltip) {
            tooltip.innerHTML = `
                <div class="chart-tooltip-date">${escapeHtml(formatOverviewDateLong(point.date))}</div>
                <div class="chart-tooltip-row">
                    <span><i class="chart-tooltip-dot is-orders"></i>Заказы</span>
                    <strong>${formatAmount(point.orders)}</strong>
                </div>
                <div class="chart-tooltip-row">
                    <span><i class="chart-tooltip-dot is-total"></i>Сумма</span>
                    <strong>${escapeHtml(formatMoney(point.total, data.currency))}</strong>
                </div>
            `;
            tooltip.hidden = false;

            const scaleX = rect.width / width;
            const left = x * scaleX;
            tooltip.style.left = `${Math.max(8, Math.min(left, rect.width - 8))}px`;
            tooltip.style.top = `${Math.max(8, padding.top * (rect.height / height))}px`;
            tooltip.classList.toggle("is-right", left > rect.width * 0.62);
        }
    };

    svgElement.addEventListener("pointermove", showTooltip);
    svgElement.addEventListener("pointerdown", showTooltip);
    svgElement.addEventListener("pointerleave", hideTooltip);
    svgElement.addEventListener("pointercancel", hideTooltip);
}

function renderOverviewBody(data) {
    const body = pageContent.querySelector("#overview-body");
    if (!body) {
        return;
    }

    setOverviewRangeLabels(data);

    const current = data.current;
    const previous = data.previous;
    const currency = data.currency;
    const hasOrders = current.orders > 0;
    const hasKnownTotal = current.orders_with_total > 0;
    const totalValue = hasKnownTotal ? formatMoney(current.total, currency) : "—";
    const totalSub = hasKnownTotal
        ? `По ${current.orders_with_total} ${russianPlural(current.orders_with_total, "заказу", "заказам", "заказам")} с известной суммой`
        : "Нет заказов с известной суммой";
    const avgValue = current.average_check === null
        ? "—"
        : formatMoney(current.average_check, currency);
    const avgSub = current.average_check === null
        ? "Нет заказов с известной суммой"
        : `По ${current.orders_with_total} ${russianPlural(current.orders_with_total, "заказу", "заказам", "заказам")} с известной суммой`;

    const cards = [
        overviewMetricCard(
            "Заказы",
            formatAmount(current.orders),
            "За выбранный период",
            overviewDelta(current.orders, previous.orders)
        ),
        overviewMetricCard(
            "Сумма оформленных заказов",
            totalValue,
            totalSub,
            overviewDelta(hasKnownTotal ? current.total : null, previous.orders_with_total > 0 ? previous.total : null)
        ),
        overviewMetricCard(
            "Средний чек",
            avgValue,
            avgSub,
            overviewDelta(current.average_check, previous.average_check)
        ),
        overviewMetricCard(
            "Заказанные порции",
            formatQuantity(current.portions),
            `В ${current.orders} ${russianPlural(current.orders, "заказе", "заказах", "заказах")} за период`,
            overviewDelta(current.portions, previous.portions)
        )
    ].join("");

    const chartSeriesClass = (name) => state.overview.chartSeries[name] ? "is-active" : "";

    body.innerHTML = `
        ${hasOrders ? "" : `
            <div class="overview-empty-banner">
                За выбранный период заказов нет. Показатели появятся после первого оформленного заказа.
            </div>
        `}

        <div class="metric-grid">${cards}</div>

        ${overviewNotesHtml(data)}

        <section class="overview-panel overview-chart-panel">
            <div class="overview-chart-head">
                <div>
                    <h2>Динамика заказов и суммы</h2>
                    <p class="overview-panel-sub">Сумма оформленных заказов в ${escapeHtml(currency)} по дням</p>
                </div>
                <div class="chart-legend" role="group" aria-label="Серии графика">
                    <button class="chart-legend-button ${chartSeriesClass("orders")}" type="button"
                            data-chart-series="orders" aria-pressed="${state.overview.chartSeries.orders}">
                        <span class="chart-legend-dot is-orders"></span>Заказы
                    </button>
                    <button class="chart-legend-button ${chartSeriesClass("total")}" type="button"
                            data-chart-series="total" aria-pressed="${state.overview.chartSeries.total}">
                        <span class="chart-legend-dot is-total"></span>Сумма
                    </button>
                </div>
            </div>
            <div class="overview-chart-shell" id="overview-chart-shell">
                <div class="overview-chart-canvas"></div>
                <div class="overview-chart-tooltip" hidden></div>
            </div>
        </section>

        <div class="overview-columns">
            <section class="overview-panel">
                <div class="overview-panel-head">
                    <div>
                        <h2>Популярные блюда</h2>
                        <p class="overview-panel-sub">По количеству заказанных порций</p>
                    </div>
                </div>
                ${overviewTopDishesHtml(data.top_dishes || [])}
            </section>

            <section class="overview-panel">
                <div class="overview-panel-head">
                    <div>
                        <h2>Последние заказы</h2>
                        <p class="overview-panel-sub">Самые новые заказы выбранного периода</p>
                    </div>
                </div>
                ${overviewRecentOrdersHtml(data.recent_orders || [])}
            </section>
        </div>

        <p class="overview-disclaimer">
            Сумма оформленных заказов отражает стоимость заказов в истории и не является подтверждённой оплатой.
        </p>
    `;

    body.querySelectorAll("[data-chart-series]").forEach((button) => {
        button.addEventListener("click", () => {
            const seriesName = button.dataset.chartSeries;
            const visibleCount = Object.values(state.overview.chartSeries).filter(Boolean).length;

            if (state.overview.chartSeries[seriesName] && visibleCount <= 1) {
                return;
            }

            state.overview.chartSeries[seriesName] = !state.overview.chartSeries[seriesName];
            button.classList.toggle("is-active", state.overview.chartSeries[seriesName]);
            button.setAttribute("aria-pressed", String(state.overview.chartSeries[seriesName]));
            renderOverviewChart();
        });
    });

    body.querySelectorAll("[data-overview-order]").forEach((button) => {
        button.addEventListener("click", () => {
            openOrderDetails(Number(button.dataset.overviewOrder));
        });
    });

    renderOverviewChart();
}

async function loadOverview() {
    const body = pageContent.querySelector("#overview-body");
    if (!body) {
        return;
    }

    state.overview.requestId += 1;
    const requestId = state.overview.requestId;

    updateOverviewPeriodButtons();
    setOverviewRangeLabels(null);
    body.innerHTML = overviewLoadingHtml();

    try {
        const data = await api(`/api/admin/analytics/overview?days=${state.overview.days}`);

        if (requestId !== state.overview.requestId || state.page !== "overview") {
            return;
        }

        state.overview.data = data;
        renderOverviewBody(data);
    } catch (error) {
        if (requestId !== state.overview.requestId || state.page !== "overview") {
            return;
        }

        body.innerHTML = `
            <div class="overview-state is-error">
                <strong>Не удалось загрузить аналитику.</strong>
                <span>${escapeHtml(humanizeError(error.message))}</span>
                <button class="secondary-button" type="button" data-overview-retry>Повторить</button>
            </div>
        `;
        body.querySelector("[data-overview-retry]")?.addEventListener("click", loadOverview);
    }
}

async function renderOverviewPage() {
    pageContent.innerHTML = `
        <div class="overview-page">
            <div class="overview-toolbar">
                <div class="overview-range-block">
                    <span class="overview-eyebrow">Период</span>
                    <strong class="overview-range-value" id="overview-range-value">
                        ${overviewPeriodLabel(state.overview.days)}
                    </strong>
                    <span class="overview-range-previous" id="overview-range-previous">
                        Сравнение с предыдущим периодом
                    </span>
                </div>
                <div class="period-switch" role="group" aria-label="Период аналитики">
                    ${OVERVIEW_PERIODS.map((days) => `
                        <button class="period-button ${days === state.overview.days ? "active" : ""}"
                                type="button" data-overview-days="${days}"
                                aria-pressed="${days === state.overview.days}">
                            ${days} ${russianPlural(days, "день", "дня", "дней")}
                        </button>
                    `).join("")}
                </div>
            </div>
            <div id="overview-body">${overviewLoadingHtml()}</div>
        </div>
    `;

    pageContent.querySelectorAll("[data-overview-days]").forEach((button) => {
        button.addEventListener("click", () => {
            const days = Number(button.dataset.overviewDays);
            if (days === state.overview.days) {
                return;
            }

            state.overview.days = days;
            loadOverview();
        });
    });

    await loadOverview();
}

function galleryPhotoCard(photo, index, total) {
    const description = photo.description || "";
    const video = photo.kind === "video";
    const missingBadge = photo.missing
        ? `<span class="gallery-admin-missing">Файл не найден</span>`
        : "";
    const kindBadge = video
        ? `<span class="gallery-admin-kind">Видео</span>`
        : "";

    return `
        <article class="gallery-admin-item" data-gallery-id="${photo.id}" data-gallery-kind="${video ? "video" : "photo"}">
            <div class="gallery-admin-thumb">
                ${photo.missing
                    ? `<div class="gallery-admin-thumb-empty">Нет файла</div>`
                    : `<img src="${escapeHtml(video ? (photo.poster_url || photo.url) : photo.url)}" alt="${escapeHtml(description || (video ? "Видео галереи" : "Фотография галереи"))}" loading="lazy">`}
            </div>
            <div class="gallery-admin-item-body">
                <div class="gallery-admin-meta">
                    <span>${video ? "Видео" : "Фото"} №${index + 1} из ${total}</span>
                    <span>${escapeHtml(formatDate(photo.created_at))}</span>
                    ${kindBadge}
                    ${missingBadge}
                </div>
                <div class="form-field">
                    <label for="gallery-description-${photo.id}">Описание (необязательно)</label>
                    <textarea
                        id="gallery-description-${photo.id}"
                        rows="2"
                        maxlength="500"
                        data-gallery-description
                        placeholder="Например: Свадебный банкет, июль 2026"
                    >${escapeHtml(description)}</textarea>
                </div>
                <div class="gallery-admin-actions">
                    <button type="button" class="secondary-button" data-gallery-save>
                        Сохранить описание
                    </button>
                    <button type="button" class="action-button" data-gallery-move="up" ${index === 0 ? "disabled" : ""}>
                        ↑ Выше
                    </button>
                    <button type="button" class="action-button" data-gallery-move="down" ${index === total - 1 ? "disabled" : ""}>
                        ↓ Ниже
                    </button>
                    <button type="button" class="action-button action-danger" data-gallery-delete>
                        Удалить
                    </button>
                </div>
            </div>
        </article>
    `;
}

function renderGalleryList() {
    const list = pageContent.querySelector("#gallery-list");
    if (!list) {
        return;
    }

    if (state.gallery.photos.length === 0) {
        list.innerHTML = `
            <div class="gallery-admin-empty">
                В галерее пока нет элементов. Загрузите первое фото или видео выше.
            </div>
        `;
        return;
    }

    list.innerHTML = state.gallery.photos
        .map((photo, index) => galleryPhotoCard(photo, index, state.gallery.photos.length))
        .join("");
}

function releaseGalleryPreviews() {
    state.gallery.pending.forEach((item) => {
        if (item.url) {
            URL.revokeObjectURL(item.url);
        }
        if (item.posterUrl) {
            URL.revokeObjectURL(item.posterUrl);
        }
    });
    state.gallery.pending = [];
}

function renderGalleryPreview() {
    const preview = pageContent.querySelector("#gallery-preview");
    const uploadButton = pageContent.querySelector("#gallery-upload");
    if (!preview || !uploadButton) {
        return;
    }

    if (state.gallery.pending.length === 0) {
        preview.hidden = true;
        preview.innerHTML = "";
        uploadButton.disabled = true;
        uploadButton.textContent = "Загрузить элементы";
        return;
    }

    preview.hidden = false;
    preview.innerHTML = state.gallery.pending.map((item, index) => {
        const video = item.kind === "video";
        const media = video
            ? (item.posterUrl
                ? `<img src="${item.posterUrl}" alt="Обложка ${escapeHtml(item.file.name)}">`
                : `<div class="gallery-preview-video" aria-hidden="true"><span>▶</span><strong>Видео</strong></div>`)
            : `<img src="${item.url}" alt="Предпросмотр ${escapeHtml(item.file.name)}">`;
        const posterField = video
            ? `
                <div class="form-field">
                    <label for="gallery-pending-poster-${index}">Своя обложка (необязательно)</label>
                    <input
                        type="file"
                        id="gallery-pending-poster-${index}"
                        accept="image/jpeg,image/png,image/webp"
                        data-pending-poster
                    >
                    <span class="gallery-preview-hint">${
                        item.posterFile
                            ? `Выбрана: ${escapeHtml(item.posterFile.name)}`
                            : "Если не выбрать, обложка будет создана из первого кадра."
                    }</span>
                </div>
            `
            : "";
        return `
            <div class="gallery-preview-item" data-pending-index="${index}">
                ${media}
                <div class="gallery-preview-meta">
                    <span class="gallery-admin-kind">${video ? "Видео" : "Фото"}</span>
                    <span>${escapeHtml(item.file.name)}</span>
                </div>
                <div class="form-field">
                    <label for="gallery-pending-description-${index}">Описание (необязательно)</label>
                    <textarea
                        id="gallery-pending-description-${index}"
                        rows="2"
                        maxlength="500"
                        data-pending-description
                        placeholder="Можно добавить или изменить позже"
                    >${escapeHtml(item.description)}</textarea>
                </div>
                ${posterField}
                <button type="button" class="action-button action-danger" data-pending-remove>
                    Убрать
                </button>
            </div>
        `;
    }).join("");

    uploadButton.disabled = false;
    uploadButton.textContent = `Загрузить элементы (${state.gallery.pending.length})`;
}

async function reloadGalleryPhotos() {
    const data = await api("/api/admin/gallery");
    state.gallery.photos = Array.isArray(data.photos) ? data.photos : [];
    renderGalleryList();
}

async function renderGalleryPage() {
    pageContent.innerHTML = `
        <div class="gallery-page">
            <section class="backup-card">
                <div>
                    <h2>Добавить фото и видео</h2>
                    <p class="backup-description">
                        Выберите одну или несколько фотографий или видео. Перед сохранением
                        можно посмотреть предпросмотр, добавить описание и свою обложку видео.
                        Новые элементы появляются в начале галереи. Фото: JPEG, PNG, WebP до
                        20 МБ. Видео: MP4/MOV с H.264 или HEVC до 30 МБ, всего не более 20
                        видео в галерее. HEVC воспроизводится не во всех браузерах.
                    </p>
                </div>
                <div class="backup-upload-row">
                    <input
                        type="file"
                        id="gallery-file-input"
                        accept="image/jpeg,image/png,image/webp,video/mp4,video/quicktime"
                        multiple
                    >
                    <button type="button" class="secondary-button" id="gallery-clear-selection" hidden>
                        Очистить выбор
                    </button>
                </div>
                <div class="gallery-preview" id="gallery-preview" hidden></div>
                <div class="backup-actions">
                    <button type="button" class="primary-button" id="gallery-upload" disabled>
                        Загрузить элементы
                    </button>
                </div>
            </section>

            <section class="backup-card">
                <div>
                    <h2>Элементы галереи</h2>
                    <p class="backup-description">
                        Описание можно добавить, изменить или полностью очистить, не удаляя
                        элемент. Кнопки «Выше» и «Ниже» меняют порядок на публичной странице.
                        Видео отмечено значком, его обложка показывается вместо файла.
                    </p>
                </div>
                <div class="gallery-admin-list" id="gallery-list"></div>
            </section>

            <section class="backup-card">
                <div>
                    <h2>Проверка файлов галереи</h2>
                    <p class="backup-description">
                        Проверка покажет файлы без записи в базе и записи, у которых файл
                        отсутствует. Ничего не удаляется автоматически.
                    </p>
                </div>
                <div class="backup-actions">
                    <button type="button" class="secondary-button" id="gallery-integrity">
                        Проверить целостность
                    </button>
                </div>
                <div class="gallery-integrity-result" id="gallery-integrity-result" hidden></div>
            </section>
        </div>
    `;

    const fileInput = pageContent.querySelector("#gallery-file-input");
    const clearButton = pageContent.querySelector("#gallery-clear-selection");
    const preview = pageContent.querySelector("#gallery-preview");
    const uploadButton = pageContent.querySelector("#gallery-upload");
    const list = pageContent.querySelector("#gallery-list");
    const integrityButton = pageContent.querySelector("#gallery-integrity");
    const integrityResult = pageContent.querySelector("#gallery-integrity-result");

    const resetSelection = () => {
        releaseGalleryPreviews();
        fileInput.value = "";
        clearButton.hidden = true;
        renderGalleryPreview();
    };

    fileInput.addEventListener("change", () => {
        releaseGalleryPreviews();

        const files = Array.from(fileInput.files || []);
        const allowedImages = ["image/jpeg", "image/png", "image/webp"];
        const allowedVideos = ["video/mp4", "video/quicktime"];
        const looksLikeVideo = (file) => allowedVideos.includes(file.type)
            || /\.(mp4|mov)$/i.test(file.name);
        const videoCount = () => state.gallery.photos.filter((photo) => photo.kind === "video").length
            + state.gallery.pending.filter((item) => item.kind === "video").length;

        for (const file of files) {
            if (looksLikeVideo(file)) {
                if (file.type && !allowedVideos.includes(file.type)) {
                    toast(`Файл «${file.name}» не поддерживается. Нужны MP4 или MOV.`, "error");
                    continue;
                }
                if (file.size > 30 * 1024 * 1024) {
                    toast(`Видео «${file.name}» больше 30 МБ.`, "error");
                    continue;
                }
                if (videoCount() >= 20) {
                    toast("В галерее уже 20 видео. Удалите одно видео, чтобы загрузить новое.", "error");
                    continue;
                }
                state.gallery.pending.push({
                    file,
                    kind: "video",
                    description: "",
                    url: "",
                    posterFile: null,
                    posterUrl: ""
                });
                continue;
            }

            if (file.type && !allowedImages.includes(file.type)) {
                toast(`Файл «${file.name}» не поддерживается. Нужны JPEG, PNG, WebP, MP4 или MOV.`, "error");
                continue;
            }
            if (file.size > 20 * 1024 * 1024) {
                toast(`Файл «${file.name}» больше 20 МБ.`, "error");
                continue;
            }
            state.gallery.pending.push({
                file,
                kind: "photo",
                description: "",
                url: URL.createObjectURL(file),
                posterFile: null,
                posterUrl: ""
            });
        }

        // File input cannot be cleared while we keep references to the files,
        // but selecting the same files again should still work.
        fileInput.value = "";
        clearButton.hidden = state.gallery.pending.length === 0;
        renderGalleryPreview();
    });

    clearButton.addEventListener("click", resetSelection);

    preview.addEventListener("input", (event) => {
        const field = event.target.closest("[data-pending-description]");
        if (!field) {
            return;
        }
        const item = field.closest("[data-pending-index]");
        const index = Number(item.dataset.pendingIndex);
        if (state.gallery.pending[index]) {
            state.gallery.pending[index].description = field.value;
        }
    });

    preview.addEventListener("change", (event) => {
        const field = event.target.closest("[data-pending-poster]");
        if (!field) {
            return;
        }
        const item = field.closest("[data-pending-index]");
        const index = Number(item.dataset.pendingIndex);
        const pending = state.gallery.pending[index];
        const file = field.files && field.files[0];
        if (!pending || !file) {
            return;
        }
        if (file.type && !["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
            toast("Обложка должна быть JPEG, PNG или WebP.", "error");
            return;
        }
        if (file.size > 20 * 1024 * 1024) {
            toast("Обложка больше 20 МБ.", "error");
            return;
        }
        if (pending.posterUrl) {
            URL.revokeObjectURL(pending.posterUrl);
        }
        pending.posterFile = file;
        pending.posterUrl = URL.createObjectURL(file);
        renderGalleryPreview();
    });

    preview.addEventListener("click", (event) => {
        const removeButton = event.target.closest("[data-pending-remove]");
        if (!removeButton) {
            return;
        }
        const item = removeButton.closest("[data-pending-index]");
        const index = Number(item.dataset.pendingIndex);
        const removed = state.gallery.pending[index];
        if (removed && removed.url) {
            URL.revokeObjectURL(removed.url);
        }
        if (removed && removed.posterUrl) {
            URL.revokeObjectURL(removed.posterUrl);
        }
        state.gallery.pending.splice(index, 1);
        clearButton.hidden = state.gallery.pending.length === 0;
        renderGalleryPreview();
    });

    uploadButton.addEventListener("click", async () => {
        if (state.gallery.pending.length === 0) {
            return;
        }

        const items = state.gallery.pending.slice();
        uploadButton.disabled = true;
        let uploaded = 0;

        for (const item of items) {
            uploadButton.textContent = `Загружаем ${uploaded + 1} из ${items.length}…`;
            const formData = new FormData();
            const fallbackName = item.kind === "video" ? "gallery-video.mp4" : "gallery-photo";
            formData.append("photo", item.file, item.file.name || fallbackName);
            if (item.description.trim()) {
                formData.append("description", item.description);
            }
            if (item.kind === "video" && item.posterFile) {
                formData.append("poster", item.posterFile, item.posterFile.name || "gallery-poster.jpg");
            }

            try {
                await api("/api/admin/gallery", { method: "POST", body: formData });
                uploaded += 1;
            } catch (error) {
                toast(`«${item.file.name}»: ${error.message}`, "error");
            }
        }

        resetSelection();

        try {
            await reloadGalleryPhotos();
        } catch (error) {
            toast(error.message, "error");
        }

        if (uploaded > 0) {
            toast(`Загружено элементов: ${uploaded}.`, "success");
        }
    });

    list.addEventListener("click", async (event) => {
        const item = event.target.closest("[data-gallery-id]");
        if (!item) {
            return;
        }
        const id = Number(item.dataset.galleryId);
        const photo = state.gallery.photos.find((candidate) => candidate.id === id);
        if (!photo) {
            return;
        }

        const saveButton = event.target.closest("[data-gallery-save]");
        if (saveButton) {
            const description = item.querySelector("[data-gallery-description]").value;
            saveButton.disabled = true;
            saveButton.textContent = "Сохраняем…";
            try {
                const updated = await api(`/api/admin/gallery/${id}`, {
                    method: "PATCH",
                    body: JSON.stringify({ description })
                });
                Object.assign(photo, updated);
                toast("Описание сохранено.", "success");
            } catch (error) {
                toast(error.message, "error");
            } finally {
                saveButton.disabled = false;
                saveButton.textContent = "Сохранить описание";
            }
            return;
        }

        const moveButton = event.target.closest("[data-gallery-move]");
        if (moveButton) {
            moveButton.disabled = true;
            try {
                await api(`/api/admin/gallery/${id}/move`, {
                    method: "POST",
                    body: JSON.stringify({ direction: moveButton.dataset.galleryMove })
                });
                await reloadGalleryPhotos();
            } catch (error) {
                toast(error.message, "error");
                moveButton.disabled = false;
            }
            return;
        }

        const deleteButton = event.target.closest("[data-gallery-delete]");
        if (deleteButton) {
            const isVideo = photo.kind === "video";
            const question = isVideo
                ? "Удалить это видео из галереи? Оригинал и обложка также будут удалены."
                : "Удалить эту фотографию из галереи? Файл также будет удалён.";
            if (!window.confirm(question)) {
                return;
            }
            deleteButton.disabled = true;
            try {
                await api(`/api/admin/gallery/${id}`, { method: "DELETE" });
                await reloadGalleryPhotos();
                toast(isVideo ? "Видео удалено." : "Фотография удалена.", "success");
            } catch (error) {
                toast(error.message, "error");
                deleteButton.disabled = false;
            }
        }
    });

    integrityButton.addEventListener("click", async () => {
        integrityButton.disabled = true;
        integrityButton.textContent = "Проверяем…";
        try {
            const result = await api("/api/admin/gallery/integrity");
            const orphans = Array.isArray(result.orphans) ? result.orphans : [];
            const missing = Array.isArray(result.missing) ? result.missing : [];
            integrityResult.hidden = false;
            if (orphans.length === 0 && missing.length === 0) {
                integrityResult.innerHTML = `<p class="gallery-integrity-ok">Проблем не найдено.</p>`;
            } else {
                const renderList = (items) => items.length === 0
                    ? `<p class="gallery-integrity-empty">Нет</p>`
                    : `<ul>${items.map((name) => `<li>${escapeHtml(name)}</li>`).join("")}</ul>`;
                integrityResult.innerHTML = `
                    <div class="gallery-integrity-columns">
                        <div>
                            <strong>Файлы без записи в БД (${orphans.length})</strong>
                            ${renderList(orphans)}
                        </div>
                        <div>
                            <strong>Записи без файлов (${missing.length})</strong>
                            ${renderList(missing)}
                        </div>
                    </div>
                `;
            }
        } catch (error) {
            toast(error.message, "error");
        } finally {
            integrityButton.disabled = false;
            integrityButton.textContent = "Проверить целостность";
        }
    });

    renderGalleryPreview();
    renderGalleryList();

    try {
        await reloadGalleryPhotos();
    } catch (error) {
        list.innerHTML = `<div class="page-error">${escapeHtml(humanizeError(error.message))}</div>`;
    }
}

function restoreSummaryHtml(summary) {
    const counts = summary.counts || {};
    const items = [
        ["Заказы", counts.orders || 0],
        ["Позиции заказов", counts.order_items || 0],
        ["Блюда", counts.dishes || 0],
        ["Категории", counts.categories || 0],
        ["Ингредиенты", counts.ingredients || 0],
        ["Фотографии блюд", summary.photo_count || counts.photos || 0],
        ["Элементы галереи", summary.gallery_count || counts.gallery_photos || 0],
        ["Видео галереи", summary.video_count || counts.gallery_videos || 0]
    ];

    return `
        <div class="backup-summary-grid">
            ${items.map(([label, value]) => `
                <div class="backup-summary-item">
                    <span class="backup-summary-label">${escapeHtml(label)}</span>
                    <strong>${Number(value).toLocaleString("ru-RU")}</strong>
                </div>
            `).join("")}
        </div>
        <div class="backup-summary-details">
            <div><span>Дата создания</span><strong>${escapeHtml(formatDate(summary.created_at))}</strong></div>
            <div><span>Размер архива</span><strong>${formatBytes(summary.archive_size)}</strong></div>
            <div><span>Размер базы</span><strong>${formatBytes(summary.database_size)}</strong></div>
            <div><span>Версия схемы</span><strong>${escapeHtml(String(summary.schema_version || "—"))}</strong></div>
        </div>
    `;
}

async function renderBackupsPage() {
    const backupState = state.backups;

    pageContent.innerHTML = `
        <div class="backup-page">
            <section class="backup-card">
                <div>
                    <h2>Скачать резервную копию</h2>
                    <p class="backup-description">
                        ZIP содержит все заказы и связанные данные, блюда, категории, ингредиенты,
                        загруженные фотографии и галерею мероприятий вместе с описаниями
                        и порядком. Служебная очередь Telegram-уведомлений, пароли
                        и настройки сервера в архив не попадают.
                    </p>
                </div>
                <div class="backup-actions">
                    <button class="primary-button" id="download-backup-button" type="button">
                        Скачать резервную копию
                    </button>
                </div>
            </section>

            <section class="backup-card backup-restore-card">
                <div>
                    <h2>Восстановить из копии</h2>
                    <p class="backup-description">
                        Загрузите ZIP, созданный этой админ-панелью. Перед применением сервер
                        проверит структуру архива, SQLite, внешние ключи и наличие всех фотографий.
                    </p>
                </div>

                <div class="backup-upload-row">
                    <input type="file" id="restore-file" accept=".zip,application/zip">
                    <button class="secondary-button" id="validate-restore-button" type="button" disabled>
                        Проверить архив
                    </button>
                </div>
                <div class="backup-progress" id="restore-progress" hidden>
                    <div class="backup-progress-bar" id="restore-progress-bar"></div>
                    <span id="restore-progress-text">Загрузка архива…</span>
                </div>

                <div class="backup-summary" id="restore-summary" hidden></div>

                <div class="backup-confirm" id="restore-confirm" hidden>
                    <div class="backup-danger-warning">
                        <strong>Внимание: полная замена данных.</strong>
                        Текущие заказы, блюда, категории, ингредиенты, фотографии блюд
                        и галерея мероприятий будут заменены содержимым архива. Это действие
                        нельзя отменить без страховочной копии.
                    </div>

                    <div class="backup-step">
                        <h3>1. Скачайте текущую страховочную копию</h3>
                        <p class="hint">
                            Скачайте ZIP с текущими данными и сохраните его на компьютере.
                            Только после этого восстановление будет разрешено.
                        </p>
                        <button class="secondary-button" id="download-safety-button" type="button">
                            Скачать текущую копию
                        </button>
                        <p class="backup-safety-status" id="safety-status"></p>
                        <label class="backup-checkbox">
                            <input type="checkbox" id="confirm-safety-checkbox">
                            <span>Я скачал(а) и сохранил(а) страховочную копию</span>
                        </label>
                    </div>

                    <div class="backup-step">
                        <h3>2. Подтвердите замену данных</h3>
                        <p class="hint">Введите точную фразу: <code>ЗАМЕНИТЬ ДАННЫЕ</code></p>
                        <input
                            type="text"
                            id="restore-phrase"
                            class="backup-phrase-input"
                            autocomplete="off"
                            spellcheck="false"
                            placeholder="ЗАМЕНИТЬ ДАННЫЕ"
                        >
                        <button class="primary-button backup-apply-button" id="apply-restore-button" type="button" disabled>
                            Восстановить данные
                        </button>
                    </div>
                </div>
            </section>
        </div>
    `;

    const fileInput = pageContent.querySelector("#restore-file");
    const validateButton = pageContent.querySelector("#validate-restore-button");
    const progress = pageContent.querySelector("#restore-progress");
    const progressBar = pageContent.querySelector("#restore-progress-bar");
    const progressText = pageContent.querySelector("#restore-progress-text");
    const summaryBox = pageContent.querySelector("#restore-summary");
    const confirmBox = pageContent.querySelector("#restore-confirm");
    const safetyButton = pageContent.querySelector("#download-safety-button");
    const safetyStatus = pageContent.querySelector("#safety-status");
    const safetyCheckbox = pageContent.querySelector("#confirm-safety-checkbox");
    const phraseInput = pageContent.querySelector("#restore-phrase");
    const applyButton = pageContent.querySelector("#apply-restore-button");

    const updateApplyState = () => {
        const phraseMatches = phraseInput.value === "ЗАМЕНИТЬ ДАННЫЕ";
        applyButton.disabled = backupState.applying
            || !backupState.safetyConfirmed
            || !phraseMatches;

        if (backupState.applying) {
            applyButton.textContent = "Восстановление…";
        } else {
            applyButton.textContent = "Восстановить данные";
        }
        safetyButton.disabled = backupState.applying;
    };

    const showSummary = () => {
        if (!backupState.restore) {
            summaryBox.hidden = true;
            confirmBox.hidden = true;
            updateApplyState();
            return;
        }

        summaryBox.hidden = false;
        summaryBox.innerHTML = restoreSummaryHtml(backupState.restore);
        confirmBox.hidden = false;

        if (backupState.safety) {
            safetyStatus.textContent = `Страховочная копия создана: ${formatDate(backupState.safety.created_at)}`;
        } else {
            safetyStatus.textContent = "";
        }
        safetyCheckbox.checked = backupState.safetyConfirmed;
        safetyCheckbox.disabled = !backupState.safety || backupState.applying;
        phraseInput.disabled = backupState.applying;
        updateApplyState();
    };

    fileInput.addEventListener("change", () => {
        validateButton.disabled = !fileInput.files || fileInput.files.length === 0;
        backupState.restore = null;
        backupState.safety = null;
        backupState.safetyConfirmed = false;
        showSummary();
    });

    pageContent.querySelector("#download-backup-button").addEventListener("click", async (event) => {
        const button = event.currentTarget;
        button.disabled = true;
        try {
            const info = await api("/api/admin/backups", { method: "POST" });
            startBackupDownload(info.id, info.created_at);
            toast("Скачивание резервной копии началось.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            button.disabled = false;
        }
    });

    validateButton.addEventListener("click", async () => {
        const file = fileInput.files && fileInput.files[0];
        if (!file) {
            toast("Выберите ZIP-файл.", "error");
            return;
        }

        backupState.restore = null;
        backupState.safety = null;
        backupState.safetyConfirmed = false;
        showSummary();

        validateButton.disabled = true;
        progress.hidden = false;
        progressBar.style.width = "0%";
        progressText.textContent = "Загрузка архива…";

        try {
            const summary = await uploadRestoreArchive(file, (percent) => {
                progressBar.style.width = `${percent}%`;
                progressText.textContent = `Загрузка архива… ${percent}%`;
            });
            backupState.restore = summary;
            progressBar.style.width = "100%";
            progressText.textContent = "Архив проверен.";
            showSummary();
            toast("Архив проверен. Можно переходить к восстановлению.", "success");
        } catch (error) {
            progressText.textContent = "Проверка не удалась.";
            toast(error.message, "error");
        } finally {
            progress.hidden = true;
            validateButton.disabled = false;
        }
    });

    safetyButton.addEventListener("click", async () => {
        if (!backupState.restore) {
            return;
        }

        safetyButton.disabled = true;
        backupState.safetyConfirmed = false;
        safetyCheckbox.checked = false;
        try {
            const info = await api("/api/admin/backups", { method: "POST" });
            backupState.safety = info;
            startBackupDownload(info.id, info.created_at);
            safetyStatus.textContent = "Дождитесь завершения скачивания, затем подтвердите сохранение копии.";
            safetyCheckbox.disabled = false;
            updateApplyState();
        } catch (error) {
            toast(error.message, "error");
        } finally {
            safetyButton.disabled = false;
        }
    });

    safetyCheckbox.addEventListener("change", async () => {
        if (!safetyCheckbox.checked) {
            backupState.safetyConfirmed = false;
            updateApplyState();
            return;
        }
        if (!backupState.safety) {
            safetyCheckbox.checked = false;
            return;
        }

        safetyCheckbox.disabled = true;
        try {
            await api(`/api/admin/backups/${encodeURIComponent(backupState.safety.id)}/confirm`, {
                method: "POST"
            });
            backupState.safetyConfirmed = true;
            safetyStatus.textContent = `Страховочная копия подтверждена: ${formatDate(backupState.safety.created_at)}`;
            toast("Сохранение страховочной копии подтверждено.", "success");
        } catch (error) {
            safetyCheckbox.checked = false;
            backupState.safetyConfirmed = false;
            toast(error.message, "error");
        } finally {
            safetyCheckbox.disabled = false;
            updateApplyState();
        }
    });

    phraseInput.addEventListener("input", updateApplyState);

    applyButton.addEventListener("click", async () => {
        if (!backupState.restore || !backupState.safety || !backupState.safetyConfirmed) {
            return;
        }
        if (phraseInput.value !== "ЗАМЕНИТЬ ДАННЫЕ") {
            toast("Введите точную фразу: ЗАМЕНИТЬ ДАННЫЕ", "error");
            return;
        }

        const confirmed = window.confirm(
            "Заменить все текущие данные содержимым архива? Это действие изменяет заказы, блюда и фотографии."
        );
        if (!confirmed) {
            return;
        }

        backupState.applying = true;
        updateApplyState();
        try {
            const result = await api(`/api/admin/restores/${encodeURIComponent(backupState.restore.restore_id)}/apply`, {
                method: "POST",
                body: JSON.stringify({
                    confirmation: phraseInput.value,
                    safety_backup_id: backupState.safety.id
                })
            });
            toast(result.message || "Данные успешно восстановлены.", "success");
            state.backups = {
                restore: null,
                safety: null,
                safetyConfirmed: false,
                applying: false
            };
            await renderBackupsPage();
        } catch (error) {
            toast(error.message, "error");
        } finally {
            backupState.applying = false;
            updateApplyState();
        }
    });

    showSummary();
}

function settingsCurrencyOptions(selected) {
    const normalized = selected === "MXN" ? "ARS" : selected;
    return CURRENCY_OPTIONS.map((option) => `
        <option value="${option.value}" ${option.value === normalized ? "selected" : ""}>
            ${escapeHtml(option.label)}
        </option>
    `).join("");
}

function renderSettingsPageContent(settings) {
    pageContent.innerHTML = `
        <div class="settings-page">
            <form class="backup-card settings-form" id="site-settings-form">
                <div class="settings-row">
                    <div class="settings-row-copy">
                        <h2>Название бренда</h2>
                        <p class="backup-description">
                            Название отображается в шапке и подвале публичного сайта
                            каллиграфическим шрифтом. Можно ввести произвольную фразу.
                        </p>
                    </div>
                    <div class="form-field settings-brand">
                        <label for="setting-brand-name">Название бренда</label>
                        <input
                            type="text"
                            id="setting-brand-name"
                            value="${escapeHtml(settings.brand_name || "Tatiana al sabor")}"
                            autocomplete="off"
                        >
                    </div>
                </div>

                <div class="settings-row">
                    <div class="settings-row-copy">
                        <h2>Логотип сайта</h2>
                        <p class="backup-description">
                            Логотип показывается в шапке публичного сайта слева от названия
                            бренда. Если логотип не загружен или выключен, используется
                            прежний эмодзи тарелки.
                        </p>
                        <label class="checkbox-label settings-checkbox settings-logo-toggle">
                            <input type="checkbox" id="setting-show-logo" ${settings.show_logo ? "checked" : ""}>
                            <span>Показывать логотип</span>
                        </label>
                    </div>
                    <div class="settings-logo-editor">
                        <div class="settings-logo-preview" id="settings-logo-preview">
                            ${settings.logo_url
                                ? `<img src="${escapeHtml(settings.logo_url)}" alt="Логотип сайта">`
                                : `<div class="settings-logo-empty">Логотип не загружен</div>`}
                        </div>
                        <div class="settings-logo-controls">
                            <input type="file" id="settings-logo-input" accept="image/png,image/jpeg,image/webp,image/svg+xml,.svg" hidden>
                            <button type="button" class="secondary-button" id="settings-logo-upload">
                                ${settings.logo_url ? "Заменить логотип" : "Загрузить логотип"}
                            </button>
                            <button type="button" class="secondary-button settings-logo-remove" id="settings-logo-remove" ${settings.logo_url ? "" : "hidden"}>
                                Удалить логотип
                            </button>
                            <p class="hint">
                                PNG (включая прозрачный фон), JPG/JPEG, WebP или SVG, до 20 МБ.
                                SVG проходит проверку безопасности. После загрузки включите
                                переключатель и сохраните настройки.
                            </p>
                        </div>
                    </div>
                </div>

                <div class="settings-row">
                    <div class="settings-row-copy">
                        <h2>Главное фото</h2>
                        <p class="backup-description">
                            Фотография на главном экране рядом с текстом «Вкусная еда,
                            как дома». Если фото не загружено, показывается стандартная
                            иллюстрация с тарелкой. Пропорции фотографии сохраняются.
                        </p>
                    </div>
                    <div class="settings-logo-editor settings-hero-editor">
                        <div class="settings-logo-preview settings-hero-preview" id="settings-hero-preview">
                            ${settings.hero_photo_url
                                ? `<img src="${escapeHtml(settings.hero_photo_url)}" alt="Главное фото">`
                                : `<div class="settings-logo-empty">Фото не загружено</div>`}
                        </div>
                        <div class="settings-logo-controls">
                            <input type="file" id="settings-hero-input" accept="image/png,image/jpeg,image/webp" hidden>
                            <button type="button" class="secondary-button" id="settings-hero-upload">
                                ${settings.hero_photo_url ? "Заменить фото" : "Загрузить фото"}
                            </button>
                            <button type="button" class="secondary-button settings-logo-remove" id="settings-hero-remove" ${settings.hero_photo_url ? "" : "hidden"}>
                                Удалить фото
                            </button>
                            <p class="hint">
                                PNG, JPG/JPEG или WebP, до 20 МБ. Фотография заменит
                                стандартную иллюстрацию на главной странице.
                            </p>
                        </div>
                    </div>
                </div>

                <div class="settings-row settings-hero-copy">
                    <div class="settings-row-copy">
                        <h2>Текст приветственного блока</h2>
                        <p class="backup-description">
                            Тексты приветственного блока на главной странице: подпись над
                            заголовком, сам заголовок, вступительный текст, преимущества и
                            подпись на фотографии. Исходные тексты всегда сохраняются в
                            приложении: пустое поле или кнопка восстановления возвращают
                            первоначальный вариант.
                            Чтобы добавить испанский перевод, введите его после символа
                            <code>|</code>: «Русский текст | Texto en español». Если
                            перевода нет, на испанской версии показывается русский текст.
                        </p>
                    </div>
                    <div class="hero-copy-editor">
                        <div class="form-field form-field-wide">
                            <label for="setting-hero-eyebrow">Подпись над заголовком</label>
                            <input
                                type="text"
                                id="setting-hero-eyebrow"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.eyebrow ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-title">Заголовок: первая строка</label>
                            <input
                                type="text"
                                id="setting-hero-title"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.title ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-title-accent">Заголовок: выделенная строка</label>
                            <input
                                type="text"
                                id="setting-hero-title-accent"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.title_accent ?? "")}"
                            >
                        </div>
                        <div class="form-field form-field-wide">
                            <label for="setting-hero-lead">Приветственный текст</label>
                            <textarea
                                id="setting-hero-lead"
                                rows="3"
                                maxlength="2000"
                            >${escapeHtml(settings.hero_copy?.lead ?? "")}</textarea>
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-point-1">Преимущество 1</label>
                            <input
                                type="text"
                                id="setting-hero-point-1"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.point_1 ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-point-2">Преимущество 2</label>
                            <input
                                type="text"
                                id="setting-hero-point-2"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.point_2 ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-point-3">Преимущество 3</label>
                            <input
                                type="text"
                                id="setting-hero-point-3"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.point_3 ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-badge-label">Лейбл на фотографии</label>
                            <input
                                type="text"
                                id="setting-hero-badge-label"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.badge_label ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-hero-badge-text">Текст на фотографии</label>
                            <input
                                type="text"
                                id="setting-hero-badge-text"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.hero_copy?.badge_text ?? "")}"
                            >
                        </div>
                        <div class="form-field-wide hero-copy-reset-row">
                            <button type="button" class="secondary-button" id="settings-hero-copy-reset">
                                Восстановить исходные тексты
                            </button>
                        </div>
                    </div>
                </div>

                <div class="settings-row settings-steps">
                    <div class="settings-row-copy">
                        <h2>Три простых шага</h2>
                        <p class="backup-description">
                            Блок «Как это работает» на главной странице. Здесь можно
                            изменить подпись над заголовком и сам заголовок раздела,
                            а также задать заголовок и описание каждого шага на русском
                            и аргентинском испанском. Если перевод не заполнен, на сайте
                            показывается русский текст. Можно добавить от 1 до 5 шагов;
                            порядок на сайте совпадает с порядком в этом списке.
                        </p>
                    </div>
                    <div class="steps-editor">
                        <div class="step-editor-card">
                            <div class="step-editor-head">
                                <span class="step-editor-title">Заголовок раздела</span>
                                <div class="step-editor-actions">
                                    <button type="button" class="secondary-button" id="settings-steps-copy-reset">
                                        Восстановить исходные надписи
                                    </button>
                                </div>
                            </div>
                            <div class="step-editor-fields">
                                <div class="step-editor-language">
                                    <p class="step-editor-language-title">Русский</p>
                                    <div class="form-field">
                                        <label for="setting-steps-eyebrow-ru">Подпись над заголовком</label>
                                        <input
                                            type="text"
                                            id="setting-steps-eyebrow-ru"
                                            maxlength="1000"
                                            autocomplete="off"
                                        >
                                    </div>
                                    <div class="form-field">
                                        <label for="setting-steps-title-ru">Заголовок раздела</label>
                                        <input
                                            type="text"
                                            id="setting-steps-title-ru"
                                            maxlength="1000"
                                            autocomplete="off"
                                        >
                                    </div>
                                </div>
                                <div class="step-editor-language">
                                    <p class="step-editor-language-title">Español (es-AR)</p>
                                    <div class="form-field">
                                        <label for="setting-steps-eyebrow-es">Подпись над заголовком</label>
                                        <input
                                            type="text"
                                            id="setting-steps-eyebrow-es"
                                            maxlength="1000"
                                            autocomplete="off"
                                        >
                                    </div>
                                    <div class="form-field">
                                        <label for="setting-steps-title-es">Заголовок раздела</label>
                                        <input
                                            type="text"
                                            id="setting-steps-title-es"
                                            maxlength="1000"
                                            autocomplete="off"
                                        >
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="steps-editor-list" id="settings-steps-list"></div>
                        <div class="steps-editor-add">
                            <button type="button" class="secondary-button" id="settings-step-add">
                                Добавить шаг
                            </button>
                        </div>
                    </div>
                </div>

                <div class="settings-row settings-gallery-copy">
                    <div class="settings-row-copy">
                        <h2>Тексты галереи</h2>
                        <p class="backup-description">
                            Тексты титульного блока страницы «Галерея»: подпись над
                            заголовком, две строки заголовка и вступительный текст.
                            Исходные тексты всегда сохраняются в приложении. Если
                            оставить поле пустым, соответствующий элемент будет
                            полностью скрыт на странице галереи. Кнопка
                            восстановления возвращает все исходные тексты.
                        </p>
                    </div>
                    <div class="gallery-copy-editor">
                        <div class="form-field form-field-wide">
                            <label for="setting-gallery-eyebrow">Подпись над заголовком</label>
                            <input
                                type="text"
                                id="setting-gallery-eyebrow"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.gallery_copy?.eyebrow ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-gallery-title">Заголовок: первая часть</label>
                            <input
                                type="text"
                                id="setting-gallery-title"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.gallery_copy?.title ?? "")}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="setting-gallery-title-accent">Заголовок: выделенная часть</label>
                            <input
                                type="text"
                                id="setting-gallery-title-accent"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.gallery_copy?.title_accent ?? "")}"
                            >
                        </div>
                        <div class="form-field form-field-wide">
                            <label for="setting-gallery-lead">Описание под заголовком</label>
                            <textarea
                                id="setting-gallery-lead"
                                rows="3"
                                maxlength="2000"
                            >${escapeHtml(settings.gallery_copy?.lead ?? "")}</textarea>
                        </div>
                        <div class="form-field-wide gallery-copy-reset-row">
                            <button type="button" class="secondary-button" id="settings-gallery-copy-reset">
                                Восстановить исходные тексты
                            </button>
                        </div>
                    </div>
                </div>

                <div class="settings-row">
                    <div class="settings-row-copy">
                        <h2>Отображение цен</h2>
                        <p class="backup-description">
                            Если выключено, стоимость блюд, корзины, заказа и итоговые суммы
                            полностью скрыты от клиентов. Цены в базе и в админ-панели
                            остаются без изменений.
                        </p>
                    </div>
                    <label class="checkbox-label settings-checkbox">
                        <input type="checkbox" id="setting-show-prices" ${settings.show_prices ? "checked" : ""}>
                        <span>Показывать цены клиентам</span>
                    </label>
                </div>

                <div class="settings-row">
                    <div class="settings-row-copy">
                        <h2>Валюта сайта</h2>
                        <p class="backup-description">
                            Обозначение валюты для всех цен на публичной стороне.
                            Переключение не меняет числовые значения и не выполняет конвертацию.
                        </p>
                    </div>
                    <div class="form-field settings-currency">
                        <label for="setting-currency">Валюта</label>
                        <select id="setting-currency">
                            ${settingsCurrencyOptions(settings.currency)}
                        </select>
                    </div>
                </div>

                <div class="settings-row settings-contacts">
                    <div class="settings-row-copy">
                        <h2>Контакты</h2>
                        <p class="backup-description">
                            Контакты показываются в нижней части главной страницы.
                            Нажатие на контакт копирует его значение в буфер обмена.
                            QR-код для отмеченных записей строится из значения контакта
                            и показывается только на широких экранах.
                            Отметьте до двух контактов галочкой «В уведомлении о заказе» —
                            они появятся на странице подтверждения заказа. Если ни один
                            контакт не отмечен, уведомление не показывается.
                            Порядок записей сохраняется.
                        </p>
                    </div>
                    <div class="contacts-editor">
                        <div class="contacts-editor-list" id="settings-contacts-list"></div>
                        <p class="hint" id="settings-contacts-empty" hidden>
                            Контактов пока нет. Добавьте первую запись.
                        </p>
                        <div class="contacts-editor-add">
                            <button type="button" class="secondary-button" id="settings-contact-add">
                                Добавить контакт
                            </button>
                        </div>
                    </div>
                </div>

                <div class="settings-row settings-coverage-copy">
                    <div class="settings-row-copy">
                        <h2>Тексты страницы «Зоны работы»</h2>
                        <p class="backup-description">
                            Приветственный блок страницы «Зоны работы»: подпись над
                            заголовком, сам заголовок, вступительный текст и
                            примечание о выезде за пределы зоны. Исходные тексты
                            всегда сохраняются в приложении. Если оставить поле
                            пустым, соответствующий элемент будет полностью скрыт.
                            Кнопка восстановления возвращает все исходные тексты.
                            Чтобы добавить испанский перевод, введите его после
                            символа <code>|</code>: «Русский текст | Texto en español».
                        </p>
                    </div>
                    <div class="coverage-copy-editor">
                        <div class="form-field form-field-wide">
                            <label for="setting-coverage-eyebrow">Подпись над заголовком</label>
                            <input
                                type="text"
                                id="setting-coverage-eyebrow"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.coverage_copy?.eyebrow ?? "")}"
                            >
                        </div>
                        <div class="form-field form-field-wide">
                            <label for="setting-coverage-title">Заголовок</label>
                            <input
                                type="text"
                                id="setting-coverage-title"
                                maxlength="2000"
                                autocomplete="off"
                                value="${escapeHtml(settings.coverage_copy?.title ?? "")}"
                            >
                        </div>
                        <div class="form-field form-field-wide">
                            <label for="setting-coverage-lead">Вступительный текст</label>
                            <textarea
                                id="setting-coverage-lead"
                                rows="3"
                                maxlength="2000"
                            >${escapeHtml(settings.coverage_copy?.lead ?? "")}</textarea>
                        </div>
                        <div class="form-field form-field-wide">
                            <label for="setting-coverage-outside-note">Примечание о выезде за пределы зоны</label>
                            <textarea
                                id="setting-coverage-outside-note"
                                rows="2"
                                maxlength="2000"
                            >${escapeHtml(settings.coverage_copy?.outside_note ?? "")}</textarea>
                        </div>
                        <div class="form-field-wide coverage-copy-reset-row">
                            <button type="button" class="secondary-button" id="settings-coverage-copy-reset">
                                Восстановить исходные тексты
                            </button>
                        </div>
                    </div>
                </div>

                <div class="settings-row settings-coverage">
                    <div class="settings-row-copy">
                        <h2>Зоны работы</h2>
                        <p class="backup-description">
                            Выберите районы Буэнос-Айреса, в которые вы доставляете заказы.
                            Отмеченные районы выделяются на карте фирменным терракотовым
                            цветом и публикуются на странице «Зоны работы».
                            Список и карта используют одни и те же данные, поэтому всегда
                            совпадают. Изменения появятся на сайте после сохранения настроек.
                            Пока настройка не сохранена, включены все районы.
                        </p>
                    </div>
                    <div class="coverage-editor">
                        <div class="coverage-editor-panel">
                            <div class="coverage-editor-toolbar">
                                <p class="coverage-editor-count" id="settings-coverage-count">Загружаем районы…</p>
                                <div class="coverage-editor-actions">
                                    <button type="button" class="secondary-button" id="settings-coverage-all">
                                        Выбрать все
                                    </button>
                                    <button type="button" class="secondary-button" id="settings-coverage-none">
                                        Снять все
                                    </button>
                                </div>
                            </div>
                            <div class="coverage-editor-list" id="settings-coverage-list" aria-busy="true"></div>
                        </div>
                        <div class="coverage-editor-preview">
                            <p class="coverage-preview-title">Предпросмотр карты</p>
                            <div class="coverage-preview-map" id="settings-coverage-preview" aria-busy="true"></div>
                            <p class="hint">
                                Предпросмотр показывает текущий выбор. Он обновляется сразу,
                                но публикуется только после нажатия «Сохранить настройки».
                            </p>
                        </div>
                    </div>
                </div>

                <div class="settings-actions">
                    <button class="primary-button" type="submit" id="settings-save-button">
                        Сохранить настройки
                    </button>
                </div>
            </form>
        </div>
    `;

    const form = pageContent.querySelector("#site-settings-form");
    const brandName = pageContent.querySelector("#setting-brand-name");
    const showPrices = pageContent.querySelector("#setting-show-prices");
    const currency = pageContent.querySelector("#setting-currency");
    const showLogo = pageContent.querySelector("#setting-show-logo");
    const logoPreview = pageContent.querySelector("#settings-logo-preview");
    const logoInput = pageContent.querySelector("#settings-logo-input");
    const logoUploadButton = pageContent.querySelector("#settings-logo-upload");
    const logoRemoveButton = pageContent.querySelector("#settings-logo-remove");
    const heroPreview = pageContent.querySelector("#settings-hero-preview");
    const heroInput = pageContent.querySelector("#settings-hero-input");
    const heroUploadButton = pageContent.querySelector("#settings-hero-upload");
    const heroRemoveButton = pageContent.querySelector("#settings-hero-remove");
    const heroCopyFields = {
        eyebrow: pageContent.querySelector("#setting-hero-eyebrow"),
        title: pageContent.querySelector("#setting-hero-title"),
        titleAccent: pageContent.querySelector("#setting-hero-title-accent"),
        lead: pageContent.querySelector("#setting-hero-lead"),
        point1: pageContent.querySelector("#setting-hero-point-1"),
        point2: pageContent.querySelector("#setting-hero-point-2"),
        point3: pageContent.querySelector("#setting-hero-point-3"),
        badgeLabel: pageContent.querySelector("#setting-hero-badge-label"),
        badgeText: pageContent.querySelector("#setting-hero-badge-text")
    };
    const heroCopyResetButton = pageContent.querySelector("#settings-hero-copy-reset");
    const galleryCopyFields = {
        eyebrow: pageContent.querySelector("#setting-gallery-eyebrow"),
        title: pageContent.querySelector("#setting-gallery-title"),
        titleAccent: pageContent.querySelector("#setting-gallery-title-accent"),
        lead: pageContent.querySelector("#setting-gallery-lead")
    };
    const galleryCopyResetButton = pageContent.querySelector("#settings-gallery-copy-reset");
    const coverageCopyFields = {
        eyebrow: pageContent.querySelector("#setting-coverage-eyebrow"),
        title: pageContent.querySelector("#setting-coverage-title"),
        lead: pageContent.querySelector("#setting-coverage-lead"),
        outsideNote: pageContent.querySelector("#setting-coverage-outside-note")
    };
    const coverageCopyResetButton = pageContent.querySelector("#settings-coverage-copy-reset");
    const stepsCopyFields = {
        eyebrowRu: pageContent.querySelector("#setting-steps-eyebrow-ru"),
        eyebrowEs: pageContent.querySelector("#setting-steps-eyebrow-es"),
        titleRu: pageContent.querySelector("#setting-steps-title-ru"),
        titleEs: pageContent.querySelector("#setting-steps-title-es")
    };
    const stepsCopyResetButton = pageContent.querySelector("#settings-steps-copy-reset");
    const stepsListEditor = pageContent.querySelector("#settings-steps-list");
    const stepAddButton = pageContent.querySelector("#settings-step-add");
    const maxSteps = 5;
    const saveButton = pageContent.querySelector("#settings-save-button");
    let hasLogo = Boolean(settings.logo_url);
    let hasHeroPhoto = Boolean(settings.hero_photo_url);

    setLogoControls(settings);
    setHeroControls(settings);

    const contactsListEditor = pageContent.querySelector("#settings-contacts-list");
    const contactsEmpty = pageContent.querySelector("#settings-contacts-empty");
    const contactAddButton = pageContent.querySelector("#settings-contact-add");
    const maxOrderNoticeContacts = 2;
    let contactDraft = Array.isArray(settings.contacts)
        ? settings.contacts.map((contact) => ({
            name: String(contact?.name ?? ""),
            value: String(contact?.value ?? ""),
            showQr: contact?.show_qr === true,
            orderNotice: contact?.order_notice === true
        }))
        : [];

    function renderContactsEditor() {
        contactsEmpty.hidden = contactDraft.length > 0;
        contactsListEditor.innerHTML = contactDraft.map((contact, index) => `
            <div class="contact-editor-row" data-contact-index="${index}">
                <div class="form-field">
                    <label for="contact-name-${index}">Название</label>
                    <input
                        type="text"
                        id="contact-name-${index}"
                        data-contact-field="name"
                        maxlength="120"
                        autocomplete="off"
                        placeholder="Instagram"
                        value="${escapeHtml(contact.name)}"
                    >
                </div>
                <div class="form-field">
                    <label for="contact-value-${index}">Значение</label>
                    <input
                        type="text"
                        id="contact-value-${index}"
                        data-contact-field="value"
                        maxlength="500"
                        autocomplete="off"
                        placeholder="https://instagram.com/example"
                        value="${escapeHtml(contact.value)}"
                    >
                </div>
                <label class="checkbox-label contact-editor-qr">
                    <input
                        type="checkbox"
                        data-contact-field="show_qr"
                        ${contact.showQr ? "checked" : ""}
                    >
                    <span>Показывать QR-код</span>
                </label>
                <label class="checkbox-label contact-editor-notice">
                    <input
                        type="checkbox"
                        data-contact-field="order_notice"
                        ${contact.orderNotice ? "checked" : ""}
                    >
                    <span>В уведомлении о заказе</span>
                </label>
                <div class="contact-editor-actions">
                    <button type="button" class="action-button" data-contact-action="up" ${index === 0 ? "disabled" : ""}>
                        Выше
                    </button>
                    <button type="button" class="action-button" data-contact-action="down" ${index === contactDraft.length - 1 ? "disabled" : ""}>
                        Ниже
                    </button>
                    <button type="button" class="action-button action-danger" data-contact-action="remove">
                        Удалить
                    </button>
                </div>
            </div>
        `).join("");
    }

    function focusContactControl(index, action) {
        if (action === "name" || action === "value") {
            const input = contactsListEditor.querySelector(
                `[data-contact-index="${index}"] [data-contact-field="${action}"]`
            );
            if (input) {
                input.focus();
                return;
            }
        } else if (action) {
            const button = contactsListEditor.querySelector(
                `[data-contact-index="${index}"] [data-contact-action="${action}"]`
            );
            if (button) {
                button.focus();
                return;
            }
        }

        contactAddButton.focus();
    }

    function collectContactsForSave() {
        const prepared = [];

        for (let index = 0; index < contactDraft.length; index += 1) {
            const name = contactDraft[index].name.trim();
            const value = contactDraft[index].value.trim();

            if (name === "" && value === "") {
                continue;
            }
            if (name === "" || value === "") {
                toast("Укажите название и значение для каждого контакта.", "error");
                focusContactControl(index, name === "" ? "name" : "value");
                return null;
            }

            prepared.push({
                name,
                value,
                show_qr: contactDraft[index].showQr === true,
                order_notice: contactDraft[index].orderNotice === true
            });
        }

        return prepared;
    }

    contactsListEditor.addEventListener("input", (event) => {
        const input = event.target.closest("[data-contact-field]");
        if (!input) {
            return;
        }

        const row = input.closest("[data-contact-index]");
        const index = Number(row ? row.dataset.contactIndex : NaN);
        if (!Number.isInteger(index) || !contactDraft[index]) {
            return;
        }

        const fieldName = input.dataset.contactField;
        const field = fieldName === "show_qr"
            ? "showQr"
            : fieldName === "order_notice"
                ? "orderNotice"
                : fieldName;

        // Up to two contacts can feed the order notification. Checking a third
        // row is refused with a toast; unchecking is always allowed.
        if (field === "orderNotice") {
            const checked = input.checked;
            if (checked) {
                const selectedElsewhere = contactDraft.reduce(
                    (count, item, itemIndex) => (
                        count + (itemIndex !== index && item.orderNotice ? 1 : 0)
                    ),
                    0
                );
                if (selectedElsewhere >= maxOrderNoticeContacts) {
                    input.checked = false;
                    toast("В уведомлении о заказе можно отметить не больше двух контактов.", "error");
                    return;
                }
            }
            contactDraft[index].orderNotice = checked;
            return;
        }

        contactDraft[index][field] = input.type === "checkbox"
            ? input.checked
            : input.value;
    });

    contactsListEditor.addEventListener("click", (event) => {
        const button = event.target.closest("[data-contact-action]");
        if (!button) {
            return;
        }

        const row = button.closest("[data-contact-index]");
        const index = Number(row ? row.dataset.contactIndex : NaN);
        if (!Number.isInteger(index) || !contactDraft[index]) {
            return;
        }

        const action = button.dataset.contactAction;
        let nextIndex = index;

        if (action === "remove") {
            contactDraft.splice(index, 1);
            nextIndex = Math.min(index, contactDraft.length - 1);
        } else if (action === "up" && index > 0) {
            [contactDraft[index - 1], contactDraft[index]] = [contactDraft[index], contactDraft[index - 1]];
            nextIndex = index - 1;
        } else if (action === "down" && index < contactDraft.length - 1) {
            [contactDraft[index + 1], contactDraft[index]] = [contactDraft[index], contactDraft[index + 1]];
            nextIndex = index + 1;
        } else {
            return;
        }

        renderContactsEditor();
        focusContactControl(nextIndex, action);
    });

    contactAddButton.addEventListener("click", () => {
        if (contactDraft.length >= 50) {
            toast("Можно добавить не больше 50 контактов.", "error");
            return;
        }

        contactDraft.push({ name: "", value: "", showQr: false, orderNotice: false });
        renderContactsEditor();
        focusContactControl(contactDraft.length - 1, "name");
    });

    renderContactsEditor();

    const coverageListEditor = pageContent.querySelector("#settings-coverage-list");
    const coverageCount = pageContent.querySelector("#settings-coverage-count");
    const coverageAllButton = pageContent.querySelector("#settings-coverage-all");
    const coverageNoneButton = pageContent.querySelector("#settings-coverage-none");
    const coveragePreview = pageContent.querySelector("#settings-coverage-preview");
    const coverageMapCore = window.FoodServiceCoverageMap;
    let coverageData = null;
    let coverageCatalog = [];
    let coverageSelected = new Set();
    let coverageReady = false;

    function coverageDraft() {
        return coverageCatalog
            .map((zone) => zone.id)
            .filter((id) => coverageSelected.has(id));
    }

    function updateCoverageCount() {
        if (!coverageCount) {
            return;
        }
        coverageCount.textContent = coverageReady
            ? `Выбрано: ${coverageSelected.size} из ${coverageCatalog.length}`
            : "Загружаем районы…";
    }

    function syncCoverageControls() {
        if (!coverageListEditor) {
            return;
        }

        coverageListEditor.querySelectorAll("[data-coverage-zone]").forEach((input) => {
            input.checked = coverageSelected.has(input.dataset.coverageZone);
        });
        updateCoverageCount();

        if (coverageMapCore && coverageData && coveragePreview) {
            coverageMapCore.setSelected(coveragePreview, coverageDraft(), coverageData);
        }
    }

    function renderCoverageEditor() {
        if (!coverageListEditor) {
            return;
        }

        coverageListEditor.setAttribute("aria-busy", "false");
        coverageListEditor.innerHTML = coverageCatalog.map((zone) => `
            <label class="coverage-option">
                <input
                    type="checkbox"
                    data-coverage-zone="${escapeHtml(zone.id)}"
                    ${coverageSelected.has(zone.id) ? "checked" : ""}
                >
                <span>${escapeHtml(zone.name)}</span>
            </label>
        `).join("");
        updateCoverageCount();
    }

    function setCoverageControls(value) {
        if (!coverageMapCore || !coverageData) {
            return;
        }

        coverageSelected = coverageMapCore.selectedFrom(
            Array.isArray(value?.coverage_zones) ? value.coverage_zones : null,
            coverageData
        );
        syncCoverageControls();
    }

    const coverageReadyPromise = (async () => {
        if (!coverageMapCore || !coveragePreview || !coverageListEditor) {
            if (coverageCount) {
                coverageCount.textContent = "Не удалось загрузить карту районов.";
            }
            return;
        }

        try {
            coverageData = await coverageMapCore.load();
            coverageCatalog = coverageData.zones;
            coverageSelected = coverageMapCore.selectedFrom(
                Array.isArray(settings.coverage_zones) ? settings.coverage_zones : null,
                coverageData
            );
            coverageReady = true;
            renderCoverageEditor();
            coveragePreview.setAttribute("aria-busy", "false");
            await coverageMapCore.render(coveragePreview, coverageDraft(), {
                label: "Предпросмотр зон обслуживания Буэнос-Айреса",
                interactive: false
            });
        } catch (error) {
            coverageReady = false;
            if (coverageCount) {
                coverageCount.textContent = "Не удалось загрузить карту районов.";
            }
            coverageListEditor.innerHTML = `
                <p class="hint">Проверьте соединение и обновите страницу.</p>
            `;
        }
    })();

    coverageListEditor.addEventListener("change", (event) => {
        const input = event.target.closest("[data-coverage-zone]");
        if (!input || !coverageReady) {
            return;
        }

        if (input.checked) {
            coverageSelected.add(input.dataset.coverageZone);
        } else {
            coverageSelected.delete(input.dataset.coverageZone);
        }
        updateCoverageCount();

        if (coverageMapCore && coverageData && coveragePreview) {
            coverageMapCore.setSelected(coveragePreview, coverageDraft(), coverageData);
        }
    });

    coverageAllButton.addEventListener("click", () => {
        if (!coverageReady) {
            return;
        }
        coverageSelected = new Set(coverageCatalog.map((zone) => zone.id));
        syncCoverageControls();
    });

    coverageNoneButton.addEventListener("click", () => {
        if (!coverageReady) {
            return;
        }
        coverageSelected = new Set();
        syncCoverageControls();
    });

    function setLogoControls(value) {
        hasLogo = Boolean(value.logo_url);

        if (hasLogo) {
            logoPreview.innerHTML = `<img src="${escapeHtml(value.logo_url)}" alt="Логотип сайта">`;
            const image = logoPreview.querySelector("img");
            if (image) {
                image.addEventListener("error", () => {
                    logoPreview.innerHTML = `<div class="settings-logo-empty">Не удалось загрузить логотип</div>`;
                }, { once: true });
            }
        } else {
            logoPreview.innerHTML = `<div class="settings-logo-empty">Логотип не загружен</div>`;
        }

        logoUploadButton.textContent = hasLogo ? "Заменить логотип" : "Загрузить логотип";
        logoRemoveButton.hidden = !hasLogo;
        showLogo.disabled = !hasLogo;
        showLogo.checked = hasLogo ? Boolean(value.show_logo) : false;
    }

    function setHeroControls(value) {
        hasHeroPhoto = Boolean(value.hero_photo_url);

        if (hasHeroPhoto) {
            heroPreview.innerHTML = `<img src="${escapeHtml(value.hero_photo_url)}" alt="Главное фото">`;
            const image = heroPreview.querySelector("img");
            if (image) {
                image.addEventListener("error", () => {
                    heroPreview.innerHTML = `<div class="settings-logo-empty">Не удалось загрузить фото</div>`;
                }, { once: true });
            }
        } else {
            heroPreview.innerHTML = `<div class="settings-logo-empty">Фото не загружено</div>`;
        }

        heroUploadButton.textContent = hasHeroPhoto ? "Заменить фото" : "Загрузить фото";
        heroRemoveButton.hidden = !hasHeroPhoto;
    }

    function setHeroCopyControls(value) {
        const copy = value && typeof value === "object" ? value : {};
        const read = (key) => typeof copy[key] === "string" ? copy[key] : "";

        heroCopyFields.eyebrow.value = read("eyebrow");
        heroCopyFields.title.value = read("title");
        heroCopyFields.titleAccent.value = read("title_accent");
        heroCopyFields.lead.value = read("lead");
        heroCopyFields.point1.value = read("point_1");
        heroCopyFields.point2.value = read("point_2");
        heroCopyFields.point3.value = read("point_3");
        heroCopyFields.badgeLabel.value = read("badge_label");
        heroCopyFields.badgeText.value = read("badge_text");
    }

    setHeroCopyControls(settings.hero_copy);

    function setGalleryCopyControls(value) {
        const copy = value && typeof value === "object" ? value : {};
        const read = (key) => typeof copy[key] === "string" ? copy[key] : "";

        galleryCopyFields.eyebrow.value = read("eyebrow");
        galleryCopyFields.title.value = read("title");
        galleryCopyFields.titleAccent.value = read("title_accent");
        galleryCopyFields.lead.value = read("lead");
    }

    setGalleryCopyControls(settings.gallery_copy);

    function setCoverageCopyControls(value) {
        const copy = value && typeof value === "object" ? value : {};
        const read = (key) => typeof copy[key] === "string" ? copy[key] : "";

        coverageCopyFields.eyebrow.value = read("eyebrow");
        coverageCopyFields.title.value = read("title");
        coverageCopyFields.lead.value = read("lead");
        coverageCopyFields.outsideNote.value = read("outside_note");
    }

    setCoverageCopyControls(settings.coverage_copy);

    function splitStepCopy(value) {
        const text = typeof value === "string" ? value : "";
        const separator = text.indexOf("|");
        if (separator < 0) {
            return { russian: text.trim(), spanish: "" };
        }
        return {
            russian: text.slice(0, separator).trim(),
            spanish: text.slice(separator + 1).trim()
        };
    }

    function joinStepCopy(russian, spanish) {
        const left = String(russian ?? "").trim();
        const right = String(spanish ?? "").trim();
        if (left === "" && right === "") {
            return "";
        }
        if (right === "") {
            return left;
        }
        return `${left} | ${right}`;
    }

    function setStepsCopyControls(value) {
        const copy = value && typeof value === "object" ? value : {};
        const eyebrow = splitStepCopy(copy.eyebrow);
        const title = splitStepCopy(copy.title);

        stepsCopyFields.eyebrowRu.value = eyebrow.russian;
        stepsCopyFields.eyebrowEs.value = eyebrow.spanish;
        stepsCopyFields.titleRu.value = title.russian;
        stepsCopyFields.titleEs.value = title.spanish;
    }

    setStepsCopyControls(settings.steps_copy);

    function stepsDraftFrom(value) {
        return Array.isArray(value)
            ? value.map((step) => {
                const title = splitStepCopy(step?.title);
                const description = splitStepCopy(step?.description);
                return {
                    titleRu: title.russian,
                    titleEs: title.spanish,
                    descriptionRu: description.russian,
                    descriptionEs: description.spanish
                };
            })
            : [];
    }

    let stepDraft = stepsDraftFrom(settings.steps);

    function setStepsControls(value) {
        stepDraft = stepsDraftFrom(value);
        renderStepsEditor();
    }

    function updateStepAddButton() {
        stepAddButton.disabled = stepDraft.length >= maxSteps;
    }

    function renderStepsEditor() {
        stepsListEditor.innerHTML = stepDraft.map((step, index) => `
            <div class="step-editor-card" data-step-index="${index}">
                <div class="step-editor-head">
                    <span class="step-editor-title">Шаг ${index + 1}</span>
                    <div class="step-editor-actions">
                        <button type="button" class="action-button" data-step-action="up" ${index === 0 ? "disabled" : ""}>
                            Выше
                        </button>
                        <button type="button" class="action-button" data-step-action="down" ${index === stepDraft.length - 1 ? "disabled" : ""}>
                            Ниже
                        </button>
                        <button type="button" class="action-button action-danger" data-step-action="remove" ${stepDraft.length <= 1 ? "disabled" : ""}>
                            Удалить
                        </button>
                    </div>
                </div>
                <div class="step-editor-fields">
                    <div class="step-editor-language">
                        <p class="step-editor-language-title">Русский</p>
                        <div class="form-field">
                            <label for="step-${index}-title-ru">Заголовок</label>
                            <input
                                type="text"
                                id="step-${index}-title-ru"
                                data-step-field="titleRu"
                                maxlength="1000"
                                autocomplete="off"
                                value="${escapeHtml(step.titleRu)}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="step-${index}-description-ru">Описание</label>
                            <textarea
                                id="step-${index}-description-ru"
                                data-step-field="descriptionRu"
                                rows="3"
                                maxlength="1000"
                            >${escapeHtml(step.descriptionRu)}</textarea>
                        </div>
                    </div>
                    <div class="step-editor-language">
                        <p class="step-editor-language-title">Español (es-AR)</p>
                        <div class="form-field">
                            <label for="step-${index}-title-es">Заголовок</label>
                            <input
                                type="text"
                                id="step-${index}-title-es"
                                data-step-field="titleEs"
                                maxlength="1000"
                                autocomplete="off"
                                value="${escapeHtml(step.titleEs)}"
                            >
                        </div>
                        <div class="form-field">
                            <label for="step-${index}-description-es">Описание</label>
                            <textarea
                                id="step-${index}-description-es"
                                data-step-field="descriptionEs"
                                rows="3"
                                maxlength="1000"
                            >${escapeHtml(step.descriptionEs)}</textarea>
                        </div>
                    </div>
                </div>
            </div>
        `).join("");
        updateStepAddButton();
    }

    function focusStepControl(index, field) {
        const control = stepsListEditor.querySelector(
            `[data-step-index="${index}"] [data-step-field="${field}"]`
        );
        if (control) {
            control.focus();
            return;
        }
        stepAddButton.focus();
    }

    function collectStepsForSave() {
        const prepared = [];

        for (let index = 0; index < stepDraft.length; index += 1) {
            const step = stepDraft[index];
            const title = joinStepCopy(step.titleRu, step.titleEs);
            const description = joinStepCopy(step.descriptionRu, step.descriptionEs);

            if (title === "" && description === "") {
                continue;
            }
            if (title.length > 2000 || description.length > 2000) {
                toast("Текст шага слишком длинный.", "error");
                focusStepControl(index, title.length > 2000 ? "titleRu" : "descriptionRu");
                return null;
            }

            prepared.push({ title, description });
        }

        if (prepared.length === 0) {
            toast("Добавьте хотя бы один шаг.", "error");
            focusStepControl(0, "titleRu");
            return null;
        }

        return prepared;
    }

    function collectStepsCopyForSave() {
        const eyebrow = joinStepCopy(
            stepsCopyFields.eyebrowRu.value,
            stepsCopyFields.eyebrowEs.value
        );
        const title = joinStepCopy(
            stepsCopyFields.titleRu.value,
            stepsCopyFields.titleEs.value
        );

        if (eyebrow.length > 2000 || title.length > 2000) {
            toast("Надписи блока «Как это работает» слишком длинные.", "error");
            return null;
        }

        return { eyebrow, title };
    }

    stepsListEditor.addEventListener("input", (event) => {
        const control = event.target.closest("[data-step-field]");
        if (!control) {
            return;
        }

        const row = control.closest("[data-step-index]");
        const index = Number(row ? row.dataset.stepIndex : NaN);
        if (!Number.isInteger(index) || !stepDraft[index]) {
            return;
        }

        stepDraft[index][control.dataset.stepField] = control.value;
    });

    stepsListEditor.addEventListener("click", (event) => {
        const button = event.target.closest("[data-step-action]");
        if (!button) {
            return;
        }

        const row = button.closest("[data-step-index]");
        const index = Number(row ? row.dataset.stepIndex : NaN);
        if (!Number.isInteger(index) || !stepDraft[index]) {
            return;
        }

        const action = button.dataset.stepAction;
        let nextIndex = index;

        if (action === "remove") {
            if (stepDraft.length <= 1) {
                return;
            }
            stepDraft.splice(index, 1);
            nextIndex = Math.min(index, stepDraft.length - 1);
        } else if (action === "up" && index > 0) {
            [stepDraft[index - 1], stepDraft[index]] = [stepDraft[index], stepDraft[index - 1]];
            nextIndex = index - 1;
        } else if (action === "down" && index < stepDraft.length - 1) {
            [stepDraft[index + 1], stepDraft[index]] = [stepDraft[index], stepDraft[index + 1]];
            nextIndex = index + 1;
        } else {
            return;
        }

        renderStepsEditor();
        focusStepControl(nextIndex, "titleRu");
    });

    stepAddButton.addEventListener("click", () => {
        if (stepDraft.length >= maxSteps) {
            toast("Можно добавить не больше 5 шагов.", "error");
            return;
        }

        stepDraft.push({
            titleRu: "",
            titleEs: "",
            descriptionRu: "",
            descriptionEs: ""
        });
        renderStepsEditor();
        focusStepControl(stepDraft.length - 1, "titleRu");
    });

    renderStepsEditor();

    logoUploadButton.addEventListener("click", () => {
        logoInput.click();
    });

    logoInput.addEventListener("change", async () => {
        const file = logoInput.files && logoInput.files[0] ? logoInput.files[0] : null;
        if (!file) {
            return;
        }

        const allowedTypes = ["image/png", "image/jpeg", "image/webp", "image/svg+xml"];
        if (file.type && !allowedTypes.includes(file.type)) {
            logoInput.value = "";
            toast("Поддерживаются только PNG, JPG/JPEG, WebP и SVG.", "error");
            return;
        }

        if (file.size > 20 * 1024 * 1024) {
            logoInput.value = "";
            toast("Файл слишком большой. Максимум 20 МБ.", "error");
            return;
        }

        const formData = new FormData();
        formData.append("logo", file, file.name || "site-logo");

        logoUploadButton.disabled = true;
        logoRemoveButton.disabled = true;
        logoUploadButton.textContent = "Загружаем…";

        try {
            const updated = await api("/api/admin/settings/logo", {
                method: "POST",
                body: formData
            });
            setLogoControls(updated);
            toast("Логотип загружен. Включите переключатель и сохраните настройки.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            logoInput.value = "";
            logoUploadButton.disabled = false;
            logoRemoveButton.disabled = false;
            logoUploadButton.textContent = hasLogo ? "Заменить логотип" : "Загрузить логотип";
        }
    });

    logoRemoveButton.addEventListener("click", async () => {
        if (!window.confirm("Удалить загруженный логотип? В шапке снова будет эмодзи тарелки.")) {
            return;
        }

        logoRemoveButton.disabled = true;
        try {
            const updated = await api("/api/admin/settings/logo", { method: "DELETE" });
            setLogoControls(updated);
            toast("Логотип удалён.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            logoRemoveButton.disabled = false;
        }
    });

    heroUploadButton.addEventListener("click", () => {
        heroInput.click();
    });

    heroInput.addEventListener("change", async () => {
        const file = heroInput.files && heroInput.files[0] ? heroInput.files[0] : null;
        if (!file) {
            return;
        }

        const allowedTypes = ["image/png", "image/jpeg", "image/webp"];
        if (file.type && !allowedTypes.includes(file.type)) {
            heroInput.value = "";
            toast("Поддерживаются только PNG, JPG/JPEG и WebP.", "error");
            return;
        }

        if (file.size > 20 * 1024 * 1024) {
            heroInput.value = "";
            toast("Файл слишком большой. Максимум 20 МБ.", "error");
            return;
        }

        const formData = new FormData();
        formData.append("hero_photo", file, file.name || "hero-photo");

        heroUploadButton.disabled = true;
        heroRemoveButton.disabled = true;
        heroUploadButton.textContent = "Загружаем…";

        try {
            const updated = await api("/api/admin/settings/hero-photo", {
                method: "POST",
                body: formData
            });
            setHeroControls(updated);
            toast("Главное фото загружено.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            heroInput.value = "";
            heroUploadButton.disabled = false;
            heroRemoveButton.disabled = false;
            heroUploadButton.textContent = hasHeroPhoto ? "Заменить фото" : "Загрузить фото";
        }
    });

    heroRemoveButton.addEventListener("click", async () => {
        if (!window.confirm("Удалить главное фото? На главной снова будет стандартная иллюстрация.")) {
            return;
        }

        heroRemoveButton.disabled = true;
        try {
            const updated = await api("/api/admin/settings/hero-photo", { method: "DELETE" });
            setHeroControls(updated);
            toast("Главное фото удалено.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            heroRemoveButton.disabled = false;
        }
    });

    heroCopyResetButton.addEventListener("click", async () => {
        if (!window.confirm(
            "Восстановить исходные тексты приветственного блока? " +
            "Все ваши изменения этих текстов будут удалены."
        )) {
            return;
        }

        heroCopyResetButton.disabled = true;
        heroCopyResetButton.textContent = "Восстанавливаем…";

        try {
            const updated = await api("/api/admin/settings", {
                method: "PUT",
                body: JSON.stringify({ reset_hero_copy: true })
            });
            setHeroCopyControls(updated.hero_copy);
            toast("Исходные тексты приветственного блока восстановлены.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            heroCopyResetButton.disabled = false;
            heroCopyResetButton.textContent = "Восстановить исходные тексты";
        }
    });

    galleryCopyResetButton.addEventListener("click", async () => {
        if (!window.confirm(
            "Восстановить исходные тексты галереи? " +
            "Все ваши изменения этих текстов будут удалены."
        )) {
            return;
        }

        galleryCopyResetButton.disabled = true;
        galleryCopyResetButton.textContent = "Восстанавливаем…";

        try {
            const updated = await api("/api/admin/settings", {
                method: "PUT",
                body: JSON.stringify({ reset_gallery_copy: true })
            });
            setGalleryCopyControls(updated.gallery_copy);
            toast("Исходные тексты галереи восстановлены.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            galleryCopyResetButton.disabled = false;
            galleryCopyResetButton.textContent = "Восстановить исходные тексты";
        }
    });

    coverageCopyResetButton.addEventListener("click", async () => {
        if (!window.confirm(
            "Восстановить исходные тексты страницы «Зоны работы»? " +
            "Все ваши изменения этих текстов будут удалены."
        )) {
            return;
        }

        coverageCopyResetButton.disabled = true;
        coverageCopyResetButton.textContent = "Восстанавливаем…";

        try {
            const updated = await api("/api/admin/settings", {
                method: "PUT",
                body: JSON.stringify({ reset_coverage_copy: true })
            });
            setCoverageCopyControls(updated.coverage_copy);
            toast("Исходные тексты страницы «Зоны работы» восстановлены.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            coverageCopyResetButton.disabled = false;
            coverageCopyResetButton.textContent = "Восстановить исходные тексты";
        }
    });

    stepsCopyResetButton.addEventListener("click", async () => {
        if (!window.confirm(
            "Восстановить исходные надписи блока «Как это работает»? " +
            "Все ваши изменения заголовка раздела будут удалены."
        )) {
            return;
        }

        stepsCopyResetButton.disabled = true;
        stepsCopyResetButton.textContent = "Восстанавливаем…";

        try {
            const updated = await api("/api/admin/settings", {
                method: "PUT",
                body: JSON.stringify({ reset_steps_copy: true })
            });
            setStepsCopyControls(updated.steps_copy);
            toast("Исходные надписи блока «Как это работает» восстановлены.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            stepsCopyResetButton.disabled = false;
            stepsCopyResetButton.textContent = "Восстановить исходные надписи";
        }
    });

    form.addEventListener("submit", async (event) => {
        event.preventDefault();

        const preparedContacts = collectContactsForSave();
        if (!preparedContacts) {
            return;
        }

        const preparedSteps = collectStepsForSave();
        if (!preparedSteps) {
            return;
        }

        const preparedStepsCopy = collectStepsCopyForSave();
        if (!preparedStepsCopy) {
            return;
        }

        // Let the local barrio list finish loading so a quick submit cannot
        // silently overwrite the saved coverage with an empty selection.
        await coverageReadyPromise;

        saveButton.disabled = true;
        saveButton.textContent = "Сохраняем…";

        try {
            const payload = {
                brand_name: brandName.value,
                show_prices: showPrices.checked,
                currency: currency.value,
                show_logo: showLogo.checked,
                contacts: preparedContacts,
                hero_copy: {
                    eyebrow: heroCopyFields.eyebrow.value,
                    title: heroCopyFields.title.value,
                    title_accent: heroCopyFields.titleAccent.value,
                    lead: heroCopyFields.lead.value,
                    point_1: heroCopyFields.point1.value,
                    point_2: heroCopyFields.point2.value,
                    point_3: heroCopyFields.point3.value,
                    badge_label: heroCopyFields.badgeLabel.value,
                    badge_text: heroCopyFields.badgeText.value
                },
                gallery_copy: {
                    eyebrow: galleryCopyFields.eyebrow.value,
                    title: galleryCopyFields.title.value,
                    title_accent: galleryCopyFields.titleAccent.value,
                    lead: galleryCopyFields.lead.value
                },
                coverage_copy: {
                    eyebrow: coverageCopyFields.eyebrow.value,
                    title: coverageCopyFields.title.value,
                    lead: coverageCopyFields.lead.value,
                    outside_note: coverageCopyFields.outsideNote.value
                },
                steps_copy: preparedStepsCopy,
                steps: preparedSteps
            };

            if (coverageReady) {
                payload.coverage_zones = coverageDraft();
            }

            const updated = await api("/api/admin/settings", {
                method: "PUT",
                body: JSON.stringify(payload)
            });

            brandName.value = updated.brand_name;
            showPrices.checked = updated.show_prices;
            currency.value = updated.currency;
            setLogoControls(updated);
            setHeroControls(updated);
            setHeroCopyControls(updated.hero_copy);
            setGalleryCopyControls(updated.gallery_copy);
            setCoverageCopyControls(updated.coverage_copy);
            setStepsCopyControls(updated.steps_copy);
            setStepsControls(updated.steps);
            setCoverageControls(updated);
            contactDraft = Array.isArray(updated.contacts)
                ? updated.contacts.map((contact) => ({
                    name: String(contact?.name ?? ""),
                    value: String(contact?.value ?? ""),
                    showQr: contact?.show_qr === true,
                    orderNotice: contact?.order_notice === true
                }))
                : [];
            renderContactsEditor();
            toast("Настройки сайта сохранены.", "success");
        } catch (error) {
            toast(error.message, "error");
        } finally {
            saveButton.disabled = false;
            saveButton.textContent = "Сохранить настройки";
        }
    });
}

async function renderSettingsPage() {
    const settings = await api("/api/admin/settings");
    renderSettingsPageContent(settings);
}

const pages = {
    overview: {
        title: "Обзор",
        render: renderOverviewPage
    },
    dishes: {
        title: "Блюда",
        render: renderDishesPage
    },
    ingredients: {
        title: "Ингредиенты",
        render: renderIngredientsPage
    },
    categories: {
        title: "Фильтры",
        render: renderCategoriesPage
    },
    orders: {
        title: "Заказы",
        render: renderOrdersPage
    },
    gallery: {
        title: "Галерея",
        render: renderGalleryPage
    },
    backups: {
        title: "Резервные копии",
        render: renderBackupsPage
    },
    settings: {
        title: "Настройки сайта",
        render: renderSettingsPage
    }
};

let currentPage = null;

function setMobileNavOpen(isOpen) {
    if (!mobileNavToggle || !navMenu) {
        return;
    }

    mobileNavToggle.setAttribute("aria-expanded", String(isOpen));
    navMenu.classList.toggle("is-open", isOpen);
}

function mobileNavIsOpen() {
    return Boolean(navMenu && navMenu.classList.contains("is-open"));
}

async function navigate(pageName, updateHash = true) {
    const page = pages[pageName];
    if (!page) {
        return;
    }

    closeModal();

    navButtons.forEach((button) => {
        const isActive = button.dataset.page === pageName;
        button.classList.toggle("active", isActive);

        if (isActive) {
            button.setAttribute("aria-current", "page");
        } else {
            button.removeAttribute("aria-current");
        }
    });

    currentPage = pageName;
    state.page = pageName;
    pageTitle.textContent = page.title;

    if (mobileNavLabel) {
        mobileNavLabel.textContent = page.title;
    }
    setMobileNavOpen(false);

    if (updateHash) {
        const hash = `#${pageName}`;
        if (window.location.hash !== hash) {
            window.history.replaceState(null, "", hash);
        }
    }

    try {
        await page.render();
    } catch (error) {
        pageContent.innerHTML = `<div class="page-error">${escapeHtml(humanizeError(error.message))}</div>`;
    }
}

navButtons.forEach((button) => {
    button.addEventListener("click", () => navigate(button.dataset.page));
});

if (mobileNavToggle) {
    mobileNavToggle.addEventListener("click", () => {
        setMobileNavOpen(!mobileNavIsOpen());
    });
}

document.addEventListener("click", (event) => {
    if (!mobileNavIsOpen()) {
        return;
    }

    if (navMenu.contains(event.target) || mobileNavToggle.contains(event.target)) {
        return;
    }

    setMobileNavOpen(false);
});

document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !mobileNavIsOpen()) {
        return;
    }

    setMobileNavOpen(false);

    if (mobileNavToggle) {
        mobileNavToggle.focus();
    }
});

window.addEventListener("resize", () => {
    if (window.innerWidth > 900 && mobileNavIsOpen()) {
        setMobileNavOpen(false);
    }
});

window.addEventListener("hashchange", () => {
    const pageName = window.location.hash.replace(/^#/, "");

    if (pages[pageName] && pageName !== currentPage) {
        navigate(pageName, false);
    }
});

let overviewResizeTimer = null;

window.addEventListener("resize", () => {
    if (state.page !== "overview") {
        return;
    }

    window.clearTimeout(overviewResizeTimer);
    overviewResizeTimer = window.setTimeout(() => {
        if (state.page === "overview" && state.overview.data) {
            renderOverviewChart();
        }
    }, 120);
});

document.addEventListener("click", (event) => {
    const copyButton = event.target.closest("[data-copy-link]");
    if (copyButton) {
        copyText(copyButton.dataset.copyLink);
    }
});

const initialPage = window.location.hash.replace(/^#/, "");
navigate(pages[initialPage] ? initialPage : "dishes");
