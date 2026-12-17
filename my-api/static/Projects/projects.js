let currentUserId = null;
let editingProjectId = null;

function getTodayStr() {
    const now = new Date();
    const y = now.getFullYear();
    const m = String(now.getMonth() + 1).padStart(2, "0");
    const d = String(now.getDate()).padStart(2, "0");
    return `${y}-${m}-${d}`;
}

async function loadProjects() {
    const response = await fetch("/project");

    if (!response.ok) {
        window.location.href = "/";
        return;
    }

    const projects = await response.json();

    const list = document.getElementById("projectsList");
    list.innerHTML = "";
    if (projects.length === 0) {
        list.textContent = "Проектов нет";
        return;
    }

    for (const p of projects) {
        const isOwner = p.id_owner === currentUserId;
        const card = document.createElement("div");
        card.className = "project-item";

        card.innerHTML = `
            <div class="project-header">
                <span class="project-title">${p.name_project}</span>
                ${isOwner ? `
                <div class="project-actions">
                    <button type="button" class="edit-btn">✎</button>
                    <button type="button" class="delete-btn">×</button>
                </div>` : ''}
            </div>
            <div>${p.description_project}</div>
            <div class="project-meta">Владелец: ${p.owner_name}</div>
            <div class="project-meta">Срок: ${p.deadline}</div>
            <a class="project-link" href="/static/Task/task.html?id=${p.id_project}">Открыть задачи</a>
        `;

        if (isOwner) {
            card.querySelector(".edit-btn").addEventListener("click", function () {
                openEditProjectModal(p);
            });

            const delBtn = card.querySelector(".delete-btn");
            delBtn.addEventListener("click", async function () {
                if (!await askConfirm(`Удалить проект "${p.name_project}"?`)) return;

                const response = await fetch(`/project/${p.id_project}`, {
                    method: "DELETE"
                });

                if (response.ok) {
                    loadProjects();
                } else {
                    const data = await response.json();
                    await askConfirm(data.error);
                }
            });
        }

        list.append(card);
    }
}

async function loadUser() {
    const response = await fetch("/me");

    if (!response.ok) {
        window.location.href = "/";
        return;
    }

    const user = await response.json();
    currentUserId = user.id_user;

    const name = document.getElementById("userName");
    name.textContent = user.user_name;

    if (user.admin) {
        document.getElementById("adminLink").style.display = "";
    }
}

const logoutBtn = document.getElementById("logoutBtn");
logoutBtn.addEventListener("click", async function () {
    if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
});

const form = document.getElementById("createProjectForm");
form.addEventListener("submit", async function (event) {
    event.preventDefault();

    const nameProject = document.getElementById("nameProject").value;
    const descProject = document.getElementById("descProject").value;
    const deadline = document.getElementById("deadline").value;

    const response = await fetch("/project", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            name_project: nameProject,
            description_project: descProject,
            deadline: deadline
        })
    });

    const prjError = document.getElementById("projectError");

    if (response.ok) {
        prjError.textContent = "";
        form.reset();
        loadProjects();
    } else {
        const data = await response.json();
        prjError.textContent = data.error;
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

function openEditProjectModal(project) {
    editingProjectId = project.id_project;
    const today = getTodayStr();
    const deadlineInput = document.getElementById("editProjectDeadline");

    document.getElementById("editProjectName").value = project.name_project;
    document.getElementById("editProjectDesc").value = project.description_project;
    deadlineInput.value = project.deadline;

    if (project.deadline >= today) {
        deadlineInput.min = today;
    } else {
        deadlineInput.removeAttribute("min");
    }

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
        loadProjects();
    } else {
        const data = await response.json();
        editError.textContent = data.error;
    }
});

async function init() {
    document.getElementById("deadline").min = getTodayStr();
    await loadUser();
    loadProjects();
}

init();