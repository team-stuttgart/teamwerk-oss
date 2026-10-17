package rights

import (
	"strings"
	"testing"
)

// TestExplain_JederBlockErklaert: jeder Block hat Beschreibung und Text zu
// „schreiben“; „lesen“ genau dann, wenn der Block eine Lesestufe kennt;
// „Mannschaft“ genau dann, wenn er mannschaftsfähig ist. Keine Erklärung für
// einen Block, den es nicht gibt.
func TestExplain_JederBlockErklaert(t *testing.T) {
	for _, i := range Catalog() {
		e := Explain(i.Block)
		if e.Description == "" || len(e.Write) == 0 {
			t.Errorf("%s: Beschreibung oder „schreiben“ fehlt", i.Block)
		}
		if (len(e.Read) > 0) != i.HasRead {
			t.Errorf("%s: Text „lesen“ = %q, HasRead = %v", i.Block, e.Read, i.HasRead)
		}
		if (e.Team != "") != i.TeamCapable {
			t.Errorf("%s: Text „Mannschaft“ = %q, TeamCapable = %v", i.Block, e.Team, i.TeamCapable)
		}
	}
	for b := range explanations {
		if !Known(b) {
			t.Errorf("Erklärung für unbekannten Block %q", b)
		}
	}
}

// TestExplain_MitteilungenOhneGruppenSicht: seit chat-gruppen-block verleiht
// erst chat_gruppen die Sicht auf fremde Mannschafts-Chats.
func TestExplain_MitteilungenOhneGruppenSicht(t *testing.T) {
	for _, w := range Explain(Mitteilungen).Write {
		if strings.Contains(w, "Chats sehen") || strings.Contains(w, "Standardgruppen") {
			t.Errorf("mitteilungen nennt noch die Gruppen-Sicht: %q", w)
		}
	}
}
