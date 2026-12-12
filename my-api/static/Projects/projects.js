let currentUserId = null;
async function loadProjects() {
    const response = await fetch("/project");

    if (!response.ok){
        window.location.href = "/";
        return;
    }

    const projects = await response.json();

    const list = document.getElementById("projectsList");
    list.innerHTML = "";
    if (projects.length === 0){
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
                ${isOwner ? '<button type="button" class="delete-btn">×</button>' : ''}
            </div>
            <div>${p.description_project}</div>
            <div class="project-meta">Владелец: ${p.owner_name}</div>
            <div class="project-meta">Срок: ${p.deadline}</div>
            <a class="project-link" href="/static/Task/task.html?id=${p.id_project}">Открыть задачи</a>
        `;

        if (isOwner) {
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

    if (!response.ok){
        window.location.href = "/";
        return;
    }

    const user = await response.json();
    currentUserId = user.id_user;

    const name = document.getElementById("userName");
    name.textContent = user.user_name;
}

const logoutBtn = document.getElementById("logoutBtn");

logoutBtn.addEventListener("click", async function () {
if (!await askConfirm("Выйти из аккаунта?")) return;
    await fetch("/logout", { method: "POST" });
    window.location.href = "/";
})

const form = document.getElementById("createProjectForm");
form.addEventListener ("submit", async function (event) {

    event.preventDefault();

    const nameProject = document.getElementById("nameProject").value;
    const descProject = document.getElementById("descProject").value;
    const deadline = document.getElementById("deadline").value;

    const response = await fetch ("/project", {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({
            "name_project": nameProject,
            "description_project": descProject,
            "deadline": deadline
        })
    });

    const prjError = document.getElementById("projectError");

    if (response.ok){
        prjError.textContent = "";
        form.reset();
        loadProjects();
    }
    else{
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
async function init() {
     await loadUser();
     loadProjects();
}

init();