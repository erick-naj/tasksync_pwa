
async function loadTasks() {
    const res = await fetch('/api/tasks');
    const data = await res.json();
    const list = document.getElementById("taskList");
    list.innerHTML = "";
    data.forEach(task => {
        list.innerHTML += `<li class="bg-white p-2 mb-2 shadow">${task.name}</li>`;
    });
}

async function addTask() {
    const input = document.getElementById("taskInput");
    await fetch('/api/tasks', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({name: input.value})
    });
    input.value = "";
    loadTasks();
}

if ("serviceWorker" in navigator) {
    navigator.serviceWorker.register("/static/sw.js");
}

window.onload = loadTasks;
