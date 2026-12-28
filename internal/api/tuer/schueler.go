package tuer

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Das Schülerkonto im Katalog. Wer dort angemeldet ist, sagt ein eigenes Token im Kopf der Anfrage
// und keine Sitzung: Ein Schüler hat kein Konto im Programm, und die Seite steht auch an Rechnern,
// die viele benutzen.

// MeldungSchuelerkontoZu antwortet, wo das Schülerkonto nicht offen ist (IstSchuelerkontoOffen).
const MeldungSchuelerkontoZu = "Das Schülerkonto ist nicht eingeschaltet"

type schuelerSchluessel struct{}

// IstSchuelerkontoOffen sagt, ob der Katalog das Schülerkonto anbietet: Die Schule hat es
// eingeschaltet, und es gibt den Verzeichnisdienst, an dem sich die Schüler anmelden.
func (b *Basis) IstSchuelerkontoOffen(ctx context.Context) (bool, error) {
	if !auth.IstLDAPEingerichtet() {
		return false, nil
	}
	einst, err := repository.LadeEinstellungen(ctx, b.DB.Pool)
	if err != nil {
		return false, err
	}
	return einst.SchuelerkontoAktiv, nil
}

// PruefeSchueler lässt eine Anfrage nur mit dem Token des Schülerkontos an next durch und nur,
// solange der Schüler an der Schule ist. Wer er ist, liest die Tür mit SchuelerAusKontext.
func (b *Basis) PruefeSchueler(w http.ResponseWriter, r *http.Request, next http.Handler) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	leserID, ok := b.Auth.PruefeSchuelerToken(token)
	if !ok {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
		return
	}
	offen, err := b.IstSchuelerkontoOffen(r.Context())
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	if !offen {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, MeldungSchuelerkontoZu, nil)
		return
	}
	schueler, err := repository.LadeAktivenSchueler(r.Context(), b.DB.Pool, leserID)
	if errors.Is(err, pgx.ErrNoRows) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, err)
		return
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), schuelerSchluessel{}, schueler)))
}

// SchuelerAusKontext liefert den Schüler, den PruefeSchueler durchgelassen hat; ok ist false an
// einer Tür ohne diese Prüfung.
func SchuelerAusKontext(ctx context.Context) (schueler repository.AktiverSchueler, ok bool) {
	schueler, ok = ctx.Value(schuelerSchluessel{}).(repository.AktiverSchueler)
	return schueler, ok
}
