// Fake data, shared by all prototype pages. Changes live in memory only.
const places = [
  { id: 1, name: "Central kitchen", address: "Hauptstraße 12, Berlin", lat: 52.5200, lng: 13.4050 },
  { id: 2, name: "Shop Mitte", address: "Torstraße 88, Berlin", lat: 52.5290, lng: 13.4010 },
  { id: 3, name: "Warehouse Spandau", address: "Am Juliusturm 4, Berlin", lat: 52.5410, lng: 13.2130 },
];

const people = [
  { id: 1, name: "Sara Weber", email: "sara@example.com", role: "Admin", telegram: "@sara_w", placeIds: [1, 2, 3] },
  { id: 2, name: "Jonas Klein", email: "jonas@example.com", role: "Manager", telegram: "@jklein", placeIds: [2] },
  { id: 3, name: "Lea Braun", email: "lea@example.com", role: "Viewer", telegram: "", placeIds: [3] },
];

const fridges = [
  { id: 1, name: "Walk-in cooler", brand: "Liebherr", model: "GKPv 6590", placeId: 1, min: 2, max: 6, sensor: "SN-1001", active: true },
  { id: 2, name: "Freezer A", brand: "Bosch", model: "GSN58AWDV", placeId: 1, min: -22, max: -16, sensor: "SN-1002", active: true },
  { id: 3, name: "Drinks display", brand: "Coca-Cola", model: "Visi 400", placeId: 2, min: 3, max: 8, sensor: "SN-1003", active: true },
  { id: 4, name: "Backup freezer", brand: "Gorenje", model: "FN6192", placeId: 3, min: -20, max: -15, sensor: "SN-1004", active: false },
];

const byId = (list, id) => list.find((x) => x.id === id);
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);

// Wires a list page: table body, add button and edit dialog.
function setupPage({ rows, render, fill, read }) {
  const dialog = document.querySelector("dialog");
  const form = dialog.querySelector("form");
  const tbody = document.querySelector("tbody");
  let editing = null;

  const draw = () => (tbody.innerHTML = rows.map(render).join(""));

  const open = (row) => {
    editing = row;
    form.reset();
    dialog.querySelector("h2").textContent = row ? `Edit ${row.name}` : dialog.dataset.addTitle;
    if (row) fill(form.elements, row);
    dialog.showModal();
  };

  document.querySelector("#add").onclick = () => open(null);
  tbody.onclick = (e) => {
    const id = Number(e.target.dataset.edit);
    if (id) open(byId(rows, id));
  };
  form.querySelector(".cancel").onclick = () => dialog.close();
  form.onsubmit = () => {
    const data = read(form.elements);
    if (editing) Object.assign(editing, data);
    else rows.push({ id: Math.max(0, ...rows.map((r) => r.id)) + 1, ...data });
    draw();
  };

  draw();
}
