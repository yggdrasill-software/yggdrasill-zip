package main

// Tekstene til sikkerhetsvernet (security.go), på alle 18 språk.
// Legges inn i translations ved oppstart.

var securityTexts = map[string]map[string]string{
	"en": {
		"yes":         "Yes",
		"no":          "No",
		"errBomb":     "%s was not extracted: it would become far too large or contain far too many files compared to its size. It is probably damaged, or a so-called «zip bomb» made to fill up the disk.",
		"openRunWarn": "%s is a program or script. Programs from archives can be harmful.\n\nOnly open it if you trust where the file came from. Open it?",
	},
	"nb": {
		"yes":         "Ja",
		"no":          "Nei",
		"errBomb":     "%s ble ikke pakket ut: den ville blitt altfor stor eller inneholdt altfor mange filer i forhold til størrelsen. Den er trolig skadet, eller en såkalt «zip-bombe» laget for å fylle opp disken.",
		"openRunWarn": "%s er et program eller skript. Programmer fra arkiver kan være skadelige.\n\nÅpne det bare hvis du stoler på hvor fila kommer fra. Vil du åpne det?",
	},
	"sv": {
		"yes":         "Ja",
		"no":          "Nej",
		"errBomb":     "%s packades inte upp: den skulle bli alldeles för stor eller innehålla alldeles för många filer i förhållande till sin storlek. Den är troligen skadad, eller en så kallad «zip-bomb» gjord för att fylla disken.",
		"openRunWarn": "%s är ett program eller skript. Program från arkiv kan vara skadliga.\n\nÖppna det bara om du litar på var filen kommer ifrån. Vill du öppna det?",
	},
	"da": {
		"yes":         "Ja",
		"no":          "Nej",
		"errBomb":     "%s blev ikke pakket ud: den ville blive alt for stor eller indeholde alt for mange filer i forhold til sin størrelse. Den er sandsynligvis beskadiget, eller en såkaldt «zip-bombe» lavet til at fylde disken op.",
		"openRunWarn": "%s er et program eller script. Programmer fra arkiver kan være skadelige.\n\nÅbn det kun, hvis du stoler på, hvor filen kommer fra. Vil du åbne det?",
	},
	"fi": {
		"yes":         "Kyllä",
		"no":          "Ei",
		"errBomb":     "Tiedostoa %s ei purettu: se kasvaisi aivan liian suureksi tai sisältäisi aivan liian monta tiedostoa kokoonsa nähden. Se on luultavasti vioittunut tai niin sanottu «zip-pommi», joka on tehty täyttämään levy.",
		"openRunWarn": "%s on ohjelma tai komentosarja. Arkistoista peräisin olevat ohjelmat voivat olla haitallisia.\n\nAvaa se vain, jos luotat tiedoston lähteeseen. Avataanko?",
	},
	"de": {
		"yes":         "Ja",
		"no":          "Nein",
		"errBomb":     "%s wurde nicht entpackt: Es würde im Verhältnis zu seiner Größe viel zu groß werden oder viel zu viele Dateien enthalten. Es ist wahrscheinlich beschädigt oder eine sogenannte «Zip-Bombe», die die Festplatte füllen soll.",
		"openRunWarn": "%s ist ein Programm oder Skript. Programme aus Archiven können schädlich sein.\n\nÖffnen Sie es nur, wenn Sie der Herkunft der Datei vertrauen. Öffnen?",
	},
	"fr": {
		"yes":         "Oui",
		"no":          "Non",
		"errBomb":     "%s n'a pas été extrait : il deviendrait beaucoup trop volumineux ou contiendrait beaucoup trop de fichiers par rapport à sa taille. Il est probablement endommagé, ou il s'agit d'une « bombe zip » conçue pour remplir le disque.",
		"openRunWarn": "%s est un programme ou un script. Les programmes provenant d'archives peuvent être dangereux.\n\nNe l'ouvrez que si vous faites confiance à la provenance du fichier. L'ouvrir ?",
	},
	"es": {
		"yes":         "Sí",
		"no":          "No",
		"errBomb":     "%s no se extrajo: sería demasiado grande o tendría demasiados archivos en comparación con su tamaño. Probablemente está dañado o es una «bomba zip» hecha para llenar el disco.",
		"openRunWarn": "%s es un programa o script. Los programas de archivos comprimidos pueden ser peligrosos.\n\nÁbralo solo si confía en el origen del archivo. ¿Abrirlo?",
	},
	"pt": {
		"yes":         "Sim",
		"no":          "Não",
		"errBomb":     "%s não foi extraído: ficaria grande demais ou teria arquivos demais em relação ao seu tamanho. Provavelmente está danificado ou é uma «bomba zip» feita para encher o disco.",
		"openRunWarn": "%s é um programa ou script. Programas de arquivos compactados podem ser perigosos.\n\nAbra-o somente se você confia na origem do arquivo. Abrir?",
	},
	"it": {
		"yes":         "Sì",
		"no":          "No",
		"errBomb":     "%s non è stato estratto: diventerebbe troppo grande o conterrebbe troppi file rispetto alle sue dimensioni. Probabilmente è danneggiato, oppure è una cosiddetta «zip bomb» creata per riempire il disco.",
		"openRunWarn": "%s è un programma o uno script. I programmi provenienti da archivi possono essere dannosi.\n\nAprilo solo se ti fidi della provenienza del file. Aprirlo?",
	},
	"nl": {
		"yes":         "Ja",
		"no":          "Nee",
		"errBomb":     "%s is niet uitgepakt: het zou veel te groot worden of veel te veel bestanden bevatten in verhouding tot de grootte. Het is waarschijnlijk beschadigd, of een zogenaamde «zipbom» die de schijf moet vullen.",
		"openRunWarn": "%s is een programma of script. Programma's uit archieven kunnen schadelijk zijn.\n\nOpen het alleen als u de herkomst van het bestand vertrouwt. Openen?",
	},
	"pl": {
		"yes":         "Tak",
		"no":          "Nie",
		"errBomb":     "Nie rozpakowano %s: w stosunku do swojego rozmiaru stałby się o wiele za duży lub zawierałby o wiele za dużo plików. Prawdopodobnie jest uszkodzony albo jest to tzw. «bomba zip», która ma zapełnić dysk.",
		"openRunWarn": "%s to program lub skrypt. Programy z archiwów mogą być szkodliwe.\n\nOtwórz go tylko wtedy, gdy ufasz źródłu pliku. Otworzyć?",
	},
	"tr": {
		"yes":         "Evet",
		"no":          "Hayır",
		"errBomb":     "%s açılmadı: boyutuna göre çok fazla büyüyecek veya çok fazla dosya içerecekti. Muhtemelen hasarlı ya da diski doldurmak için yapılmış bir «zip bombası».",
		"openRunWarn": "%s bir program veya betik. Arşivlerden gelen programlar zararlı olabilir.\n\nYalnızca dosyanın kaynağına güveniyorsanız açın. Açılsın mı?",
	},
	"uk": {
		"yes":         "Так",
		"no":          "Ні",
		"errBomb":     "%s не розпаковано: порівняно з розміром він став би надто великим або містив би надто багато файлів. Імовірно, він пошкоджений або це так звана «zip-бомба», створена, щоб заповнити диск.",
		"openRunWarn": "%s — це програма або скрипт. Програми з архівів можуть бути шкідливими.\n\nВідкривайте лише тоді, коли довіряєте джерелу файлу. Відкрити?",
	},
	"ru": {
		"yes":         "Да",
		"no":          "Нет",
		"errBomb":     "%s не распакован: по сравнению с размером он стал бы слишком большим или содержал бы слишком много файлов. Вероятно, он повреждён или это так называемая «zip-бомба», созданная, чтобы заполнить диск.",
		"openRunWarn": "%s — это программа или скрипт. Программы из архивов могут быть вредоносными.\n\nОткрывайте, только если доверяете источнику файла. Открыть?",
	},
	"zh": {
		"yes":         "是",
		"no":          "否",
		"errBomb":     "未解压 %s：与其大小相比，解压后会变得过大或包含过多文件。它可能已损坏，或是用来塞满磁盘的所谓“压缩炸弹”。",
		"openRunWarn": "%s 是程序或脚本。来自压缩包的程序可能有害。\n\n只有在信任文件来源时才打开。要打开吗？",
	},
	"ja": {
		"yes":         "はい",
		"no":          "いいえ",
		"errBomb":     "%s は展開されませんでした。サイズに比べて大きくなりすぎるか、ファイル数が多すぎます。破損しているか、ディスクを埋めるために作られた「zip爆弾」の可能性があります。",
		"openRunWarn": "%s はプログラムまたはスクリプトです。アーカイブ内のプログラムは有害な場合があります。\n\nファイルの入手元が信頼できる場合のみ開いてください。開きますか？",
	},
	"ko": {
		"yes":         "예",
		"no":          "아니요",
		"errBomb":     "%s의 압축을 풀지 않았습니다. 크기에 비해 지나치게 커지거나 파일이 지나치게 많아집니다. 손상되었거나 디스크를 가득 채우려고 만든 이른바 «zip 폭탄»일 수 있습니다.",
		"openRunWarn": "%s은(는) 프로그램 또는 스크립트입니다. 압축 파일 속 프로그램은 해로울 수 있습니다.\n\n파일 출처를 신뢰할 때만 여세요. 열까요?",
	},
}

func init() {
	for lang, texts := range securityTexts {
		if translations[lang] == nil {
			continue
		}
		for k, v := range texts {
			translations[lang][k] = v
		}
	}
}
