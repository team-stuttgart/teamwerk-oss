package policy_test

import (
	"github.com/UlrichFrank/teamwerk-oss/internal/policy"
	"github.com/UlrichFrank/teamwerk-oss/internal/rights"
)

// seeded gibt dem Principal die Rechte, die ein Token zu seinen
// Funktionsschlüsseln trüge (rights.SeedGrant) — wie claims.Principal().
func seeded(p *policy.Principal) *policy.Principal {
	p.Grant = rights.SeedGrant(p.Role, p.Keys, nil)
	return p
}
