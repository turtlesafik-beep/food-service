"use strict";

// A deliberately small service worker: it keeps public pages usable when the
// network is unavailable but never caches API responses, admin pages, order
// pages or user-uploaded media. Static files stay network-first, so a new
// deployment is picked up as soon as it is online.
const CACHE_NAME = "food-service-pwa-v1";
const OFFLINE_PAGES = new Set(["/", "/gallery", "/coverage"]);
const CORE_ASSETS = [
    "/",
    "/manifest.webmanifest",
    "/favicon.ico",
    "/icon-192.png",
    "/icon-512.png",
    "/icon-maskable-192.png",
    "/icon-maskable-512.png"
];

self.addEventListener("install", (event) => {
    event.waitUntil(async function () {
        const cache = await caches.open(CACHE_NAME);
        await Promise.allSettled(CORE_ASSETS.map((url) => cache.add(url)));
        await self.skipWaiting();
    }());
});

self.addEventListener("activate", (event) => {
    event.waitUntil(async function () {
        const names = await caches.keys();
        await Promise.all(
            names
                .filter((name) => name !== CACHE_NAME)
                .map((name) => caches.delete(name))
        );
        await self.clients.claim();
    }());
});

function shouldHandle(request) {
    if (request.method !== "GET") {
        return false;
    }

    const url = new URL(request.url);
    if (url.origin !== self.location.origin) {
        return false;
    }

    return !(
        url.pathname.startsWith("/api/") ||
        url.pathname.startsWith("/media/") ||
        url.pathname.startsWith("/admin") ||
        url.pathname === "/health"
    );
}

async function networkFirst(request, store) {
    const cache = await caches.open(CACHE_NAME);

    try {
        const response = await fetch(request);
        if (store && response.ok) {
            cache.put(request, response.clone()).catch(() => {
                // A response that cannot be stored is still returned normally.
            });
        }
        return response;
    } catch (error) {
        const cached = await cache.match(request);
        if (cached) {
            return cached;
        }

        if (request.mode === "navigate") {
            const url = new URL(request.url);
            if (OFFLINE_PAGES.has(url.pathname)) {
                const page = await cache.match(url.pathname);
                if (page) {
                    return page;
                }
            }
        }

        return Response.error();
    }
}

self.addEventListener("fetch", (event) => {
    const request = event.request;
    if (!shouldHandle(request)) {
        return;
    }

    if (request.mode === "navigate") {
        const url = new URL(request.url);
        event.respondWith(networkFirst(request, OFFLINE_PAGES.has(url.pathname)));
        return;
    }

    // User-uploaded media and icons under /media/ are already excluded. Other
    // static files are cached after a successful online visit for offline use.
    event.respondWith(networkFirst(request, true));
});
