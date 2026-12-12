const params = new URLSearchParams(window.location.search);
const projectId = params.get("id");
let ownerId = null;
let currentUserId = null;

if (!projectId) {
    window.location.href = "/static/Projects/projects.html";
}

async function loadUser() {
    const response = await fetch("/me");

    if (!response.ok) {
        window.location.href = "/";
        return;
    }

    const user = await response.json();
    currentUserId = user.id_user;
    document.getElementById("userName").textContent = user.user_name;
}

const logoutBtn = document.getElementById("logoutBtn");
logoutBtn.addEventListener("click", async function () {
    if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
});

async function loadProjectUsers() {
    const response = await fetch(`/project/${projectId}/users`);

    if (!response.ok) {
        return;
    }

    const users = await response.json();
    const isOwner = currentUserId === ownerId;
    const select = document.getElementById("taskUser");
    const label = document.querySelector('label[for="taskUser"]');
    const list = document.getElementById("projectUsersList");

    select.style.display = isOwner ? "" : "none";
    label.style.display = isOwner ? "" : "none";

    select.innerHTML = "";
    list.innerHTML = "";

    for (const u of users) {
       if (currentUserId === ownerId || u.id_user === currentUserId) {
            const option = document.createElement("option");
            option.value = u.id_user;
            option.textContent = u.user_name;
            select.append(option);
        }

        const role = u.id_user === ownerId ? " (Владелец)" : "";
        const canRemove = isOwner && u.id_user !== ownerId;

        const item = document.createElement("div");
        item.className = "user-item";
        item.innerHTML = `
            <div>
                <div><strong>${u.user_name}${role}</strong></div>
                <div class="user-item-email">${u.email}</div>
            </div>
            ${canRemove ? '<button type="button" class="delete-btn">×</button>' : ''}
        `;

        if (canRemove) {
            const delBtn = item.querySelector(".delete-btn");
            delBtn.addEventListener("click", async function () {
                if (!await askConfirm(`Удалить участника "${u.user_name}"?`)) return;

                const res = await fetch(`/project/${projectId}/users/${u.id_user}`, {
                    method: "DELETE"
                });

                if (res.ok) {
                    loadProjectUsers();
                    loadTask();
                } else {
                    const data = await res.json();
                    await askConfirm(data.error);
                }
            });
        }

        list.append(item);
    }
}

async function loadTask() {
    const response = await fetch(`/project/${projectId}/tasks`);

    if (!response.ok) {
        window.location.href = "/";
        return;
    }

    const tasks = await response.json();

    const col1 = document.getElementById("col-1");
    const col2 = document.getElementById("col-2");

    col1.innerHTML = "";
    col2.innerHTML = "";

    for (const t of tasks) {
        const card = document.createElement("div");
        card.className = "task-item";
        card.draggable = true;

        card.addEventListener("dragstart", function (event) {
            event.dataTransfer.setData("text/plain", t.id_task);
        });

        card.innerHTML = `
            <div class="task-header">
                <span class="task-title">${t.name_task}</span>
                <button type="button" class="delete-btn">×</button>
            </div>
            <div class="task-description">${t.description}</div>
            <div class="task-meta">
            <span>Исполнитель: ${t.user_name}</span>
            <span>${t.date}</span>
            </div>
        `;

        const delBtn = card.querySelector(".delete-btn");

        delBtn.addEventListener("click", async function () {
        if (!await askConfirm(`Удалить задачу "${t.name_task}"?`)) return;
        const response = await fetch(`/tasks/${t.id_task}`, { method: "DELETE" });
        if (response.ok) {
            loadTask();
        }
    });

        const targetCol = document.getElementById(`col-${t.id_state}`);
        if (targetCol) {
            targetCol.append(card);
        }
    }
}

const cols = document.querySelectorAll(".kanban-col");

for (const col of cols) {
    col.addEventListener("dragover", function (event) {
        event.preventDefault();
    });

    col.addEventListener("drop", async function (event) {
        event.preventDefault();

        const taskId = event.dataTransfer.getData("text/plain");
        const newState = col.dataset.state;

        const response = await fetch(`/tasks/${taskId}`, {
            method: "PATCH",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id_state: Number(newState) })
        });

        if (response.ok) {
            loadTask();
        }
    });
}

const form = document.getElementById("createTaskForm");
form.addEventListener("submit", async function (event) {
    event.preventDefault();

    const nameTask = document.getElementById("nameTask").value;
    const descTask = document.getElementById("descTask").value;
    const taskUser = document.getElementById("taskUser").value;
    const taskState = document.getElementById("taskState").value;

    const response = await fetch("/tasks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            id_project: Number(projectId),
            id_user: Number(taskUser),
            name_task: nameTask,
            id_state: Number(taskState),
            description: descTask
        })
    });

    const taskError = document.getElementById("taskError");

    if (response.ok) {
        taskError.textContent = "";
        form.reset();
        loadTask();
    } else {
        const data = await response.json();
        taskError.textContent = data.error;
    }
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

const addUserForm = document.getElementById("addUserForm");
addUserForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const email = document.getElementById("userEmail").value;
    const userError = document.getElementById("userError");

    const response = await fetch(`/project/${projectId}/users`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: email })
    });

    if (response.ok) {
        userError.textContent = "";
        addUserForm.reset();
        loadProjectUsers();
    } else {
        const data = await response.json();
        userError.textContent = data.error;
    }
});

async function loadProjectTitle() {
    const response = await fetch("/project");

    if (!response.ok) {
        return;
    }

    const projects = await response.json();

    for (const p of projects) {
        if (p.id_project === Number(projectId)) {
            ownerId = p.id_owner;
            document.getElementById("projectTitle").textContent = `${p.name_project} (Владелец: ${p.owner_name})`;
            document.title = p.name_project;
            break;
        }
    }
}

async function init(){
    await loadProjectTitle();
    await loadUser();
    loadProjectUsers();
    loadTask();
}
init();