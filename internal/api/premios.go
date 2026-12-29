package api

// FontePremios identifica a origem da lista: ela não vem da base automática.
const FontePremios = "Lista compilada para o aplicativo. A temporada 2025–26 foi conferida em nba.com e hoopsmatic.com; as anteriores passam por teste de participação do vencedor na temporada."

type PremioAno struct {
	Ano    int    `json:"ano"`
	MVP    string `json:"mvp"`
	DPOY   string `json:"dpoy"`
	ROY    string `json:"roy"`
	Sexto  string `json:"sexto"`
	MIP    string `json:"mip"`
	Finais string `json:"finais"`
}

var PremiosOficiais = []PremioAno{
	{2025, "Shai Gilgeous-Alexander", "Victor Wembanyama", "Cooper Flagg", "Keldon Johnson", "Nickeil Alexander-Walker", "Jalen Brunson"},
	{2024, "Shai Gilgeous-Alexander", "Evan Mobley", "Stephon Castle", "Payton Pritchard", "Dyson Daniels", "Shai Gilgeous-Alexander"},
	{2023, "Nikola Jokić", "Rudy Gobert", "Victor Wembanyama", "Naz Reid", "Tyrese Maxey", "Jaylen Brown"},
	{2022, "Joel Embiid", "Jaren Jackson Jr.", "Paolo Banchero", "Malcolm Brogdon", "Lauri Markkanen", "Nikola Jokić"},
	{2021, "Nikola Jokić", "Marcus Smart", "Scottie Barnes", "Tyler Herro", "Ja Morant", "Stephen Curry"},
	{2020, "Nikola Jokić", "Rudy Gobert", "LaMelo Ball", "Jordan Clarkson", "Julius Randle", "Giannis Antetokounmpo"},
	{2019, "Giannis Antetokounmpo", "Giannis Antetokounmpo", "Ja Morant", "Montrezl Harrell", "Brandon Ingram", "LeBron James"},
	{2018, "Giannis Antetokounmpo", "Rudy Gobert", "Luka Dončić", "Lou Williams", "Pascal Siakam", "Kawhi Leonard"},
	{2017, "James Harden", "Rudy Gobert", "Ben Simmons", "Lou Williams", "Victor Oladipo", "Kevin Durant"},
	{2016, "Russell Westbrook", "Draymond Green", "Malcolm Brogdon", "Eric Gordon", "Giannis Antetokounmpo", "Kevin Durant"},
	{2015, "Stephen Curry", "Kawhi Leonard", "Karl-Anthony Towns", "Jamal Crawford", "CJ McCollum", "LeBron James"},
	{2014, "Stephen Curry", "Kawhi Leonard", "Andrew Wiggins", "Lou Williams", "Jimmy Butler", "Andre Iguodala"},
	{2013, "Kevin Durant", "Joakim Noah", "Michael Carter-Williams", "Jamal Crawford", "Goran Dragić", "Kawhi Leonard"},
	{2012, "LeBron James", "Marc Gasol", "Damian Lillard", "JR Smith", "Paul George", "LeBron James"},
	{2011, "LeBron James", "Tyson Chandler", "Kyrie Irving", "James Harden", "Ryan Anderson", "LeBron James"},
	{2010, "Derrick Rose", "Dwight Howard", "Blake Griffin", "Lamar Odom", "Kevin Love", "Dirk Nowitzki"},
	{2009, "LeBron James", "Dwight Howard", "Tyreke Evans", "Jamal Crawford", "Aaron Brooks", "Kobe Bryant"},
	{2008, "LeBron James", "Dwight Howard", "Derrick Rose", "Jason Terry", "Danny Granger", "Kobe Bryant"},
	{2007, "Kobe Bryant", "Kevin Garnett", "Kevin Durant", "Manu Ginobili", "Hedo Turkoglu", "Paul Pierce"},
	{2006, "Dirk Nowitzki", "Marcus Camby", "Brandon Roy", "Leandro Barbosa", "Monta Ellis", "Tony Parker"},
	{2005, "Steve Nash", "Ben Wallace", "Chris Paul", "Mike Miller", "Boris Diaw", "Dwyane Wade"},
	{2004, "Steve Nash", "Ben Wallace", "Emeka Okafor", "Ben Gordon", "Bobby Simmons", "Tim Duncan"},
	{2003, "Kevin Garnett", "Ron Artest", "LeBron James", "Antawn Jamison", "Zach Randolph", "Chauncey Billups"},
	{2002, "Tim Duncan", "Ben Wallace", "Amar'e Stoudemire", "Bobby Jackson", "Gilbert Arenas", "Tim Duncan"},
	{2001, "Tim Duncan", "Ben Wallace", "Pau Gasol", "Corliss Williamson", "Jermaine O'Neal", "Shaquille O'Neal"},
	{2000, "Allen Iverson", "Dikembe Mutombo", "Mike Miller", "Aaron McKie", "Tracy McGrady", "Shaquille O'Neal"},
	{1999, "Shaquille O'Neal", "Alonzo Mourning", "Elton Brand / Steve Francis", "Rodney Rogers", "Jalen Rose", "Shaquille O'Neal"},
	{1998, "Karl Malone", "Alonzo Mourning", "Vince Carter", "Darrell Armstrong", "Darrell Armstrong", "Tim Duncan"},
	{1997, "Michael Jordan", "Dikembe Mutombo", "Tim Duncan", "Danny Manning", "Alan Henderson", "Michael Jordan"},
	{1996, "Karl Malone", "Dikembe Mutombo", "Allen Iverson", "John Starks", "Isaac Austin", "Michael Jordan"},
}

// limiteTrocas traz as datas-limite de trocas conhecidas. Ausência na lista
// aparece como "não informada".
var limiteTrocas = map[int]string{2025: "2026-02-05", 2024: "2025-02-06", 2023: "2024-02-08", 2022: "2023-02-09", 2021: "2022-02-10", 2020: "2021-03-25", 2019: "2020-02-06", 2018: "2019-02-07",
	2017: "2018-02-08", 2016: "2017-02-23", 2015: "2016-02-18", 2014: "2015-02-19", 2013: "2014-02-20", 2012: "2013-02-21", 2011: "2012-03-15", 2010: "2011-02-24", 2009: "2010-02-18",
	2008: "2009-02-19", 2007: "2008-02-21", 2006: "2007-02-22", 2005: "2006-02-23", 2004: "2005-02-24", 2003: "2004-02-19", 2002: "2003-02-20", 2001: "2002-02-21", 2000: "2001-02-22"}
