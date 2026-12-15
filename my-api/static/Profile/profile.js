async function loadProfile() {
    const response = await fetch("/me");
    if (!response.ok) {
        window.location.href = "/";
        return;
    }

    const user = await response.json();
    document.getElementById("userName").textContent = user.user_name;
    document.getElementById("userRole").textContent = user.admin ? "Администратор" : "Пользователь";
    document.getElementById("profileName").value = user.user_name;
    document.getElementById("profileEmail").value = user.email;
}

document.getElementById("profileForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const userName = document.getElementById("profileName").value;
    const email = document.getElementById("profileEmail").value;
    const msg = document.getElementById("profileMsg");

    const response = await fetch("/me", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ 
            user_name: userName, 
            email: email })
    });

    const data = await response.json();
    if (response.ok) {
        msg.className = "msg success";
        msg.textContent = data.message;
        document.getElementById("userName").textContent = userName;
    } else {
        msg.className = "msg error";
        msg.textContent = data.error;
    }
});

document.getElementById("passwordForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const oldPassword = document.getElementById("oldPassword").value;
    const newPassword = document.getElementById("newPassword").value;
    const confirmPassword = document.getElementById("confirmPassword").value;
    const msg = document.getElementById("passwordMsg");

    if (newPassword !== confirmPassword) {
        msg.className = "msg error";
        msg.textContent = "Новые пароли не совпадают";
        return;
    }

    const response = await fetch("/me/password", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            old_password: oldPassword,
            new_password: newPassword
        })
    });

    const data = await response.json();
    if (response.ok) {
        msg.className = "msg success";
        msg.textContent = data.message;
        document.getElementById("passwordForm").reset();
    } else {
        msg.className = "msg error";
        msg.textContent = data.error;
    }
});

function showMessage(text) {
    return new Promise(function (resolve) {
        const modal = document.getElementById("messageModal");
        const okBtn = document.getElementById("messageOk");

        document.getElementById("messageText").textContent = text;
        modal.style.display = "flex";

        function close() {
            modal.style.display = "none";
            okBtn.removeEventListener("click", close);
            resolve();
        }

        okBtn.addEventListener("click", close);
    });
}

function askConfirm(text) {
    return new Promise(function (resolve) {
        const modal = document.getElementById("confirmModal");
        const yesBtn = document.getElementById("confirmYes");
        const noBtn = document.getElementById("confirmNo");

        document.getElementById("confirmText").textContent = text;
        modal.style.display = "flex";

        function close(result) {
            modal.style.display = "none";
            yesBtn.removeEventListener("click", onYes);
            noBtn.removeEventListener("click", onNo);
            resolve(result);
        }

        function onYes() { close(true); }
        function onNo() { close(false); }

        yesBtn.addEventListener("click", onYes);
        noBtn.addEventListener("click", onNo);
    });
}

document.getElementById("logoutBtn").addEventListener("click", async function () {
    if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
});

document.getElementById("openPasswordModalBtn").addEventListener("click", function () {
    document.getElementById("passwordForm").reset();
    document.getElementById("passwordMsg").textContent = "";
    document.getElementById("passwordModal").style.display = "flex";
});

document.getElementById("passwordCancel").addEventListener("click", function () {
    document.getElementById("passwordModal").style.display = "none";
});

document.getElementById("passwordForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const oldPassword = document.getElementById("oldPassword").value;
    const newPassword = document.getElementById("newPassword").value;
    const confirmPassword = document.getElementById("confirmPassword").value;
    const msg = document.getElementById("passwordMsg");

    if (newPassword !== confirmPassword) {
        msg.className = "msg error";
        msg.textContent = "Новые пароли не совпадают";
        return;
    }

    const response = await fetch("/me/password", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            old_password: oldPassword,
            new_password: newPassword
        })
    });

    const data = await response.json();
    if (response.ok) {
        document.getElementById("passwordModal").style.display = "none";
        document.getElementById("passwordForm").reset();
        await showMessage(data.message);
    } else {
        msg.className = "msg error";
        msg.textContent = data.error;
    }
});

loadProfile();