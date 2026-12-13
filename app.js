document.addEventListener("DOMContentLoaded", () => {
    const appMain = document.getElementById("app-main");
    const authGate = document.getElementById("auth-gate");

    const form = document.getElementById("shortener-form");
    const longUrlInput = document.getElementById("long-url");
    const customAliasInput = document.getElementById("custom-alias");
    const expirySelect = document.getElementById("expiry-time");
    const submitBtn = document.getElementById("submit-btn");

    const resultSection = document.getElementById("result-section");
    const shortenedUrlLink = document.getElementById("shortened-url-text");
    const originalPreviewLink = document.getElementById("original-preview-text");
    const copyBtn = document.getElementById("copy-btn");
    const qrCanvas = document.getElementById("qr-code-canvas");

    const tableBody = document.getElementById("links-table-body");
    const linkCountBadge = document.getElementById("link-count");
    const clearAllBtn = document.getElementById("clear-all-btn");

    // Auth elements
    const userActions = document.getElementById("auth-user-actions");
    const currentUsernameEl = document.getElementById("current-username");
    const logoutBtn = document.getElementById("logout-btn");

    const tabLogin = document.getElementById("tab-login");
    const tabSignup = document.getElementById("tab-signup");
    const authModalTitle = document.getElementById("auth-modal-title");
    const authModalSubtitle = document.getElementById("auth-modal-subtitle");
    const authForm = document.getElementById("auth-form");
    const authUsernameInput = document.getElementById("auth-username");
    const authPasswordInput = document.getElementById("auth-password");
    const authSubmitBtn = document.getElementById("auth-submit-btn");

    let currentUser = null;
    let authMode = "login"; // "login" | "signup"
    let toastTimer = null;

    function showToast(message, type = "success") {
        let container = document.getElementById("toast-container");
        if (!container) {
            container = document.createElement("div");
            container.id = "toast-container";
            document.body.appendChild(container);
        }

        const toast = document.createElement("div");
        toast.className = `toast ${type === "error" ? "toast-error" : "toast-success"}`;
        toast.innerHTML = '<span class="toast-icon"></span><span class="toast-message"></span>';
        toast.querySelector(".toast-icon").textContent = type === "error" ? "!" : "✓";
        toast.querySelector(".toast-message").textContent = message;
        container.appendChild(toast);

        requestAnimationFrame(() => {
            toast.classList.add("show");
        });

        clearTimeout(toastTimer);
        toastTimer = setTimeout(() => {
            toast.classList.remove("show");
            toast.classList.add("hide");
            setTimeout(() => toast.remove(), 300);
        }, 3000);
    }

    function setAuthMode(mode) {
        authMode = mode;
        const isLogin = mode === "login";
        tabLogin.classList.toggle("active", isLogin);
        tabSignup.classList.toggle("active", !isLogin);
        tabLogin.setAttribute("aria-selected", String(isLogin));
        tabSignup.setAttribute("aria-selected", String(!isLogin));

        authModalTitle.textContent = isLogin ? "Welcome back" : "Create your account";
        authModalSubtitle.textContent = isLogin
            ? "Log in to shorten URLs and manage your links."
            : "Sign up to start shortening and managing your links.";
        authPasswordInput.autocomplete = isLogin ? "current-password" : "new-password";
        authSubmitBtn.textContent = isLogin ? "Log in" : "Sign up";
    }

    function updateAuthUI() {
        if (currentUser) {
            authGate.classList.add("hidden");
            appMain.classList.remove("hidden");
            userActions.classList.remove("hidden");
            currentUsernameEl.textContent = `@${currentUser.username}`;
        } else {
            appMain.classList.add("hidden");
            userActions.classList.add("hidden");
            authGate.classList.remove("hidden");
            resultSection.classList.add("hidden");
            authForm.reset();
            setAuthMode("login");
        }
    }

    function renderQRCode(value) {
        if (typeof QRious === "undefined" || !qrCanvas) return;
        new QRious({
            element: qrCanvas,
            value,
            size: 140,
            level: "M",
        });
    }

    function showResult(link) {
        shortenedUrlLink.href = link.short_url;
        shortenedUrlLink.textContent = link.short_url;
        originalPreviewLink.href = link.long_url;
        originalPreviewLink.textContent = link.long_url;
        resultSection.classList.remove("hidden");
        renderQRCode(link.short_url);
    }

    function formatDate(isoString) {
        const d = new Date(isoString);
        if (Number.isNaN(d.getTime())) return "-";
        return d.toLocaleDateString(undefined, {
            month: "short",
            day: "numeric",
            year: "numeric",
        });
    }

    function isExpired(expiresAt) {
        if (!expiresAt) return false;
        return new Date(expiresAt).getTime() <= Date.now();
    }

    function renderEmptyState() {
        tableBody.innerHTML = "";
        const tr = document.createElement("tr");
        tr.className = "empty-state-row";
        tr.innerHTML = `
            <td colspan="5">
                <div class="empty-state">
                    <svg viewBox="0 0 24 24" width="48" height="48" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path>
                        <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path>
                    </svg>
                    <p>No shortened URLs yet</p>
                    <span>Your shortened links will appear here.</span>
                </div>
            </td>
        `;
        tableBody.appendChild(tr);
    }

    function renderLinks(links) {
        const count = links.length;
        linkCountBadge.textContent = `${count} ${count === 1 ? "Link" : "Links"}`;

        if (count === 0) {
            renderEmptyState();
            return;
        }

        tableBody.innerHTML = "";
        for (const link of links) {
            const tr = document.createElement("tr");

            const shortTd = document.createElement("td");
            const shortA = document.createElement("a");
            shortA.className = "table-short-url";
            shortA.href = link.short_url;
            shortA.target = "_blank";
            shortA.rel = "noopener noreferrer";
            shortA.textContent = link.short_url;
            shortTd.appendChild(shortA);

            const longTd = document.createElement("td");
            const longWrap = document.createElement("span");
            longWrap.className = "table-original-url";
            const longA = document.createElement("a");
            longA.href = link.long_url;
            longA.target = "_blank";
            longA.rel = "noopener noreferrer";
            longA.title = link.long_url;
            longA.textContent = link.long_url;
            longWrap.appendChild(longA);
            longTd.appendChild(longWrap);

            const createdTd = document.createElement("td");
            createdTd.className = "table-date";
            createdTd.textContent = formatDate(link.created_at);

            const statusTd = document.createElement("td");
            const statusBadge = document.createElement("span");
            const expired = isExpired(link.expires_at);
            statusBadge.className = `badge ${expired ? "badge-expired" : "badge-active"}`;
            statusBadge.textContent = expired
                ? "Expired"
                : link.expires_at
                    ? `Expires ${formatDate(link.expires_at)}`
                    : "Active";
            statusTd.appendChild(statusBadge);

            const actionTd = document.createElement("td");
            const deleteBtn = document.createElement("button");
            deleteBtn.type = "button";
            deleteBtn.className = "btn-delete-row";
            deleteBtn.title = "Delete link";
            deleteBtn.setAttribute("aria-label", `Delete ${link.short_code}`);
            deleteBtn.textContent = "Delete";
            deleteBtn.addEventListener("click", () => deleteLink(link.short_code));
            actionTd.appendChild(deleteBtn);

            tr.append(shortTd, longTd, createdTd, statusTd, actionTd);
            tableBody.appendChild(tr);
        }
    }

    async function loadSession() {
        try {
            const res = await fetch("/api/auth/me");
            currentUser = res.ok ? await res.json() : null;
        } catch {
            currentUser = null;
        }
        updateAuthUI();
    }

    async function loadLinks() {
        if (!currentUser) return;
        try {
            const res = await fetch("/api/urls");
            if (res.status === 401) {
                currentUser = null;
                updateAuthUI();
                return;
            }
            if (!res.ok) throw new Error("Failed to fetch links");
            const links = await res.json();
            renderLinks(Array.isArray(links) ? links : []);
        } catch {
            showToast("Could not load saved links", "error");
        }
    }

    async function deleteLink(code) {
        try {
            const res = await fetch(`/api/urls/${encodeURIComponent(code)}`, {
                method: "DELETE",
            });
            if (!res.ok) {
                const body = await res.json().catch(() => ({}));
                throw new Error(body.error || "Failed to delete link");
            }
            showToast("Link deleted");
            await loadLinks();
        } catch (err) {
            showToast(err.message, "error");
        }
    }

    // Auth listeners
    tabLogin.addEventListener("click", () => setAuthMode("login"));
    tabSignup.addEventListener("click", () => setAuthMode("signup"));

    authForm.addEventListener("submit", async (e) => {
        e.preventDefault();
        authSubmitBtn.disabled = true;

        const endpoint = authMode === "login" ? "/api/auth/login" : "/api/auth/signup";
        try {
            const res = await fetch(endpoint, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    username: authUsernameInput.value.trim(),
                    password: authPasswordInput.value,
                }),
            });

            const data = await res.json().catch(() => ({}));
            if (!res.ok) {
                throw new Error(data.error || "Authentication failed");
            }

            currentUser = data;
            updateAuthUI();
            showToast(authMode === "login" ? `Logged in as @${data.username}` : `Welcome, @${data.username}!`);
            await loadLinks();
        } catch (err) {
            showToast(err.message, "error");
        } finally {
            authSubmitBtn.disabled = false;
        }
    });

    logoutBtn.addEventListener("click", async () => {
        try {
            await fetch("/api/auth/logout", { method: "POST" });
            currentUser = null;
            updateAuthUI();
            showToast("Logged out");
        } catch {
            showToast("Logout failed", "error");
        }
    });

    // Shortener listeners
    form.addEventListener("submit", async (e) => {
        e.preventDefault();
        submitBtn.disabled = true;

        try {
            const res = await fetch("/api/shorten", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    url: longUrlInput.value.trim(),
                    custom_alias: customAliasInput.value.trim(),
                    expiry: expirySelect.value,
                }),
            });

            const data = await res.json().catch(() => ({}));
            if (res.status === 401) {
                currentUser = null;
                updateAuthUI();
                throw new Error(data.error || "Please log in first");
            }
            if (!res.ok) {
                throw new Error(data.error || "Failed to shorten URL");
            }

            showResult(data);
            form.reset();
            expirySelect.value = "never";
            showToast("Short link created!");
            await loadLinks();
        } catch (err) {
            showToast(err.message, "error");
        } finally {
            submitBtn.disabled = false;
        }
    });

    copyBtn.addEventListener("click", async () => {
        const text = shortenedUrlLink.textContent;
        if (!text) return;
        try {
            await navigator.clipboard.writeText(text);
            copyBtn.classList.add("copied");
            setTimeout(() => copyBtn.classList.remove("copied"), 1800);
        } catch {
            showToast("Copy failed", "error");
        }
    });

    clearAllBtn.addEventListener("click", async () => {
        try {
            const res = await fetch("/api/urls", { method: "DELETE" });
            if (!res.ok) {
                const body = await res.json().catch(() => ({}));
                throw new Error(body.error || "Failed to clear links");
            }
            resultSection.classList.add("hidden");
            showToast("All links cleared");
            await loadLinks();
        } catch (err) {
            showToast(err.message, "error");
        }
    });

    (async () => {
        await loadSession();
        if (currentUser) {
            await loadLinks();
        }
    })();
});
