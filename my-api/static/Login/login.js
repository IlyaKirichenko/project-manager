const loginForm = document.getElementById("loginForm");
const registerForm = document.getElementById("registerForm");
const authHeader = document.getElementById("authHeader");
const errorBox = document.getElementById("errorMessage");
const successBox = document.getElementById("successMessage");
const regErrorBox = document.getElementById("regErrorMessage");

function showMessage(title, text) {
    const modal = document.getElementById("messageModal");
    const okBtn = document.getElementById("messageOk");

    document.getElementById("messageTitle").textContent = title;
    document.getElementById("messageText").textContent = text;
    modal.style.display = "flex";

    function close() {
        modal.style.display = "none";
        okBtn.removeEventListener("click", close);
    }

    okBtn.addEventListener("click", close);
}

document.getElementById("showRegisterBtn").addEventListener("click", function () {
    loginForm.style.display = "none";
    registerForm.style.display = "block";
    authHeader.textContent = "Регистрация в системе";
    document.title = "Регистрация";
    errorBox.textContent = "";
    successBox.textContent = "";
    regErrorBox.textContent = "";
});

document.getElementById("showLoginBtn").addEventListener("click", function () {
    registerForm.style.display = "none";
    loginForm.style.display = "block";
    authHeader.textContent = "Вход в систему управления проектами";
    document.title = "Вход в систему";
    regErrorBox.textContent = "";
});

loginForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const email = document.getElementById("email").value;
    const password = document.getElementById("password").value;

    successBox.textContent = "";

    const response = await fetch("/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: email, password: password })
    });

    if (response.ok) {
        errorBox.textContent = "";
        window.location.href = "/static/Projects/projects.html";
    } else {
        const data = await response.json();
        if (response.status === 403 || (data.error && data.error.toLowerCase().includes("заблокирован"))) {
            errorBox.textContent = "";
            showMessage("Доступ заблокирован", "Ваш аккаунт заблокирован администратором. Обратитесь к администратору системы.");
        } else {
            errorBox.textContent = data.error;
        }
    }
});

registerForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const userName = document.getElementById("regName").value.trim();
    const email = document.getElementById("regEmail").value.trim();
    const password = document.getElementById("regPassword").value;
    const confirmPassword = document.getElementById("regConfirmPassword").value;

    if (password !== confirmPassword) {
        regErrorBox.textContent = "Пароли не совпадают";
        return;
    }

    const response = await fetch("/user", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            user_name: userName,
            email: email,
            password: password
        })
    });

    if (response.ok) {
        regErrorBox.textContent = "";
        registerForm.reset();
        registerForm.style.display = "none";
        loginForm.style.display = "block";
        authHeader.textContent = "Вход в систему управления проектами";
        document.title = "Вход в систему";
        document.getElementById("email").value = email;
        document.getElementById("password").value = "";
        errorBox.textContent = "";
        successBox.textContent = "Аккаунт создан. Теперь войдите в систему.";
    } else {
        const data = await response.json();
        regErrorBox.textContent = data.error;
    }
});