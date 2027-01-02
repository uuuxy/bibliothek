// Initialen als Passbild-Ersatz (LeserakteKopf, LeserAvatar) und als Kürzel des Kontos
// (SeitenleisteFuss). Eine leere graue Box liest sich wie „kaputt".

/** @param {{ vorname?: string, nachname?: string }} p */
export const initialen = (p) =>
	((p.vorname?.[0] ?? '') + (p.nachname?.[0] ?? '')).toUpperCase() || '?';
