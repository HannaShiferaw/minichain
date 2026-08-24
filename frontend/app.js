const initialShipments = [
  {
    ID: 'shipment-001',
    farmerName: 'Amina Farms',
    exporterName: 'GreenExport Ltd',
    destination: 'Dubai',
    cropType: 'Coffee',
    quantityKg: 500,
    valueUSD: 2400,
    status: 'READY_FOR_EXPORT',
    bankApprovalState: 'PENDING',
  },
  {
    ID: 'shipment-002',
    farmerName: 'Kiboko Growers',
    exporterName: 'EastPort Exports',
    destination: 'Riyadh',
    cropType: 'Tea',
    quantityKg: 700,
    valueUSD: 3800,
    status: 'INSPECTED',
    bankApprovalState: 'APPROVED',
  },
];

let shipments = [...initialShipments];
let selectedShipmentId = initialShipments[0]?.ID || '';

const tableBody = document.getElementById('shipmentTableBody');
const form = document.getElementById('shipmentForm');
const reviewId = document.getElementById('reviewId');
const reviewSummary = document.getElementById('reviewSummary');

function formatStatus(status) {
  return String(status || '').replace(/_/g, ' ').toLowerCase();
}

function renderStatusBadge(status) {
  const normalized = String(status || '').toUpperCase().replace(/\s+/g, '_');
  const cleanValue = normalized.toLowerCase();
  return `<span class="status-badge ${cleanValue}">${formatStatus(status)}</span>`;
}

function renderTable() {
  tableBody.innerHTML = shipments
    .map(
      (shipment) => `
        <tr data-id="${shipment.ID}" class="shipment-row ${shipment.ID === selectedShipmentId ? 'selected' : ''}">
          <td>${shipment.ID}</td>
          <td>${shipment.farmerName}</td>
          <td>${shipment.exporterName}</td>
          <td>${shipment.destination}</td>
          <td>${shipment.cropType}</td>
          <td>${shipment.quantityKg}</td>
          <td>$${Number(shipment.valueUSD).toLocaleString()}</td>
          <td>${renderStatusBadge(shipment.status)}</td>
          <td>${renderStatusBadge(shipment.bankApprovalState)}</td>
        </tr>
      `,
    )
    .join('');

  document.querySelectorAll('.shipment-row').forEach((row) => {
    row.addEventListener('click', () => {
      selectedShipmentId = row.dataset.id;
      reviewId.value = selectedShipmentId;
      renderTable();
      renderReviewSummary(selectedShipmentId);
    });
  });
}

function renderReviewSummary(id) {
  const shipment = shipments.find((entry) => entry.ID === id);

  if (!shipment) {
    reviewSummary.textContent = 'Select a shipment from the table to review it.';
    return;
  }

  reviewSummary.innerHTML = `
    <strong>${shipment.ID}</strong><br>
    Farmer: ${shipment.farmerName}<br>
    Exporter: ${shipment.exporterName}<br>
    Crop: ${shipment.cropType}<br>
    Destination: ${shipment.destination}<br>
    Quantity: ${shipment.quantityKg} kg<br>
    Value: $${Number(shipment.valueUSD).toLocaleString()}<br>
    Status: ${shipment.status}<br>
    Bank approval: ${shipment.bankApprovalState}
  `;
}

function addShipment(event) {
  event.preventDefault();

  const shipment = {
    ID: document.getElementById('shipmentId').value.trim(),
    farmerName: document.getElementById('farmerName').value.trim(),
    exporterName: document.getElementById('exporterName').value.trim(),
    destination: document.getElementById('destination').value.trim(),
    cropType: document.getElementById('cropType').value.trim(),
    quantityKg: Number(document.getElementById('quantityKg').value),
    valueUSD: Number(document.getElementById('valueUSD').value),
    status: 'CREATED',
    bankApprovalState: 'PENDING',
  };

  if (!shipment.ID || !shipment.farmerName || !shipment.exporterName || !shipment.destination) {
    alert('Please complete all required fields.');
    return;
  }

  const exists = shipments.some((entry) => entry.ID === shipment.ID);
  if (exists) {
    alert('This shipment ID already exists.');
    return;
  }

  shipments.unshift(shipment);
  selectedShipmentId = shipment.ID;
  reviewId.value = shipment.ID;
  form.reset();
  renderTable();
  renderReviewSummary(shipment.ID);
}

function updateApproval(approved) {
  const id = reviewId.value.trim();
  if (!id) {
    alert('Please enter a shipment ID to review.');
    return;
  }

  const shipment = shipments.find((entry) => entry.ID === id);
  if (!shipment) {
    alert('Shipment not found in the ledger.');
    return;
  }

  shipment.bankApprovalState = approved ? 'APPROVED' : 'REJECTED';
  shipment.status = approved ? 'BANK_APPROVED' : 'BANK_REJECTED';
  selectedShipmentId = shipment.ID;
  renderTable();
  renderReviewSummary(shipment.ID);
}

document.getElementById('shipmentForm').addEventListener('submit', addShipment);
document.getElementById('approveBtn').addEventListener('click', () => updateApproval(true));
document.getElementById('rejectBtn').addEventListener('click', () => updateApproval(false));
document.getElementById('refreshBtn').addEventListener('click', () => {
  renderTable();
  renderReviewSummary(selectedShipmentId);
});

renderTable();
renderReviewSummary(selectedShipmentId);
reviewId.value = selectedShipmentId;
