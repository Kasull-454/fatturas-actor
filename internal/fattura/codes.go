package fattura

// Le descrizioni dei codici, come le scrive il foglio di stile AssoSoftware
// (dalle specifiche tecniche 1.8 e seguenti).

var TipiDocumento = map[string]string{
	"TD01": "fattura",
	"TD02": "acconto/anticipo su fattura",
	"TD03": "acconto/anticipo su parcella",
	"TD04": "nota di credito",
	"TD05": "nota di debito",
	"TD06": "parcella",
	"TD16": "integrazione fattura reverse charge interno",
	"TD17": "integrazione/autofattura per acquisto servizi dall'estero",
	"TD18": "integrazione per acquisto di beni intracomunitari",
	"TD19": "integrazione/autofattura per acquisto di beni ex art.17 c.2 DPR 633/72",
	"TD20": "autofattura per regolarizzazione e integrazione delle fatture",
	"TD21": "autofattura per splafonamento",
	"TD22": "estrazione beni da Deposito IVA",
	"TD23": "estrazione beni da Deposito IVA con versamento dell'IVA",
	"TD24": "fattura differita di cui all'art.21, comma 4, lett. a)",
	"TD25": "fattura differita di cui all'art.21, comma 4, terzo periodo lett. b)",
	"TD26": "cessione di beni ammortizzabili e per passaggi interni",
	"TD27": "fattura per autoconsumo o per cessioni gratuite senza rivalsa",
	"TD28": "acquisti da San Marino con IVA (fattura cartacea)",
	"TD29": "comunicazione per omessa o irregolare fatturazione",
}

var Nature = map[string]string{
	"N1":   "escluse ex art. 15 del DPR 633/72",
	"N2":   "non soggette",
	"N2.1": "non soggette ad IVA ai sensi degli artt. da 7 a 7-septies del DPR 633/72",
	"N2.2": "non soggette - altri casi",
	"N3":   "non imponibili",
	"N3.1": "non imponibili - esportazioni",
	"N3.2": "non imponibili - cessioni intracomunitarie",
	"N3.3": "non imponibili - cessioni verso San Marino",
	"N3.4": "non imponibili - operazioni assimilate alle cessioni all'esportazione",
	"N3.5": "non imponibili - a seguito di dichiarazioni d'intento",
	"N3.6": "non imponibili - altre operazioni che non concorrono alla formazione del plafond",
	"N4":   "esenti",
	"N5":   "regime del margine / IVA non esposta in fattura",
	"N6":   "inversione contabile",
	"N6.1": "inversione contabile - cessione di rottami e altri materiali di recupero",
	"N6.2": "inversione contabile - cessione di oro e argento ai sensi della legge 7/2000 nonché di oreficeria usata ad OPO",
	"N6.3": "inversione contabile - subappalto nel settore edile",
	"N6.4": "inversione contabile - cessione di fabbricati",
	"N6.5": "inversione contabile - cessione di telefoni cellulari",
	"N6.6": "inversione contabile - cessione di prodotti elettronici",
	"N6.7": "inversione contabile - prestazioni comparto edile e settori connessi",
	"N6.8": "inversione contabile - operazioni settore energetico",
	"N6.9": "inversione contabile - altri casi",
	"N7":   "IVA assolta in altro stato UE (prestazione di servizi di telecomunicazioni, tele-radiodiffusione ed elettronici ex art. 7-octies, comma 1 lett. a, b, art. 74-sexies DPR 633/72)",
}

var ModalitaPagamento = map[string]string{
	"MP01": "contanti",
	"MP02": "assegno",
	"MP03": "assegno circolare",
	"MP04": "contanti presso Tesoreria",
	"MP05": "bonifico",
	"MP06": "vaglia cambiario",
	"MP07": "bollettino bancario",
	"MP08": "carta di pagamento",
	"MP09": "RID",
	"MP10": "RID utenze",
	"MP11": "RID veloce",
	"MP12": "RIBA",
	"MP13": "MAV",
	"MP14": "quietanza erario",
	"MP15": "giroconto su conti di contabilità speciale",
	"MP16": "domiciliazione bancaria",
	"MP17": "domiciliazione postale",
	"MP18": "bollettino di c/c postale",
	"MP19": "SEPA Direct Debit",
	"MP20": "SEPA Direct Debit CORE",
	"MP21": "SEPA Direct Debit B2B",
	"MP22": "trattenuta su somme già riscosse",
	"MP23": "PagoPA",
}

var CondizioniPagamento = map[string]string{
	"TP01": "pagamento a rate",
	"TP02": "pagamento completo",
	"TP03": "anticipo",
}

var RegimiFiscali = map[string]string{
	"RF01": "ordinario",
	"RF02": "contribuenti minimi (art.1, c.96-117, L. 244/07)",
	"RF04": "agricoltura e attività connesse e pesca (artt.34 e 34-bis, DPR 633/72)",
	"RF05": "vendita sali e tabacchi (art.74, c.1, DPR. 633/72)",
	"RF06": "commercio fiammiferi (art.74, c.1, DPR 633/72)",
	"RF07": "editoria (art.74, c.1, DPR 633/72)",
	"RF08": "gestione servizi telefonia pubblica (art.74, c.1, DPR 633/72)",
	"RF09": "rivendita documenti di trasporto pubblico e di sosta (art.74, c.1, DPR 633/72)",
	"RF10": "intrattenimenti, giochi e altre attività di cui alla tariffa allegata al DPR 640/72 (art.74, c.6, DPR 633/72)",
	"RF11": "agenzie viaggi e turismo (art.74-ter, DPR 633/72)",
	"RF12": "agriturismo (art.5, c.2, L. 413/91)",
	"RF13": "vendite a domicilio (art.25-bis, c.6, DPR 600/73)",
	"RF14": "rivendita beni usati, oggetti d'arte, d'antiquariato o da collezione (art.36, DL 41/95)",
	"RF15": "agenzie di vendite all'asta di oggetti d'arte, antiquariato o da collezione (art.40-bis, DL 41/95)",
	"RF16": "IVA per cassa P.A. (art.6, c.5, DPR 633/72)",
	"RF17": "IVA per cassa (art. 32-bis, DL 83/2012)",
	"RF18": "altro",
	"RF19": "forfettario (art.1, c. 54-89, L. 190/2014)",
	"RF20": "regime transfrontaliero di Franchigia IVA (Direttiva UE 2020/285)",
}

var Esigibilita = map[string]string{
	"I": "immediata",
	"D": "differita",
	"S": "scissione dei pagamenti",
}

var TipiCassa = map[string]string{
	"TC01": "Cassa nazionale previdenza e assistenza avvocati e procuratori legali",
	"TC02": "Cassa previdenza dottori commercialisti",
	"TC03": "Cassa previdenza e assistenza geometri",
	"TC04": "Cassa nazionale previdenza e assistenza ingegneri e architetti liberi professionisti",
	"TC05": "Cassa nazionale del notariato",
	"TC06": "Cassa nazionale previdenza e assistenza ragionieri e periti commerciali",
	"TC07": "Ente nazionale assistenza agenti e rappresentanti di commercio (ENASARCO)",
	"TC08": "Ente nazionale previdenza e assistenza consulenti del lavoro (ENPACL)",
	"TC09": "Ente nazionale previdenza e assistenza medici (ENPAM)",
	"TC10": "Ente nazionale previdenza e assistenza farmacisti (ENPAF)",
	"TC11": "Ente nazionale previdenza e assistenza veterinari (ENPAV)",
	"TC12": "Ente nazionale previdenza e assistenza impiegati dell'agricoltura (ENPAIA)",
	"TC13": "Fondo previdenza impiegati imprese di spedizione e agenzie marittime",
	"TC14": "Istituto nazionale previdenza giornalisti italiani (INPGI)",
	"TC15": "Opera nazionale assistenza orfani sanitari italiani (ONAOSI)",
	"TC16": "Cassa autonoma assistenza integrativa giornalisti italiani (CASAGIT)",
	"TC17": "Ente previdenza periti industriali e periti industriali laureati (EPPI)",
	"TC18": "Ente previdenza e assistenza pluricategoriale (EPAP)",
	"TC19": "Ente nazionale previdenza e assistenza biologi (ENPAB)",
	"TC20": "Ente nazionale previdenza e assistenza professione infermieristica (ENPAPI)",
	"TC21": "Ente nazionale previdenza e assistenza psicologi (ENPAP)",
	"TC22": "INPS",
}

var TipiRitenuta = map[string]string{
	"RT01": "ritenuta persone fisiche",
	"RT02": "ritenuta persone giuridiche",
	"RT03": "contributo INPS",
	"RT04": "contributo ENASARCO",
	"RT05": "contributo ENPAM",
	"RT06": "altro contributo previdenziale",
}

// Desc è "CODICE (descrizione)", o il codice da solo se non è noto.
func Desc(table map[string]string, code string) string {
	if d, ok := table[code]; ok && code != "" {
		return code + " (" + d + ")"
	}
	return code
}
