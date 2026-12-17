const params = new URLSearchParams(window.location.search);
const projectId = params.get("id");
let ownerId = null;
let projectDeadline = "";
let currentUserId = null;
let isAdmin = false;
let isMember = false;
let projectUsers = [];
let editingTaskId = null;

if (!projectId) {
    window.location.href = "/static/Projects/projects.html";
}

async function loadUser() {
    const response = await fetch("/me");

    if (!response.ok) {
        window.location.href = "/";
        return false;
    }

    const user = await response.json();
    currentUserId = user.id_user;
    isAdmin = user.admin;
    document.getElementById("userName").textContent = user.user_name;

    if (isAdmin) {
        document.getElementById("adminLink").style.display = "";
    }
    return true;
}

const logoutBtn = document.getElementById("logoutBtn");
logoutBtn.addEventListener("click", async function () {
    if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
});

async function loadProjectTitle() {
    const url = isAdmin ? "/admin/projects" : "/project";
    const response = await fetch(url);

    if (!response.ok) {
        if (response.status === 401) {
            window.location.href = "/";
        } else {
            window.location.href = "/static/Projects/projects.html";
        }
        return false;
    }

    const projects = await response.json();
    let found = false;

    for (const p of projects) {
        if (p.id_project === Number(projectId)) {
            ownerId = p.id_owner;
            projectDeadline = p.deadline;
            document.getElementById("projectTitle").textContent = `${p.name_project} (Владелец: ${p.owner_name})`;
            document.title = p.name_project;
            found = true;
            break;
        }
    }

    if (!found) {
        window.location.href = "/static/Projects/projects.html";
        return false;
    }
    return true;
}

function renderUsersList(allTasks) {
    const isOwner = currentUserId === ownerId;
    const showWorkload = isOwner || isAdmin;
    const list = document.getElementById("projectUsersList");
    list.innerHTML = "";

    const workload = {};
    let minInWork = Infinity;

    if (showWorkload && allTasks) {
        for (const u of projectUsers) {
            workload[u.id_user] = { work: 0, done: 0 };
        }
        for (const t of allTasks) {
            if (!workload[t.id_user]) {
                workload[t.id_user] = { work: 0, done: 0 };
            }
            if (t.id_state === 1) workload[t.id_user].work++;
            if (t.id_state === 2) workload[t.id_user].done++;
        }
        for (const u of projectUsers) {
            if (workload[u.id_user].work < minInWork) {
                minInWork = workload[u.id_user].work;
            }
        }
    }

    for (const u of projectUsers) {
        const role = u.id_user === ownerId ? " (Владелец)" : "";
        const canRemove = isOwner && u.id_user !== ownerId;

        let workloadHtml = "";
        if (showWorkload && allTasks) {
            const stat = workload[u.id_user] || { work: 0, done: 0 };
            let statusBadge = "";
            if (stat.work === 0) {
                statusBadge = '<span class="badge badge-free">Свободен</span>';
            } else if (stat.work >= 3 && (stat.work > minInWork || stat.work >= 4)) {
                statusBadge = '<span class="badge badge-overloaded">Перегружен</span>';
            }
            workloadHtml = `<div class="user-workload">В работе: ${stat.work} | Выполнено: ${stat.done}${statusBadge}</div>`;
        }

        const item = document.createElement("div");
        item.className = "user-item";
        item.innerHTML = `
            <div>
                <div><strong>${u.user_name}${role}</strong></div>
                <div class="user-item-email">${u.email}</div>
                ${workloadHtml}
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
                    await loadProjectUsers();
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

async function loadProjectUsers() {
    const response = await fetch(`/project/${projectId}/users`);

    if (!response.ok) {
        if (response.status === 401) {
            window.location.href = "/";
        } else {
            window.location.href = "/static/Projects/projects.html";
        }
        return false;
    }

    const users = await response.json();
    projectUsers = users;

    const isOwner = currentUserId === ownerId;
    isMember = users.some(function (u) { return u.id_user === currentUserId; });
    const canCreateTask = isOwner || isMember;

    document.getElementById("createTaskWindow").style.display = canCreateTask ? "" : "none";
    document.getElementById("readOnlyNotice").style.display = (!canCreateTask && isAdmin) ? "block" : "none";

    const select = document.getElementById("taskUser");
    const label = document.querySelector('label[for="taskUser"]');
    select.style.display = isOwner ? "" : "none";
    label.style.display = isOwner ? "" : "none";

    document.getElementById("addUserForm").style.display = isOwner ? "" : "none";

    const filterUser = document.getElementById("filterUser");
    filterUser.style.display = (isOwner || isAdmin) ? "" : "none";

    select.innerHTML = "";
    const selectedFilterUser = filterUser.value;
    filterUser.innerHTML = '<option value="">Все исполнители</option>';

    for (const u of users) {
        const filterOpt = document.createElement("option");
        filterOpt.value = u.id_user;
        filterOpt.textContent = u.user_name;
        filterUser.append(filterOpt);

        if (isOwner || u.id_user === currentUserId) {
            const option = document.createElement("option");
            option.value = u.id_user;
            option.textContent = u.user_name;
            select.append(option);
        }
    }

    filterUser.value = selectedFilterUser;
    renderUsersList(null);
    return true;
}

async function loadTask() {
    const search = document.getElementById("filterSearch").value.trim();
    const state = document.getElementById("filterState").value;
    const user = document.getElementById("filterUser").value;
    const date = document.getElementById("filterDate").value;

    const query = new URLSearchParams();
    if (search) query.set("search", search);
    if (state) query.set("state", state);
    if (user) query.set("user", user);
    if (date) query.set("date", date);

    const qs = query.toString();
    const response = await fetch(`/project/${projectId}/tasks${qs ? `?${qs}` : ""}`);

    if (!response.ok) {
        if (response.status === 401) {
            window.location.href = "/";
        } else {
            window.location.href = "/static/Projects/projects.html";
        }
        return;
    }

    const tasks = await response.json();
    const isOwner = currentUserId === ownerId;

    if (isOwner || isAdmin) {
        let allTasks = tasks;
        if (qs) {
            const allRes = await fetch(`/project/${projectId}/tasks`);
            if (allRes.ok) {
                allTasks = await allRes.json();
            }
        }
        if (isOwner) {
            renderSummary(allTasks);
        } else {
            document.getElementById("projectSummary").style.display = "none";
        }
        renderUsersList(allTasks);
    }

    const col1 = document.getElementById("col-1");
    const col2 = document.getElementById("col-2");

    col1.innerHTML = "";
    col2.innerHTML = "";

    for (const t of tasks) {
        const canManage = isOwner || (isMember && t.id_user === currentUserId);
        const card = document.createElement("div");
        card.className = canManage ? "task-item" : "task-item readonly-card";
        card.draggable = canManage;

        if (canManage) {
            card.addEventListener("dragstart", function (event) {
                event.dataTransfer.setData("text/plain", t.id_task);
            });
        }

        card.innerHTML = `
            <div class="task-header">
                <span class="task-title">${t.name_task}</span>
                ${canManage ? `
                <div class="task-actions">
                    <button type="button" class="edit-btn">✎</button>
                    <button type="button" class="delete-btn">×</button>
                </div>` : ''}
            </div>
            <div class="task-description">${t.description}</div>
            <div class="task-meta">
                <span>Исполнитель: ${t.user_name}</span>
                <span>${t.date}</span>
            </div>
        `;

        if (canManage) {
            card.querySelector(".edit-btn").addEventListener("click", function () {
                openEditModal(t);
            });

            card.querySelector(".delete-btn").addEventListener("click", async function () {
                if (!await askConfirm(`Удалить задачу "${t.name_task}"?`)) return;
                const res = await fetch(`/tasks/${t.id_task}`, { method: "DELETE" });
                if (res.ok) {
                    loadTask();
                } else {
                    const data = await res.json();
                    await askConfirm(data.error);
                }
            });
        }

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
        if (!taskId) return;
        const newState = col.dataset.state;

        const response = await fetch(`/tasks/${taskId}`, {
            method: "PATCH",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id_state: Number(newState) })
        });

        if (response.ok) {
            loadTask();
        } else {
            const data = await response.json();
            await askConfirm(data.error);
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
        await loadProjectUsers();
        loadTask();
    } else {
        const data = await response.json();
        userError.textContent = data.error;
    }
});

function openEditModal(task) {
    editingTaskId = task.id_task;
    const isOwner = currentUserId === ownerId;

    document.getElementById("editTaskName").value = task.name_task;
    document.getElementById("editTaskDesc").value = task.description;
    document.getElementById("editTaskError").textContent = "";

    const select = document.getElementById("editTaskUser");
    const label = document.querySelector('label[for="editTaskUser"]');
    select.innerHTML = "";

    for (const u of projectUsers) {
        const option = document.createElement("option");
        option.value = u.id_user;
        option.textContent = u.user_name;
        select.append(option);
    }

    select.value = task.id_user;
    select.style.display = isOwner ? "" : "none";
    label.style.display = isOwner ? "" : "none";

    document.getElementById("editTaskModal").style.display = "flex";
}

document.getElementById("editCancel").addEventListener("click", function () {
    document.getElementById("editTaskModal").style.display = "none";
});

document.getElementById("editTaskForm").addEventListener("submit", async function (event) {
    event.preventDefault();

    const nameTask = document.getElementById("editTaskName").value;
    const descTask = document.getElementById("editTaskDesc").value;
    const taskUser = document.getElementById("editTaskUser").value;
    const editError = document.getElementById("editTaskError");

    const response = await fetch(`/tasks/${editingTaskId}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            name_task: nameTask,
            description: descTask,
            id_user: Number(taskUser)
        })
    });

    if (response.ok) {
        document.getElementById("editTaskModal").style.display = "none";
        loadTask();
    } else {
        const data = await response.json();
        editError.textContent = data.error;
    }
});

function renderSummary(tasks) {
    const box = document.getElementById("projectSummary");
    if (currentUserId !== ownerId) {
        box.style.display = "none";
        return;
    }
    box.style.display = "flex";

    let inWork = 0;
    let done = 0;
    let lastTask = null;

    for (const t of tasks) {
        if (t.id_state === 1) inWork++;
        if (t.id_state === 2) done++;
        if (!lastTask || t.id_task > lastTask.id_task) {
            lastTask = t;
        }
    }

    document.getElementById("sumTotal").textContent = tasks.length;
    document.getElementById("sumWork").textContent = inWork;
    document.getElementById("sumDone").textContent = done;
    document.getElementById("sumLast").textContent = lastTask ? `${lastTask.name_task} (${lastTask.date})` : "нет";

    const deadlineEl = document.getElementById("sumDeadline");
    deadlineEl.className = "";
    if (projectDeadline) {
        const parts = projectDeadline.split("-").map(Number);
        const dDate = new Date(parts[0], parts[1] - 1, parts[2]);
        const now = new Date();
        const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
        const diffDays = Math.round((dDate - today) / (1000 * 60 * 60 * 24));

        if (diffDays < 0 && inWork > 0) {
            deadlineEl.textContent = `${projectDeadline} (просрочен на ${Math.abs(diffDays)} дн.)`;
            deadlineEl.className = "deadline-overdue";
        } else if (diffDays === 0 && inWork > 0) {
            deadlineEl.textContent = `${projectDeadline} (сегодня)`;
        } else if (diffDays > 0) {
            deadlineEl.textContent = `${projectDeadline} (осталось ${diffDays} дн.)`;
        } else {
            deadlineEl.textContent = projectDeadline;
        }
    } else {
        deadlineEl.textContent = "—";
    }
}

document.getElementById("filterSearch").addEventListener("input", loadTask);
document.getElementById("filterState").addEventListener("change", loadTask);
document.getElementById("filterUser").addEventListener("change", loadTask);
document.getElementById("filterDate").addEventListener("change", loadTask);

document.getElementById("resetFiltersBtn").addEventListener("click", function () {
    document.getElementById("filterSearch").value = "";
    document.getElementById("filterState").value = "";
    document.getElementById("filterUser").value = "";
    document.getElementById("filterDate").value = "";
    loadTask();
});

async function init() {
    const userOk = await loadUser();
    if (!userOk) return;
    const titleOk = await loadProjectTitle();
    if (!titleOk) return;
    const usersOk = await loadProjectUsers();
    if (!usersOk) return;
    loadTask();
}

init();