package archivio

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Una parcella d'avvocato: compensi 1.000, spese generali 150, CPA 4% (46),
// IVA 22% su 1.196, spese esenti art. 15 per 80.
const parcella = `<?xml version="1.0" encoding="UTF-8"?>
<p:FatturaElettronica versione="FPR12" xmlns:p="http://ivaservizi.agenziaentrate.gov.it/docs/xsd/fatture/v1.2">
<FatturaElettronicaHeader><CedentePrestatore><DatiAnagrafici><IdFiscaleIVA><IdPaese>IT</IdPaese><IdCodice>01234567890</IdCodice></IdFiscaleIVA>
<Anagrafica><Denominazione>Studio Legale</Denominazione></Anagrafica><RegimeFiscale>RF01</RegimeFiscale></DatiAnagrafici></CedentePrestatore>
<CessionarioCommittente><DatiAnagrafici><IdFiscaleIVA><IdPaese>IT</IdPaese><IdCodice>09876543210</IdCodice></IdFiscaleIVA>
<Anagrafica><Denominazione>Cliente</Denominazione></Anagrafica></DatiAnagrafici></CessionarioCommittente></FatturaElettronicaHeader>
<FatturaElettronicaBody><DatiGenerali><DatiGeneraliDocumento><TipoDocumento>TD01</TipoDocumento><Divisa>EUR</Divisa>
<Data>2026-03-10</Data><Numero>%s</Numero>
<DatiCassaPrevidenziale><TipoCassa>TC01</TipoCassa><AlCassa>4.00</AlCassa><ImportoContributoCassa>46.00</ImportoContributoCassa>
<ImponibileCassa>1150.00</ImponibileCassa><AliquotaIVA>22.00</AliquotaIVA></DatiCassaPrevidenziale>
<ImportoTotaleDocumento>1539.12</ImportoTotaleDocumento></DatiGeneraliDocumento></DatiGenerali>
<DatiBeniServizi>
<DatiRiepilogo><AliquotaIVA>22.00</AliquotaIVA><ImponibileImporto>1196.00</ImponibileImporto><Imposta>263.12</Imposta></DatiRiepilogo>
<DatiRiepilogo><AliquotaIVA>0.00</AliquotaIVA><Natura>N1</Natura><ImponibileImporto>80.00</ImponibileImporto><Imposta>0.00</Imposta></DatiRiepilogo>
</DatiBeniServizi></FatturaElettronicaBody></p:FatturaElettronica>`

func TestCassaEsenti(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"1", "2"} {
		data := []byte(fmt.Sprintf(parcella, n))
		if err := os.WriteFile(filepath.Join(dir, "IT01234567890_0000"+n+".xml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := Leggi(dir, false, "IT01234567890")
	if len(a.Docs) != 2 {
		t.Fatalf("docs %d %v", len(a.Docs), a.Errori)
	}
	f := a.Fatturato(2026, time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local))
	tt := f.Totali
	if tt.Imponibile != 2*1276_00 || tt.Cassa != 2*46_00 || tt.Esenti != 2*80_00 || tt.Compensi() != 2*1150_00 ||
		tt.AltreCasse || tt.Totale != 2*1539_12 {
		t.Fatalf("%+v", tt)
	}
}
