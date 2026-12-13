// Die Reiter von „System-Logs“ mit dem Recht ihrer Routen. Der Menüpunkt ist ein Sammelpunkt über
// ihnen (menue.js): Jedes der drei Protokolle nennt andere Angaben und hat deshalb ein eigenes Recht.

/** @type {{ id: string, label: string, recht: string }[]} */
export const SYSTEM_LOGS_REITER = [
	// GET /api/audit
	{ id: 'system', label: 'Allgemeines Logbuch', recht: 'audit_logs' },
	// GET /api/admin/auditlog
	{ id: 'admin', label: 'Verwaltungsprotokoll', recht: 'view_admin_log' },
	// GET /api/audit/tresen-auskunft
	{ id: 'thekenauskunft', label: 'Theken-Auskunft', recht: 'audit_details' }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet einen Reiter. */
export const SYSTEM_LOGS_RECHTE = SYSTEM_LOGS_REITER.map((r) => r.recht);
