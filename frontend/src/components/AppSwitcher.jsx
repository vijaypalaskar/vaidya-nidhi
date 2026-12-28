import { useState } from "react";
import {
  BedDouble, ChefHat, CreditCard, FlaskConical, LayoutGrid, Pill,
  ShieldAlert, Stethoscope, TabletSmartphone, UserPlus, Users, Wrench,
} from "lucide-react";

const APPS = [
  { id: "opd", label: "Front Desk", Icon: UserPlus },
  { id: "doctor/consult", label: "Doctor Desk", Icon: Stethoscope },
  { id: "ipd", label: "Wards & IPD", Icon: BedDouble },
  { id: "ot_lis", label: "OT & Lab", Icon: FlaskConical },
  { id: "pharmacy", label: "Pharmacy", Icon: Pill },
  { id: "canteen", label: "Canteen", Icon: ChefHat },
  { id: "billing", label: "Billing", Icon: CreditCard },
  { id: "hr/payroll", label: "HR & Payroll", Icon: Users },
  { id: "hospitalops", label: "Assets & Ops", Icon: Wrench },
  { id: "kiosk", label: "Lobby Kiosk", Icon: TabletSmartphone },
  { id: "incidents", label: "NABH Safety", Icon: ShieldAlert },
  { id: "tariffs", label: "Tariff Master", Icon: LayoutGrid },
];

export function AppSwitcher({ onNavigate }) {
  const [open, setOpen] = useState(false);
  return (
    <div style={{ position: "relative" }}>
      <button
        type="button"
        className="btn btn-icon btn-ghost"
        title="Switch Department App"
        onClick={() => setOpen((o) => !o)}
      >
        <LayoutGrid size={18} strokeWidth={1.75} />
      </button>
      {open && (
        <div className="app-switcher-pop">
          <div className="between">
            <strong style={{ fontSize: 12.5 }}>Department Apps</strong>
            <button type="button" className="btn btn-ghost" style={{ padding: "2px 6px", fontSize: 11 }} onClick={() => setOpen(false)}>✕</button>
          </div>
          <div className="app-switcher-grid">
            {APPS.map(({ id, label, Icon }) => (
              <button
                key={id}
                type="button"
                className="app-tile"
                onClick={() => { setOpen(false); onNavigate(id); }}
              >
                <Icon size={18} strokeWidth={1.75} />
                <span>{label}</span>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
