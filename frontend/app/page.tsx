'use client';

import { FormEvent, useEffect, useState } from 'react';

type Shipment = {
  id: string;
  farmerName: string;
  exporterName: string;
  destination: string;
  cropType: string;
  quantityKg: number;
  valueUSD: number;
  status: string;
  bankApprovalState: string;
};

const initialShipments: Shipment[] = [
  {
    id: 'shipment-001',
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
    id: 'shipment-002',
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

export default function HomePage() {
  const [shipments, setShipments] = useState<Shipment[]>(initialShipments);
  const [selectedId, setSelectedId] = useState(initialShipments[0]?.id ?? '');
  const [reviewId, setReviewId] = useState(initialShipments[0]?.id ?? '');

  useEffect(() => {
    setReviewId(selectedId);
  }, [selectedId]);

  const loadShipments = async () => {
    try {
      const response = await fetch('http://localhost:8080/api/shipments');
      if (response.ok) {
        const data: Shipment[] = await response.json();
        setShipments(data);
        if (data.length > 0) {
          setSelectedId(data[0].id);
        }
      }
    } catch {
      setShipments(initialShipments);
    }
  };

  useEffect(() => {
    loadShipments();
  }, []);

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    const form = event.currentTarget;
    const formData = new FormData(form);
    const shipment = {
      id: String(formData.get('id') ?? '').trim(),
      farmerName: String(formData.get('farmerName') ?? '').trim(),
      exporterName: String(formData.get('exporterName') ?? '').trim(),
      destination: String(formData.get('destination') ?? '').trim(),
      cropType: String(formData.get('cropType') ?? '').trim(),
      quantityKg: Number(formData.get('quantityKg') ?? 0),
      valueUSD: Number(formData.get('valueUSD') ?? 0),
    };

    if (!shipment.id || !shipment.farmerName || !shipment.exporterName || !shipment.destination) {
      alert('Please complete the required shipment fields.');
      return;
    }

    const response = await fetch('http://localhost:8080/api/shipments', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(shipment),
    });

    if (!response.ok) {
      alert('Shipment creation failed.');
      return;
    }

    form.reset();
    await loadShipments();
  };

  const updateApproval = async (approved: boolean) => {
    const targetId = reviewId.trim();
    if (!targetId) {
      alert('Please select a shipment first.');
      return;
    }

    const endpoint = approved ? `/api/shipments/${targetId}/approve` : `/api/shipments/${targetId}/reject`;
    const response = await fetch(`http://localhost:8080${endpoint}`, { method: 'POST' });
    if (!response.ok) {
      alert('Approval update failed.');
      return;
    }

    await loadShipments();
    setSelectedId(targetId);
  };

  const selectedShipment = shipments.find((item) => item.id === selectedId) ?? shipments[0];

  return (
    <main className="page-shell">
      <header className="topbar">
        <div>
          <p className="eyebrow">Hyperledger Fabric Demo</p>
          <h1>MiniChain Farmer Exporter & Bank</h1>
        </div>
        <div className="status-pill">Ledger status: active</div>
      </header>

      <div className="grid-layout">
        <section className="panel">
          <h2>Farmer / Exporter Dashboard</h2>

          <form className="shipment-form" onSubmit={onSubmit}>
            <div className="field-row">
              <label>
                Shipment ID
                <input name="id" placeholder="shipment-003" required />
              </label>
              <label>
                Farmer Name
                <input name="farmerName" placeholder="Amina Farms" required />
              </label>
            </div>

            <div className="field-row">
              <label>
                Exporter Name
                <input name="exporterName" placeholder="GreenExport Ltd" required />
              </label>
              <label>
                Destination
                <input name="destination" placeholder="Dubai" required />
              </label>
            </div>

            <div className="field-row">
              <label>
                Crop Type
                <input name="cropType" placeholder="Coffee" required />
              </label>
              <label>
                Quantity (kg)
                <input name="quantityKg" type="number" min="1" placeholder="500" required />
              </label>
            </div>

            <div className="field-row">
              <label>
                Value (USD)
                <input name="valueUSD" type="number" min="1" step="0.01" placeholder="2400" required />
              </label>
            </div>

            <button type="submit" className="primary-btn">Create Shipment</button>
          </form>
        </section>

        <section className="panel">
          <h2>Bank Review Dashboard</h2>

          <div className="review-box">
            <label>
              Shipment ID
              <input
                value={reviewId}
                onChange={(event) => setReviewId(event.target.value)}
                placeholder="shipment-001"
              />
            </label>

            <div className="bank-actions">
              <button type="button" className="approve-btn" onClick={() => updateApproval(true)}>
                Approve
              </button>
              <button type="button" className="reject-btn" onClick={() => updateApproval(false)}>
                Reject
              </button>
            </div>
          </div>

          <div className="summary-card">
            <p>Shipment snapshot</p>
            {selectedShipment ? (
              <div>
                <strong>{selectedShipment.id}</strong><br />
                Farmer: {selectedShipment.farmerName}<br />
                Exporter: {selectedShipment.exporterName}<br />
                Destination: {selectedShipment.destination}<br />
                Crop: {selectedShipment.cropType}<br />
                Quantity: {selectedShipment.quantityKg} kg<br />
                Value: ${Number(selectedShipment.valueUSD).toLocaleString()}<br />
                Status: {selectedShipment.status}<br />
                Bank approval: {selectedShipment.bankApprovalState}
              </div>
            ) : (
              <div>Select a shipment to review.</div>
            )}
          </div>
        </section>
      </div>

      <section className="panel ledger-panel">
        <div className="panel-header">
          <h2>Blockchain Ledger</h2>
          <button type="button" className="secondary-btn" onClick={loadShipments}>Refresh ledger</button>
        </div>

        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Farmer</th>
              <th>Exporter</th>
              <th>Destination</th>
              <th>Crop</th>
              <th>Qty</th>
              <th>Value</th>
              <th>Status</th>
              <th>Bank</th>
            </tr>
          </thead>
          <tbody>
            {shipments.map((shipment) => (
              <tr key={shipment.id} onClick={() => { setSelectedId(shipment.id); setReviewId(shipment.id); }} className={shipment.id === selectedId ? 'selected-row' : ''}>
                <td>{shipment.id}</td>
                <td>{shipment.farmerName}</td>
                <td>{shipment.exporterName}</td>
                <td>{shipment.destination}</td>
                <td>{shipment.cropType}</td>
                <td>{shipment.quantityKg}</td>
                <td>${Number(shipment.valueUSD).toLocaleString()}</td>
                <td><span className={`status-badge ${String(shipment.status).toLowerCase()}`}>{shipment.status}</span></td>
                <td><span className={`status-badge ${String(shipment.bankApprovalState).toLowerCase()}`}>{shipment.bankApprovalState}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <style jsx>{`
        :global(body) {
          margin: 0;
          font-family: Arial, sans-serif;
          background: linear-gradient(180deg, #eef4ff 0%, #f5f7fb 100%);
          color: #1f2937;
        }

        * { box-sizing: border-box; }

        .page-shell {
          max-width: 1200px;
          margin: 0 auto;
          padding: 32px 20px 60px;
        }

        .topbar {
          display: flex;
          justify-content: space-between;
          align-items: center;
          gap: 20px;
          margin-bottom: 28px;
        }

        .eyebrow {
          margin: 0 0 8px;
          text-transform: uppercase;
          letter-spacing: 0.08em;
          color: #1a73e8;
          font-weight: 700;
          font-size: 0.72rem;
        }

        h1 {
          margin: 0;
          font-size: clamp(2rem, 2.8vw, 2.5rem);
        }

        h2 {
          margin-top: 0;
          margin-bottom: 18px;
        }

        .status-pill {
          background: #e8f5e9;
          color: #1b5e20;
          padding: 10px 16px;
          border-radius: 999px;
          font-weight: 700;
        }

        .grid-layout {
          display: grid;
          grid-template-columns: 1.2fr 0.8fr;
          gap: 22px;
          margin-bottom: 24px;
        }

        .panel {
          background: #fff;
          border: 1px solid #e5e7eb;
          border-radius: 16px;
          box-shadow: 0 18px 40px rgba(15, 23, 42, 0.08);
          padding: 22px;
        }

        .shipment-form, .review-box {
          display: flex;
          flex-direction: column;
          gap: 18px;
        }

        .field-row {
          display: grid;
          grid-template-columns: repeat(2, minmax(0, 1fr));
          gap: 16px;
        }

        label {
          display: flex;
          flex-direction: column;
          gap: 8px;
          font-weight: 600;
        }

        input {
          padding: 12px 14px;
          border: 1px solid #d1d5db;
          border-radius: 10px;
          background: #f9fafb;
          font: inherit;
        }

        .primary-btn, .secondary-btn, .approve-btn, .reject-btn {
          cursor: pointer;
          border: none;
          border-radius: 10px;
          padding: 12px 18px;
          font-weight: 700;
        }

        .primary-btn { background: #1a73e8; color: white; }
        .secondary-btn { background: #eef2ff; color: #1557b0; }
        .approve-btn { background: #1b8a5a; color: white; }
        .reject-btn { background: #d14343; color: white; }

        .bank-actions {
          display: flex;
          gap: 12px;
        }

        .summary-card {
          margin-top: 18px;
          padding: 14px 16px;
          background: #f9fafb;
          border: 1px solid #e5e7eb;
          border-radius: 12px;
          line-height: 1.6;
        }

        .summary-card p {
          margin: 0 0 8px;
          color: #6b7280;
          font-weight: 700;
        }

        .panel-header {
          display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;
        }

        table {
          width: 100%; border-collapse: collapse;
        }

        th, td {
          padding: 12px 10px; border-bottom: 1px solid #e5e7eb; text-align: left; vertical-align: top;
        }

        th {
          background: #f3f6fb; color: #6b7280; font-size: 0.8rem; text-transform: uppercase; letter-spacing: 0.04em;
        }

        tr.selected-row {
          background: #f0f7ff;
        }

        .status-badge {
          display: inline-block; padding: 6px 10px; border-radius: 999px; font-size: 0.75rem; font-weight: 700;
        }

        .status-badge.created, .status-badge.ready_for_export, .status-badge.inspected { background: #e0f2fe; color: #075985; }
        .status-badge.pending { background: #fff7ed; color: #d97706; }
        .status-badge.approved, .status-badge.bank_approved { background: #e8f5e9; color: #166534; }
        .status-badge.rejected, .status-badge.bank_rejected { background: #fee2e2; color: #991b1b; }

        @media (max-width: 820px) {
          .grid-layout, .field-row { grid-template-columns: 1fr; }
          .topbar, .panel-header { flex-direction: column; align-items: flex-start; }
          table { display: block; overflow-x: auto; }
        }
      `}</style>
    </main>
  );
}
