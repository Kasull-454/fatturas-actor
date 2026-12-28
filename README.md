# Fattura's Actor

Legge una cartella di fatture elettroniche **già emesse** (gli XML FatturaPA), ne dà il **fatturato fino a oggi** e
ne fa i **PDF in stile AssoSoftware**. Per Linux (KDE Plasma) e Windows 10/11.

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza artificiale
> (Claude, di Anthropic), seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6) e non ha
> garanzie: niente supporto, niente roadmap, può cambiare o sparire. I conti sono un aiuto, non sostituiscono il
> commercialista: controlla. Se la usi, fallo a tuo rischio.

> [!IMPORTANT]
> **Non è un programma di fatturazione.** Non crea fatture elettroniche e non le invia allo SdI. Serve **solo** a
> gestire quelle già emesse altrove, per esempio con il servizio di fatturazione sul sito dell'Agenzia delle
> Entrate (Fatture e Corrispettivi): le legge, le somma, ne fa i PDF.
>
> In più, **in lavorazione (WIP)**, fa dei **proforma sulla carta intestata**: documenti senza valore fiscale da
> mandare al cliente prima della fattura vera, che resta da emettere come sempre.

È fatto con [libchiyuki](https://github.com/Kasull-454/libchiyuki) e il suo kiriGO, l'estensione simile a Kirigami,
su base [MyGO](https://github.com/egoist/mygo): finestre, colori, icone e pulsanti seguono KDE Plasma.

- pacchetto: `fatturas-actor`
- comando su Linux: `fatturas`

## Cosa fa

- **Fatturato**: l'anno scelto fino a oggi (gli anni passati fino al 31 dicembre): l'imponibile con il confronto con
  lo stesso periodo dell'anno prima; sotto, una tile con il totale dei documenti e le fatture emesse, l'imponibile
  diviso in compensi, cassa avvocati (o previdenziale) e spese esenti art. 15 (natura N1), e le note di credito
  emesse; le colonne per mese, i clienti.
  Se l'azienda è nel forfettario (RF19), quanto manca alla soglia di 85.000 €. Sotto, le fatture ricevute dello
  stesso periodo.
  - Contano TD01, TD02, TD03, TD05, TD06, TD24, TD25, TD26; le note di credito (TD04) in meno. Autofatture e
    integrazioni (TD16-TD23, TD27-TD29) no.
  - Emesse e ricevute si distinguono dalla tua partita IVA (Impostazioni); se manca, è il cedente più frequente.
  - Conta la data della fattura, non l'incasso.
- **Ricevute**: le fatture ricevute dell'anno: spese (imponibile, con il confronto con l'anno prima), IVA sugli
  acquisti, totale; **da pagare**, le scadenze dei pagamenti (dai dati di pagamento dell'XML) dalla più vicina, con
  quelle scadute in rosso e "Pagata" per segnarle (anche dal dettaglio della fattura; si ricorda nelle
  impostazioni); i fornitori; l'elenco con la ricerca. Nella barra laterale quante sono scadute o da pagare.
- **Ulteriore fatturabile**: con dei proforma nell'anno, accanto al fatturato una tile dice quante fatture mancano,
  quanto c'è ancora da fatturare e il fatturato totale quando sarà tutto in pari (se non manca niente: "0 fatture
  mancanti", "in pari"). Un proforma è fatturato quando c'è una fattura emessa allo stesso cliente, dalla sua data in
  poi, con lo stesso imponibile; se no lo si segna a mano ("Già fatturato"). Nell'elenco dei proforma: "Fatturato"
  o "Da fatturare".
- **Fatture**: elenco con ricerca, emesse/ricevute/tutte, anno; il dettaglio si apre accanto. Per ognuna "Crea il
  PDF"; dal menu o dall'intestazione "Crea i PDF" per tutte quelle dell'elenco (accanto agli XML o in una cartella).
  Gli allegati dell'XML si salvano accanto.
- **Lettura**: FatturaPA 1.2 (FPR12, FPA12), file a lotto, firme CAdES `.p7m` (anche BER a lunghezza indefinita, anche
  in base64), XML in UTF-8, ISO-8859-1/15 o Windows-1252. Salta ricevute e metadati dello SdI e i doppioni (`.xml` e
  `.xml.p7m` della stessa fattura). Le fatture semplificate (FSM10) non ancora.
- **PDF**: impaginati come il foglio di stile AssoSoftware (riquadri cedente/cessionario, tipologia, dettaglio,
  casse, ritenute, riepiloghi IVA, totali, pagamento, allegati), con le descrizioni dei codici; carattere Liberation
  Sans (le misure di Arial). Sono documenti di cortesia: l'originale resta l'XML.
- **Proforma**: numerazione `PF n/anno`, cliente scelto fra quelli delle fatture emesse (o a mano), righe con IVA o
  natura, rivalsa INPS, ritenuta d'acconto, bollo (con l'avviso sopra 77,47 €), pagamento, note; "Nuovo proforma per
  il cliente" da una fattura copia cliente e righe. Il PDF dice che il documento non ha valore fiscale.
- **Carta intestata** (menu File → Carta intestata…, `Ctrl+5`; le pagine `Ctrl+1`-`Ctrl+4`): un PDF (la prima pagina) o un'immagine PNG/JPG a pagina intera, con i margini del testo e
  l'anteprima; se ne sceglie una per ogni proforma, e una predefinita.
- **Impostazioni & info**: in fondo alla barra laterale; in cima le informazioni del programma e la modalità di
  dimostrazione. La maschera in cima alla barra la riduce alle icone e la estende (anche `Ctrl+B`).

### Modalità di dimostrazione

Al primo avvio è **attiva**: a ogni avvio un avviso lo dice, con "Chiudi" e "Chiudi e disattiva la modalità
dimostrazione"; il secondo chiede subito quale cartella di fatture gestire. Si spegne e si riaccende da Impostazioni & info. I dati sono inventati (`internal/demo`):
Laura Bianchi, illustratrice nel forfettario, sei clienti, le fatture dall'inizio dell'anno scorso a oggi (con una nota
di credito), le bollette e gli acquisti ricevuti, tre proforma (uno già fatturato) e una carta intestata. Stanno in
`~/.config/fatturas-actor/demo`, con impostazioni loro: i tuoi dati non si toccano. Le fatture si rifanno a ogni
avvio, con le date fino a oggi; impostazioni, carta e proforma di prova restano come li lasci.

Al primo avvio l'app usa lo schema **Brezza** e la finestra **opaca**; si cambiano in Impostazioni & info.

**Schema colori** (Impostazioni & info): "Come il sistema" segue Plasma, o la scelta per le app Chiyuki in
`chiyukiappsrc`; se no uno degli schemi pronti di libchiyuki (Brezza, Brezza scuro, Nord, Gruvbox, Rosé Pine,
Catppuccin, Dracula, Tokyo Night, Solarized, One Half…) o uno KDE installato. Vale solo per l'app, subito.

**Trasparenza** (accanto): "Usa la trasparenza di sistema" lascia quella dello stile di Plasma (o la scelta per le app
Chiyuki in `chiyukiappsrc`); "Opaca" toglie trasparenza e sfocatura solo all'app. L'opaco si vede subito; tornare alla
trasparenza vale dal prossimo avvio, se la finestra è nata opaca (l'app lo dice).

Le due scelte stanno, come per tutte le app Chiyuki, in `~/.config/chiyukiappsrc`, nel gruppo `[App][fatturas-actor]`
(`ColorScheme=`, `Transparency=`, scritte con `kde.WritePref` di libchiyuki); "Come il sistema" e "Usa la trasparenza
di sistema" tolgono la chiave, e vale la scelta comune di `[General]`, poi Plasma. Le versioni di prima le tenevano in
`stato.json`: al primo avvio passano in `chiyukiappsrc`. Su Windows il file è nella copia dell'aspetto, e una copia
nuova (un aggiornamento) non le perde.

I selettori di file e cartelle sono quelli del sistema: su Linux l'app mette `GTK_USE_PORTAL=1` (se non l'hai già
impostata), così GTK passa dal portale e su Plasma si apre il selettore di KDE; su Windows MyGO usa già quello di
Esplora file.

Impostazioni, carte intestate e proforma stanno in `~/.config/fatturas-actor` (Windows: `%APPDATA%\fatturas-actor`);
`stato.json` accanto dice se la dimostrazione è attiva e se la barra è ridotta.

## La versione Windows

Su Windows non ci sono i file di Plasma che libchiyuki legge. Allora `cmd/fatturas-snapshot`, lanciato sotto Plasma,
copia in `internal/winlook/snapshot` **l'aspetto di adesso di questo PC**: `kdeglobals` (solo schema colori, accento,
stile, icone), la decorazione e la disposizione dei pulsanti di `kwinrc`, `kdecoration_mygoterialrc`, `darklyrc`,
`breezengrc`, e dal tema di icone solo quelle che l'app usa. L'eseguibile Windows la incorpora, la estrae in
`%LOCALAPPDATA%\fatturas-actor\look` e ci punta le variabili XDG prima di aprire la finestra.

La copia nel repo è quella del 26-12-2026: schema **KDEMatugenDark**, stile **BreezeNG** (Aurora), icone
**BlackBird-Dark**, pulsanti `M_N` a sinistra e `_FIAX` a destra. Su Windows **"tieni sopra" (F) non c'è**
(`[App][fatturas-actor] HiddenButtons=F`): restano riduci, ingrandisci, chiudi e il menu dell'app. Per rifarla dopo
aver cambiato tema:

```bash
go run ./cmd/fatturas-snapshot
```

Se l'app usa icone nuove, `go run ./cmd/fatturas-snapshot -icone` aggiunge solo quelle che mancano, dallo stesso tema,
senza toccare il resto della copia.

Su Windows KWin non c'è: lo stile Aurora è traslucido, e dove nessuno sfoca dietro libchiyuki tiene le superfici
almeno al 90% di opacità.

## Compilare e installare

Linux, per l'utente (`~/.local/bin/fatturas`, il launcher e l'icona):

```bash
packaging/linux/install.sh
```

Flatpak (`dev.moissanite.fatturasactor`, runtime KDE 6.11): `dist/fatturas-actor-VERSIONE.flatpak`, da installare
con `flatpak install --user`. Lo script scarica da Flathub l'SDK di KDE e l'estensione Go se mancano; il lavoro sta in
`~/.cache/fatturas-actor-flatpak`.

```bash
packaging/flatpak/build.sh            # il pacchetto
packaging/flatpak/build.sh --install  # e lo installa per l'utente
```

Nel sandbox l'app usa le stesse impostazioni della versione nativa (`~/.config/fatturas-actor`) e legge di KDE colori,
stile, pulsanti e icone; il manifesto le dà la home (le cartelle di fatture, i PDF accanto) e il sistema in sola
lettura. Le cartelle fuori dalla home si aprono con il selettore di sistema.

Windows, da Linux (niente cgo): `dist/windows-amd64/Fattura's Actor.exe`, lo zip portatile e, con NSIS, l'installer
(`dist/windows-amd64/fatturas-actor-setup-VERSIONE-amd64.exe`, con disinstallazione). Su un Fedora atomico
`makensis` può stare in un distrobox con Go: se non c'è sul sistema, lo script fa la build di MyGO là
(`FATTURAS_NSIS_BOX`, di solito `my-distrobox`).

```bash
distrobox enter my-distrobox -- sudo dnf install -y mingw32-nsis golang   # una volta
packaging/windows/build.sh
```

Tutti i pacchetti con lo strumento di MyGO (Linux: binario, `.deb`, `.tar.gz` con `install.sh`):

```bash
go run github.com/egoist/mygo/cmd/mygo build -platform linux/amd64,windows/amd64
```

RPM (COPR): `packaging/linux/fatturas-actor.spec`, con l'archivio dei moduli di `packaging/linux/make-vendor.sh`.

## Struttura

| Pacchetto | Cosa fa |
|---|---|
| `internal/fattura` | il tracciato FatturaPA, la lettura (XML, `.p7m`, codifiche), importi e codici |
| `internal/archivio` | la cartella: emesse e ricevute, doppioni, fatturato per anno, mese e cliente |
| `internal/pdf` | i PDF: fattura in stile AssoSoftware, proforma sulla carta intestata |
| `internal/demo` | i dati di dimostrazione |
| `internal/proforma` | i proforma e i loro conti, salvati in JSON |
| `internal/settings` | le impostazioni |
| `internal/winlook` | l'aspetto di Plasma copiato per Windows |
| `internal/ui` | la finestra kiriGO |
| `cmd/fatturas` | il programma |
| `cmd/fatturas-snapshot` | la copia dell'aspetto per Windows |

## Test

```bash
go test ./...
SNAP_OUT=/tmp/snap SNAP_KDE=1 go test -run Snapshots ./internal/ui   # PNG delle pagine, con l'aspetto di Plasma
PDF_OUT=/tmp/pdf go test ./internal/pdf                              # i PDF delle fatture di prova
```

Le fatture di prova (`testdata/archivio`) sono inventate: forfettario con bollo, ordinaria al 22%, nota di credito,
Latin-1, `.p7m` firmati con un certificato di prova, una ricevuta SdI.

## Licenza

MIT, come libchiyuki e MyGO. Liberation Sans: SIL Open Font License 1.1 (`internal/pdf/fonts/LICENSE-LiberationSans`).
