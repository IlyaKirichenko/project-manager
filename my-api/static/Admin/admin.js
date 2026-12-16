let currentUserId = null;
let editingUserId = null;
let editingProjectId = null;

async function loadUser() {
    const response = await fetch("/me");

    if (!response.ok) {
        window.location.href = "/";
        return false;
    }

    const user = await response.json();

    if (!user.admin) {
        window.location.href = "/static/Projects/projects.html";
        return false;
    }

    currentUserId = user.id_user;
    document.getElementById("userName").textContent = user.user_name;
    return true;
}

async function loadUsers() {
    const usersError = document.getElementById("usersError");
    const response = await fetch("/admin/users");

    if (!response.ok) {
        if (response.status === 401) {
            window.location.href = "/";
            return;
        }
        if (response.status === 403) {
            window.location.href = "/static/Projects/projects.html";
            return;
        }
        const data = await response.json();
        usersError.textContent = data.error;
        return;
    }

    usersError.textContent = "";
    const users = await response.json();
    const list = document.getElementById("usersList");
    list.innerHTML = "";

    if (users.length === 0) {
        list.textContent = "Пользователей нет";
        return;
    }

    for (const u of users) {
        const isSelf = u.id_user === currentUserId;
        const card = document.createElement("div");
        card.className = "user-card";

        card.innerHTML = `
            <div>
                <div class="user-name">
                    ${u.user_name}
                    ${u.admin ? '<span class="badge badge-admin">Админ</span>' : ''}
                    ${u.is_blocked ? '<span class="badge badge-blocked">Заблокирован</span>' : ''}
                    ${isSelf ? '<span class="badge">Вы</span>' : ''}
                </div>
                <div class="user-email">${u.email} (ID: ${u.id_user})</div>
            </div>
            <div class="user-actions">
                <button type="button" class="edit-user-btn">✎</button>
                ${!isSelf ? `
                <button type="button" class="role-btn">${u.admin ? "Снять админа" : "Сделать админом"}</button>
                <button type="button" class="block-btn">${u.is_blocked ? "Разблокировать" : "Заблокировать"}</button>
                <button type="button" class="delete-btn">×</button>
                ` : ''}
            </div>
        `;

        card.querySelector(".edit-user-btn").addEventListener("click", function () {
            openEditUserModal(u);
        });

        if (!isSelf) {
            card.querySelector(".role-btn").addEventListener("click", async function () {
                const actionText = u.admin
                    ? `Снять права администратора с "${u.user_name}"?`
                    : `Выдать права администратора "${u.user_name}"?`;
                if (!await askConfirm(actionText)) return;

                const res = await fetch(`/admin/users/${u.id_user}/role`, {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ admin: !u.admin })
                });

                if (res.ok) {
                    loadUsers();
                } else {
                    const data = await res.json();
                    usersError.textContent = data.error;
                }
            });

            card.querySelector(".block-btn").addEventListener("click", async function () {
                const actionText = u.is_blocked
                    ? `Разблокировать пользователя "${u.user_name}"?`
                    : `Заблокировать пользователя "${u.user_name}"?`;
                if (!await askConfirm(actionText)) return;

                const res = await fetch(`/admin/users/${u.id_user}/block`, {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ is_blocked: !u.is_blocked })
                });

                if (res.ok) {
                    loadUsers();
                } else {
                    const data = await res.json();
                    usersError.textContent = data.error;
                }
            });

            card.querySelector(".delete-btn").addEventListener("click", async function () {
                if (!await askConfirm(`Удалить пользователя "${u.user_name}" и все его проекты?`)) return;

                const res = await fetch(`/admin/users/${u.id_user}`, {
                    method: "DELETE"
                });

                if (res.ok) {
                    loadUsers();
                    loadAllProjects();
                } else {
                    const data = await res.json();
                    usersError.textContent = data.error;
                }
            });
        }

        list.append(card);
    }
}

async function loadAllProjects() {
    const response = await fetch("/admin/projects");
    const list = document.getElementById("allProjectsList");

    if (!response.ok) {
        list.textContent = "Не удалось загрузить проекты";
        return;
    }

    const projects = await response.json();
    list.innerHTML = "";

    if (projects.length === 0) {
        list.textContent = "Проектов в системе нет";
        return;
    }

    for (const p of projects) {
        const card = document.createElement("div");
        card.className = "project-item";

        card.innerHTML = `
            <div class="project-header">
                <span class="project-title">${p.name_project}</span>
                <div class="project-actions">
                    <button type="button" class="edit-project-btn">✎</button>
                    <button type="button" class="delete-project-btn">×</button>
                </div>
            </div>
            <div>${p.description_project}</div>
            <div class="project-meta">Владелец: ${p.owner_name}</div>
            <div class="project-meta">Срок: ${p.deadline}</div>
            <a class="project-link" href="/static/Task/task.html?id=${p.id_project}">Открыть задачи</a>
        `;

        card.querySelector(".edit-project-btn").addEventListener("click", function () {
            openEditProjectModal(p);
        });

        card.querySelector(".delete-project-btn").addEventListener("click", async function () {
            if (!await askConfirm(`Удалить проект "${p.name_project}"?`)) return;

            const res = await fetch(`/project/${p.id_project}`, {
                method: "DELETE"
            });

            if (res.ok) {
                loadAllProjects();
            } else {
                const data = await res.json();
                await askConfirm(data.error);
            }
        });

        list.append(card);
    }
}

function openEditUserModal(user) {
    editingUserId = user.id_user;
    document.getElementById("editUserName").value = user.user_name;
    document.getElementById("editUserEmail").value = user.email;
    document.getElementById("editUserPassword").value = "";
    document.getElementById("editUserError").textContent = "";
    document.getElementById("editUserModal").style.display = "flex";
}

document.getElementById("editUserCancel").addEventListener("click", function () {
    document.getElementById("editUserModal").style.display = "none";
});

document.getElementById("editUserForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const userName = document.getElementById("editUserName").value;
    const email = document.getElementById("editUserEmail").value;
    const password = document.getElementById("editUserPassword").value;
    const editError = document.getElementById("editUserError");

    const response = await fetch(`/admin/users/${editingUserId}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            user_name: userName,
            email: email,
            password: password
        })
    });

    if (response.ok) {
        document.getElementById("editUserModal").style.display = "none";
        if (editingUserId === currentUserId) {
            await loadUser();
        }
        loadUsers();
        loadAllProjects();
    } else {
        const data = await response.json();
        editError.textContent = data.error;
    }
});

function openEditProjectModal(project) {
    editingProjectId = project.id_project;
    document.getElementById("editProjectName").value = project.name_project;
    document.getElementById("editProjectDesc").value = project.description_project;
    document.getElementById("editProjectDeadline").value = project.deadline;
    document.getElementById("editProjectError").textContent = "";
    document.getElementById("editProjectModal").style.display = "flex";
}

document.getElementById("editProjectCancel").addEventListener("click", function () {
    document.getElementById("editProjectModal").style.display = "none";
});

document.getElementById("editProjectForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const nameProject = document.getElementById("editProjectName").value;
    const descProject = document.getElementById("editProjectDesc").value;
    const deadline = document.getElementById("editProjectDeadline").value;
    const editError = document.getElementById("editProjectError");

    const response = await fetch(`/project/${editingProjectId}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            name_project: nameProject,
            description_project: descProject,
            deadline: deadline
        })
    });

    if (response.ok) {
        document.getElementById("editProjectModal").style.display = "none";
        loadAllProjects();
    } else {
        const data = await response.json();
        editError.textContent = data.error;
    }
});

const createUserForm = document.getElementById("createUserForm");
createUserForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const userName = document.getElementById("newUserName").value;
    const email = document.getElementById("newUserEmail").value;
    const password = document.getElementById("newUserPassword").value;
    const isAdmin = document.getElementById("newUserAdmin").checked;
    const createError = document.getElementById("createUserError");

    const response = await fetch("/admin/users", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            user_name: userName,
            email: email,
            password: password,
            admin: isAdmin
        })
    });

    if (response.ok) {
        createError.textContent = "";
        createUserForm.reset();
        loadUsers();
    } else {
        const data = await response.json();
        createError.textContent = data.error;
    }
});

document.getElementById("logoutBtn").addEventListener("click", async function () {
    if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
});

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

async function init() {
    const ok = await loadUser();
    if (!ok) return;
    loadUsers();
    loadAllProjects();
}

init();