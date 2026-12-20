package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/policy"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

const (
	accessTokenDuration  = 15 * time.Minute
	refreshTokenDuration = 2 * 24 * time.Hour
)

type Claims struct {
	UserID   int    `json:"uid"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	IsParent bool   `json:"is_parent"`
	// ImpersonatedBy trägt die User-ID des Admins, der dieses Token per
	// "Testen als" ausgestellt hat (security-haertung-welle-1, Entscheidung 7).
	// Nur IssueImpersonationToken setzt das Feld — ein reguläres Login-/
	// Refresh-Token lässt es weg (omitempty), ParseAccessToken reicht es
	// unverändert durch, weil Claims direkt als jwt.Claims genutzt wird.
	ImpersonatedBy *int `json:"impersonated_by,omitempty"`
	// PasswordChangeRequired: das Konto muss sein Passwort sofort ändern
	// (Passwort-Rotation, Modus "force"). Middleware lässt dann nur
	// passwordChangeAllowed durch. Setzen nur Login und Refresh.
	PasswordChangeRequired bool `json:"pw_change_required,omitempty"`
	// CanAdmin: das Konto trägt users.role = admin und darf die Admin-Rolle
	// annehmen (Change admin-rolle-auf-zeit). Role ist dann trotzdem
	// "standard", bis die Rolle angenommen ist.
	CanAdmin bool `json:"can_admin,omitempty"`
	// AdminUntil: Endzeit der angenommenen Admin-Rolle (Unix-Sekunden), nur
	// bei Role = admin aus einer Sitzung mit angenommener Rolle gesetzt.
	AdminUntil int64 `json:"adm,omitempty"`
	// Effektive Rechte (vereinsfunktionen-rechte), bei Login und Refresh aus
	// der DB berechnet (rights.Effective). Kompakt: Stufe "r"/"w" je Block.
	// Perm = vereinsweit. TF = Stufen je mannschaftsgebundener Funktion, TK =
	// je Funktion die zugeordneten Kader; daraus entstehen die Stufen je Kader. FK sind die Funktionsschlüssel, FX die
	// Eigenschaften ("player", "leadership"). Admin trägt keine Stufen,
	// Role=admin genügt.
	Perm map[string]string            `json:"perm,omitempty"`
	TF   map[string]map[string]string `json:"tf,omitempty"`
	TK   map[string][]int             `json:"tk,omitempty"`
	FK   []string                     `json:"fk,omitempty"`
	FX   []string                     `json:"fx,omitempty"`
	jwt.RegisteredClaims
}

// Grant baut die effektiven Rechte aus dem Token zurück.
func (c *Claims) Grant() rights.Grant {
	team := make(map[string]map[rights.Block]rights.Level, len(c.TF))
	for fn, levels := range c.TF {
		team[fn] = decodeLevels(levels)
	}
	kader := map[int][]string{}
	for fn, ids := range c.TK {
		for _, k := range ids {
			kader[k] = append(kader[k], fn)
		}
	}
	return rights.FromParts(c.Role == RoleAdmin, decodeLevels(c.Perm), team, kader, c.FK,
		slices.Contains(c.FX, fxPlayer), slices.Contains(c.FX, fxLeadership))
}

// Principal liefert den Aufrufer für die policy-Prädikate.
func (c *Claims) Principal() *policy.Principal {
	return &policy.Principal{
		UserID:   c.UserID,
		Role:     c.Role,
		IsParent: c.IsParent,
		Grant:    c.Grant(),
	}
}

const (
	fxPlayer     = "player"
	fxLeadership = "leadership"
)

func encodeLevels(m map[rights.Block]rights.Level) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for b, l := range m {
		switch l {
		case rights.Read:
			out[string(b)] = "r"
		case rights.Write:
			out[string(b)] = "w"
		}
	}
	return out
}

func decodeLevels(m map[string]string) map[rights.Block]rights.Level {
	out := make(map[rights.Block]rights.Level, len(m))
	for b, l := range m {
		switch l {
		case "r":
			out[rights.Block(b)] = rights.Read
		case "w":
			out[rights.Block(b)] = rights.Write
		}
	}
	return out
}

// FunctionKeys liefert die Schlüssel der getragenen Vereinsfunktionen — Daten
// (Anzeige, Dienst-Zielgruppen, Ordner-Principals), nie eine Rechteprüfung.
func (c *Claims) FunctionKeys() []string { return c.FK }

// NewClaims baut Claims zu einem Grant, wie Login und Refresh sie ausstellen —
// für Pfade ohne Token (z. B. signierte Downloads).
func NewClaims(userID int, role string, g rights.Grant, isParent bool) *Claims {
	c := &Claims{UserID: userID, Role: role, IsParent: isParent}
	c.setGrant(g)
	return c
}

// setGrant schreibt den Grant in die Claims. Mannschaftsgebundene Stufen
// stehen auch neben gleich hohen vereinsweiten: rights.Grant.TeamCan und
// KaderCan brauchen sie (Absagegründe, seed-mapping.md Δ10, Δ17).
func (c *Claims) setGrant(g rights.Grant) {
	c.FK = append([]string{}, g.Keys...)
	if len(g.TeamFunctions) > 0 {
		c.TF = make(map[string]map[string]string, len(g.TeamFunctions))
		for fn, levels := range g.TeamFunctions {
			c.TF[fn] = encodeLevels(levels)
		}
	}
	if len(g.KaderFunctions) > 0 {
		c.TK = map[string][]int{}
		for _, k := range g.TeamKader() {
			for _, fn := range g.KaderFunctions[k] {
				c.TK[fn] = append(c.TK[fn], k)
			}
		}
	}
	if !g.Admin {
		c.Perm = encodeLevels(g.Club)
	}
	if g.Player {
		c.FX = append(c.FX, fxPlayer)
	}
	if g.Leadership {
		c.FX = append(c.FX, fxLeadership)
	}
}

// IsTrainerLike: Trainings pflegen, vereinsweit oder für eine Mannschaft
// (training: write; Seed: trainer, sportliche_leitung). Schließt admin ein —
// alle Aufrufer prüfen admin ohnehin per Oder.
func (c *Claims) IsTrainerLike() bool {
	return c.CanAny(rights.Training, rights.Write)
}

// CanOverrideRSVPCutoff returns true for users who may submit or change RSVP
// responses after the cutoff (policy.TrainingRSVPCutoff = T-2h für Trainings,
// policy.GameRSVPCutoff = T-18h für Spiele und sonstige Termine). These users
// plan the squad and need to keep the attendance list realistic; they are also
// exempt from the rsvp_require_reason check (policy.RSVPReasonMissing).
func (c *Claims) CanOverrideRSVPCutoff() bool {
	return c.CanAny(rights.Training, rights.Read)
}

// IssueAccessToken stellt ein Token ohne DB-Bezug aus: die Rechte kommen aus
// dem Seed (rights.SeedGrant) zu den genannten Funktionsschlüsseln. Für Tests;
// Login und Refresh rechnen mit rights.Effective gegen die DB.
func IssueAccessToken(secret string, userID int, email, role string, clubFunctions []string, isParent bool) (string, error) {
	return issueAccessToken(secret, userID, email, role, rights.SeedGrant(role, clubFunctions, nil), isParent, false, adminSession{})
}

// adminSession ist der Stand der Admin-Rolle einer Anmeldung (Change
// admin-rolle-auf-zeit): Can = users.role ist admin, Until = Endzeit der
// angenommenen Rolle aus refresh_tokens.admin_until (Zero = nicht angenommen).
type adminSession struct {
	Can   bool
	Until time.Time
}

// active meldet, ob die Admin-Rolle zum Zeitpunkt now gilt.
func (a adminSession) active(now time.Time) bool {
	return a.Can && !a.Until.IsZero() && now.Before(a.Until)
}

// role ist die aktive System-Rolle der Sitzung: admin nur bei angenommener,
// noch nicht abgelaufener Admin-Rolle.
func (a adminSession) role(now time.Time) string {
	if a.active(now) {
		return RoleAdmin
	}
	return RoleStandard
}

// issueAccessToken stellt das Token mit den effektiven Rechten und dem
// Pflichtwechsel-Flag der Passwort-Rotation aus (nur Login und Refresh setzen
// es). Bei aktiver Admin-Rolle läuft es spätestens zu deren Endzeit ab.
func issueAccessToken(secret string, userID int, email, role string, grant rights.Grant, isParent, mustChangePassword bool, adm adminSession) (string, error) {
	now := time.Now()
	exp := now.Add(accessTokenDuration)
	claims := Claims{
		UserID:                 userID,
		Email:                  email,
		Role:                   role,
		IsParent:               isParent,
		PasswordChangeRequired: mustChangePassword,
		CanAdmin:               adm.Can,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt: jwt.NewNumericDate(now),
		},
	}
	if role == RoleAdmin && adm.active(now) {
		claims.AdminUntil = adm.Until.Unix()
		if adm.Until.Before(exp) {
			exp = adm.Until
		}
	}
	claims.ExpiresAt = jwt.NewNumericDate(exp)
	claims.setGrant(grant)
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// IssueImpersonationToken stellt ein Access-Token für "Testen als" aus — wie
// IssueAccessToken, aber mit gesetztem ImpersonatedBy-Claim, damit das Token
// serverseitig von einem regulären Login-Token unterscheidbar ist
// (security-haertung-welle-1, Entscheidung 7). IssueAccessToken selbst bleibt
// unverändert, weil es zu viele bestehende Aufrufer mit fester Signatur hat.
func IssueImpersonationToken(secret string, targetID int, ident, role string, grant rights.Grant, isParent bool, adminID int) (string, error) {
	claims := Claims{
		UserID:         targetID,
		Email:          ident,
		Role:           role,
		IsParent:       isParent,
		ImpersonatedBy: &adminID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	claims.setGrant(grant)
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseAccessToken(secret, tokenStr string) (*Claims, error) {
	// Algorithmus fest auf HS256 und exp Pflicht: ohne beides hinge die
	// Sicherheit allein daran, dass jwt-go andere Verfahren am []byte-Key
	// scheitern lässt.
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func GenerateOpaqueToken() (plain, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	plain = hex.EncodeToString(b)
	hash = HashToken(plain)
	return
}

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func RefreshTokenExpiry() time.Time {
	return time.Now().Add(refreshTokenDuration)
}

func InvitationExpiry() time.Time {
	return time.Now().Add(48 * time.Hour)
}

func PasswordResetExpiry() time.Time {
	return time.Now().Add(1 * time.Hour)
}

// IssueTestToken stellt ein Token mit einem vorgegebenen Grant aus — für Tests,
// die eine bestimmte Rechte-Kombination brauchen.
func IssueTestToken(secret string, userID int, email, role string, grant rights.Grant, isParent bool) (string, error) {
	return issueAccessToken(secret, userID, email, role, grant, isParent, false, adminSession{})
}

// Can meldet eine vereinsweite Stufe am Block (admin immer).
func (c *Claims) Can(b rights.Block, l rights.Level) bool { return c.Grant().Can(b, l) }

// CanAny meldet die Stufe vereinsweit oder für irgendeine Mannschaft.
func (c *Claims) CanAny(b rights.Block, l rights.Level) bool { return c.Grant().CanAny(b, l) }

// TeamCan meldet die Stufe aus einer mannschaftsgebundenen Funktion, unabhängig
// von vereinsweiten Stufen. Admin besteht nicht von selbst.
func (c *Claims) TeamCan(b rights.Block, l rights.Level) bool { return c.Grant().TeamCan(b, l) }

// CanInKader meldet die Stufe vereinsweit oder mannschaftsgebunden für den
// Kader laut Token. Handler, die die Kader-Zuordnung ohnehin aus der DB lesen,
// prüfen dort weiter und nehmen hier nur CanAny.
func (c *Claims) CanInKader(b rights.Block, l rights.Level, kaderID int) bool {
	return c.Grant().CanInKader(b, l, kaderID)
}

// KaderCan meldet die Stufe allein aus einer getragenen, dem Kader
// zugeordneten Mannschaftsfunktion (rights.Grant.KaderCan).
func (c *Claims) KaderCan(b rights.Block, l rights.Level, kaderID int) bool {
	return c.Grant().KaderCan(b, l, kaderID)
}
