"use strict";

// Early language bootstrap for the public pages. It relies on the existing
// lang-core.js shared state and only prevents the initial Russian markup from
// being painted for a Spanish visitor. Russian pages are shown immediately
// because the server-rendered HTML is already Russian.
(function (global) {
    const core = global.FoodServiceLang;
    if (!core) {
        return;
    }

    const language = core.current();
    core.applyDocument(language);

    let revealed = false;

    function reveal() {
        if (revealed) {
            return;
        }
        revealed = true;
        document.body.hidden = false;
        global.removeEventListener("error", reveal);
        document.removeEventListener("DOMContentLoaded", reveal);
    }

    // A tiny public API lets the page scripts remove the temporary hide as
    // soon as all static copy has been applied.
    global.FoodServiceLangBoot = { language, reveal };

    if (language !== "es" || !document.body) {
        return;
    }

    document.body.hidden = true;

    // A script error must never leave the page hidden. DOMContentLoaded is the
    // normal fallback because deferred page scripts run before it; the timer
    // only covers a script that fails to download or hangs.
    global.addEventListener("error", reveal);
    document.addEventListener("DOMContentLoaded", reveal);
    global.setTimeout(reveal, 1500);
})(window);
