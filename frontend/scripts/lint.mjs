import fs from "node:fs";
import path from "node:path";

const required = [
  "src/App.jsx",
  "src/main.jsx",
  "src/styles.css",
  "src/styles_ext.css",
  "src/components/ui.jsx",
  "src/lib/api.js",
  "src/lib/offlineSync.js",
  "src/features/opd/OpdPage.jsx",
  "src/features/doctor/DoctorEmrPage.jsx",
  "src/features/ipd/IpdPage.jsx",
  "src/features/otlis/OtLisPage.jsx",
  "src/features/pharmacy/PharmacyPage.jsx",
  "src/features/billing/BillingPage.jsx",
  "src/features/canteen/CanteenPage.jsx",
  "src/features/fieldops/FieldOpsPage.jsx",
  "src/features/emergency/EmergencyPage.jsx",
  "src/features/bloodbank/BloodBankPage.jsx",
  "src/features/stores/StoresPayrollPage.jsx",
  "src/features/mis/MisReportsPage.jsx",
  "src/features/hospitalops/HospitalOpsPage.jsx",
  "src/components/CommandPalette.jsx",
  "src/features/vendors/VendorsPage.jsx",
  "src/features/compliance/CompliancePage.jsx",
  "src/features/documents/DocumentsPage.jsx",
  "src/features/users/UsersPage.jsx",
  "src/features/settings/IntegrationsPage.jsx",
  "src/features/specialties/SpecialtiesPage.jsx",
  "src/features/superadmin/SuperAdminPage.jsx",
  "public/widgets/vaidya-widget.js",
  "public/widgets/vaidya-report-widget.js",
];
for (const file of required) {
  if (!fs.existsSync(path.resolve(file))) {
    console.error(`Missing required file: ${file}`);
    process.exit(1);
  }
}
console.log(`Frontend structural lint passed (${required.length} files verified).`);
