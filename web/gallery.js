"use strict";

const DEFAULT_BRAND_NAME = "Tatiana al sabor";
const CART_STORAGE_KEY = "food-service-cart-v1";

const galleryGrid = document.querySelector("#gallery-grid");
const galleryStatus = document.querySelector("#gallery-status");
const galleryViewButtons = document.querySelectorAll("[data-gallery-view]");
const lightbox = document.querySelector("#gallery-lightbox");
const lightboxImage = document.querySelector("[data-lightbox-image]");
const lightboxCaption = document.querySelector("[data-lightbox-caption]");
const lightboxCounter = document.querySelector("[data-lightbox-counter]");
const lightboxClose = document.querySelector("[data-lightbox-close]");
const lightboxPrev = document.querySelector("[data-lightbox-prev]");
const lightboxNext = document.querySelector("[data-lightbox-next]");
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
    touchStartY: 0
};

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

function updateCartCounters() {
    let count = 0;

    try {
        const raw = localStorage.getItem(CART_STORAGE_KEY);
        const items = JSON.parse(raw || "[]");

        if (Array.isArray(items)) {
            count = items.reduce((total, item) => {
                const quantity = Number(item && item.quantity);
                return Number.isInteger(quantity) && quantity > 0 ? total + quantity : total;
            }, 0);
        }
    } catch (error) {
        // The gallery header still works if storage is unavailable.
    }

    document.querySelectorAll("[data-cart-count]").forEach((counter) => {
        counter.textContent = String(count);
    });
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
        open ? "Закрыть меню навигации" : "Открыть меню навигации"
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

async function loadBranding() {
    let brandName = DEFAULT_BRAND_NAME;
    let logoUrl = "";
    let showLogo = false;

    try {
        const response = await fetch("/api/settings", { cache: "no-store" });
        if (response.ok) {
            const data = await response.json();
            brandName = normalizeBrandName(data.brand_name);
            logoUrl = typeof data.logo_url === "string" ? data.logo_url : "";
            showLogo = data.show_logo === true && logoUrl !== "";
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
        brandLink.setAttribute("aria-label", `${brandName} — на главную`);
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
        empty.textContent = "Фотографии мероприятий скоро появятся здесь.";
        galleryGrid.after(empty);
        return;
    }

    galleryGrid.hidden = false;

    state.photos.forEach((photo, index) => {
        const description = String(photo.description || "").trim();
        const label = description || `Фотография мероприятия ${index + 1}`;

        const card = document.createElement("button");
        card.type = "button";
        card.className = "gallery-card";
        card.dataset.galleryIndex = String(index);
        card.setAttribute("aria-label", `Открыть: ${label}`);
        card.classList.toggle("has-caption", Boolean(description));

        const image = document.createElement("img");
        image.className = "gallery-card-image";
        image.src = photo.url;
        image.alt = label;
        image.loading = index < 4 ? "eager" : "lazy";
        image.decoding = "async";
        card.appendChild(image);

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
    galleryStatus.textContent = "Загружаем фотографии…";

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
        galleryStatus.textContent = "Не удалось загрузить галерею. Обновите страницу и попробуйте ещё раз.";
    }
}

function updateLightbox() {
    const photo = state.photos[state.index];
    if (!photo) {
        return;
    }

    const description = String(photo.description || "").trim();
    lightboxImage.src = photo.url;
    lightboxImage.alt = description || "Фотография мероприятия";
    lightboxCaption.textContent = description;
    lightboxCaption.hidden = description === "";
    lightboxCounter.textContent = `${state.index + 1} из ${state.photos.length}`;

    const multiple = state.photos.length > 1;
    lightboxPrev.hidden = !multiple;
    lightboxNext.hidden = !multiple;
}

function openLightbox(index) {
    if (!state.photos[index]) {
        return;
    }

    state.index = index;
    state.lastFocus = document.activeElement;
    updateLightbox();
    lightbox.hidden = false;
    document.body.classList.add("no-scroll");
    lightboxClose.focus();
}

function closeLightbox() {
    if (lightbox.hidden) {
        return;
    }

    lightbox.hidden = true;
    lightboxImage.removeAttribute("src");
    document.body.classList.remove("no-scroll");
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
    if (Number.isInteger(index)) {
        openLightbox(index);
    }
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
});

window.addEventListener("storage", (event) => {
    if (event.key === CART_STORAGE_KEY) {
        updateCartCounters();
    }
});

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
        if (event.key === "Escape" && isMobileNavOpen()) {
            event.preventDefault();
            closeMobileNav();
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

setGalleryView("grid");
updateCartCounters();
loadBranding();
loadGallery();
