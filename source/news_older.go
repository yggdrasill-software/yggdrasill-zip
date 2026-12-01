package main

// Endringsloggen for tidligere publiserte versjoner av Yggdrasill Zip, på alle 18 språk
// (vises i «Hva er nytt – alle versjoner»). Rekkefølge: 1.6, 1.5.

var oldNewsKeys = []string{"news.v16", "news.v15"}

var oldNewsTexts = map[string][]string{
	"nb": {"• Lag 7z-arkiver (ofte mye mindre enn zip), også med passord og delt opp i flere deler.\n• Pakk ut tar, tar.gz, tar.bz2, tar.xz og tar.zst, og enkeltfiler som .gz, .bz2, .xz og .zst.\n• Zip-passord med æ, ø og å virker nå også i 7-Zip.\n• Åpne PDF-er i Yggdrasill PDF, og nytt Om-vindu.",
		"• Første versjon: pakk filer og mapper til zip, og pakk ut zip, 7z og rar (også med passord og i flere deler).\n• Se hva som er inni et arkiv, og pakk ut bare det du vil.\n• Passord (AES-256) og oppdeling av store zip-filer.\n• Høyreklikk-meny i Utforsker, 18 språk og lys/mørk modus."},
	"en": {"• Create 7z archives (often much smaller than zip), also with a password and split into parts.\n• Extract tar, tar.gz, tar.bz2, tar.xz and tar.zst, and single files such as .gz, .bz2, .xz and .zst.\n• Zip passwords with letters like æ, ø and å now also work in 7-Zip.\n• Open PDFs in Yggdrasill PDF, and a new About window.",
		"• First version: zip files and folders, and extract zip, 7z and rar (also with passwords and in several parts).\n• See what is inside an archive, and extract only what you want.\n• Passwords (AES-256) and splitting large zip files.\n• Explorer right-click menu, 18 languages and light/dark mode."},
	"sv": {"• Skapa 7z-arkiv (ofta mycket mindre än zip), även med lösenord och uppdelade i flera delar.\n• Packa upp tar, tar.gz, tar.bz2, tar.xz och tar.zst, och enskilda filer som .gz, .bz2, .xz och .zst.\n• Zip-lösenord med tecken som æ, ø och å fungerar nu även i 7-Zip.\n• Öppna PDF-filer i Yggdrasill PDF, och ett nytt Om-fönster.",
		"• Första versionen: packa filer och mappar till zip, och packa upp zip, 7z och rar (även med lösenord och i flera delar).\n• Se vad som finns i ett arkiv och packa upp bara det du vill.\n• Lösenord (AES-256) och uppdelning av stora zip-filer.\n• Högerklicksmeny i Utforskaren, 18 språk och ljust/mörkt läge."},
	"da": {"• Lav 7z-arkiver (ofte meget mindre end zip), også med adgangskode og delt op i flere dele.\n• Pak tar, tar.gz, tar.bz2, tar.xz og tar.zst ud, og enkeltfiler som .gz, .bz2, .xz og .zst.\n• Zip-adgangskoder med æ, ø og å virker nu også i 7-Zip.\n• Åbn PDF'er i Yggdrasill PDF, og et nyt Om-vindue.",
		"• Første version: pak filer og mapper til zip, og pak zip, 7z og rar ud (også med adgangskode og i flere dele).\n• Se, hvad der er inde i et arkiv, og pak kun det ud, du vil.\n• Adgangskoder (AES-256) og opdeling af store zip-filer.\n• Højrekliksmenu i Stifinder, 18 sprog og lys/mørk tilstand."},
	"fi": {"• Luo 7z-arkistoja (usein paljon zipiä pienempiä), myös salasanalla ja osiin jaettuina.\n• Pura tar-, tar.gz-, tar.bz2-, tar.xz- ja tar.zst-arkistot sekä yksittäiset .gz-, .bz2-, .xz- ja .zst-tiedostot.\n• Zip-salasanat, joissa on kirjaimia kuten æ, ø ja å, toimivat nyt myös 7-Zipissä.\n• Avaa PDF-tiedostot Yggdrasill PDF:ssä, ja uusi Tietoja-ikkuna.",
		"• Ensimmäinen versio: pakkaa tiedostoja ja kansioita zip-muotoon ja pura zip-, 7z- ja rar-arkistoja (myös salasanalla ja useassa osassa).\n• Katso, mitä arkiston sisällä on, ja pura vain haluamasi.\n• Salasanat (AES-256) ja suurten zip-tiedostojen jakaminen osiin.\n• Resurssienhallinnan hiiren kakkospainikkeen valikko, 18 kieltä sekä vaalea ja tumma tila."},
	"de": {"• 7z-Archive erstellen (oft viel kleiner als zip), auch mit Passwort und in Teile aufgeteilt.\n• tar, tar.gz, tar.bz2, tar.xz und tar.zst entpacken sowie einzelne Dateien wie .gz, .bz2, .xz und .zst.\n• Zip-Passwörter mit Zeichen wie æ, ø und å funktionieren jetzt auch in 7-Zip.\n• PDFs in Yggdrasill PDF öffnen, und ein neues Info-Fenster.",
		"• Erste Version: Dateien und Ordner zippen sowie zip, 7z und rar entpacken (auch mit Passwort und in mehreren Teilen).\n• Sehen, was in einem Archiv steckt, und nur das Gewünschte entpacken.\n• Passwörter (AES-256) und Aufteilen großer Zip-Dateien.\n• Rechtsklickmenü im Explorer, 18 Sprachen und heller/dunkler Modus."},
	"fr": {"• Créer des archives 7z (souvent bien plus petites que zip), aussi avec mot de passe et en plusieurs parties.\n• Extraire tar, tar.gz, tar.bz2, tar.xz et tar.zst, ainsi que des fichiers isolés comme .gz, .bz2, .xz et .zst.\n• Les mots de passe zip avec des lettres comme æ, ø et å fonctionnent désormais aussi dans 7-Zip.\n• Ouvrir les PDF dans Yggdrasill PDF, et une nouvelle fenêtre À propos.",
		"• Première version : compresser des fichiers et dossiers en zip, et extraire zip, 7z et rar (aussi avec mot de passe et en plusieurs parties).\n• Voir le contenu d'une archive et n'extraire que ce que vous voulez.\n• Mots de passe (AES-256) et découpage des gros fichiers zip.\n• Menu contextuel de l'Explorateur, 18 langues et mode clair/sombre."},
	"es": {"• Crear archivos 7z (a menudo mucho más pequeños que zip), también con contraseña y divididos en partes.\n• Extraer tar, tar.gz, tar.bz2, tar.xz y tar.zst, y archivos sueltos como .gz, .bz2, .xz y .zst.\n• Las contraseñas zip con letras como æ, ø y å ahora también funcionan en 7-Zip.\n• Abrir PDF en Yggdrasill PDF, y una nueva ventana Acerca de.",
		"• Primera versión: comprimir archivos y carpetas en zip, y extraer zip, 7z y rar (también con contraseña y en varias partes).\n• Ver lo que hay dentro de un archivo comprimido y extraer solo lo que quieras.\n• Contraseñas (AES-256) y división de archivos zip grandes.\n• Menú contextual del Explorador, 18 idiomas y modo claro/oscuro."},
	"pt": {"• Criar arquivos 7z (muitas vezes bem menores que zip), também com senha e divididos em partes.\n• Extrair tar, tar.gz, tar.bz2, tar.xz e tar.zst, e arquivos avulsos como .gz, .bz2, .xz e .zst.\n• Senhas de zip com letras como æ, ø e å agora também funcionam no 7-Zip.\n• Abrir PDFs no Yggdrasill PDF, e uma nova janela Sobre.",
		"• Primeira versão: compactar arquivos e pastas em zip, e extrair zip, 7z e rar (também com senha e em várias partes).\n• Ver o que há dentro de um arquivo compactado e extrair só o que quiser.\n• Senhas (AES-256) e divisão de arquivos zip grandes.\n• Menu de clique direito no Explorador, 18 idiomas e modo claro/escuro."},
	"it": {"• Crea archivi 7z (spesso molto più piccoli dei zip), anche con password e divisi in parti.\n• Estrai tar, tar.gz, tar.bz2, tar.xz e tar.zst, e file singoli come .gz, .bz2, .xz e .zst.\n• Le password zip con lettere come æ, ø e å ora funzionano anche in 7-Zip.\n• Apri i PDF in Yggdrasill PDF, e una nuova finestra Informazioni.",
		"• Prima versione: comprimi file e cartelle in zip, ed estrai zip, 7z e rar (anche con password e in più parti).\n• Guarda cosa c'è in un archivio ed estrai solo ciò che vuoi.\n• Password (AES-256) e divisione dei file zip grandi.\n• Menu del tasto destro in Esplora file, 18 lingue e modalità chiara/scura."},
	"nl": {"• Maak 7z-archieven (vaak veel kleiner dan zip), ook met wachtwoord en opgesplitst in delen.\n• Pak tar, tar.gz, tar.bz2, tar.xz en tar.zst uit, en losse bestanden zoals .gz, .bz2, .xz en .zst.\n• Zip-wachtwoorden met letters als æ, ø en å werken nu ook in 7-Zip.\n• Open pdf's in Yggdrasill PDF, en een nieuw venster Over.",
		"• Eerste versie: bestanden en mappen inpakken als zip, en zip, 7z en rar uitpakken (ook met wachtwoord en in meerdere delen).\n• Bekijk wat er in een archief zit en pak alleen uit wat je wilt.\n• Wachtwoorden (AES-256) en het opsplitsen van grote zip-bestanden.\n• Rechtermuisknopmenu in Verkenner, 18 talen en lichte/donkere modus."},
	"pl": {"• Tworzenie archiwów 7z (często dużo mniejszych niż zip), także z hasłem i podzielonych na części.\n• Rozpakowywanie tar, tar.gz, tar.bz2, tar.xz i tar.zst oraz pojedynczych plików .gz, .bz2, .xz i .zst.\n• Hasła zip z literami takimi jak æ, ø i å działają teraz także w 7-Zip.\n• Otwieranie plików PDF w Yggdrasill PDF i nowe okno O programie.",
		"• Pierwsza wersja: pakowanie plików i folderów do zip oraz rozpakowywanie zip, 7z i rar (także z hasłem i w wielu częściach).\n• Podgląd zawartości archiwum i rozpakowanie tylko tego, czego chcesz.\n• Hasła (AES-256) i dzielenie dużych plików zip.\n• Menu prawego przycisku w Eksploratorze, 18 języków i tryb jasny/ciemny."},
	"tr": {"• 7z arşivleri oluşturun (genellikle zip'ten çok daha küçük), parolalı ve parçalara bölünmüş olarak da.\n• tar, tar.gz, tar.bz2, tar.xz ve tar.zst ile .gz, .bz2, .xz ve .zst gibi tek dosyaları çıkarın.\n• æ, ø ve å gibi harfler içeren zip parolaları artık 7-Zip'te de çalışır.\n• PDF'leri Yggdrasill PDF'de açın, ve yeni Hakkında penceresi.",
		"• İlk sürüm: dosya ve klasörleri zip'leyin; zip, 7z ve rar arşivlerini çıkarın (parolalı ve çok parçalı olanlar da).\n• Bir arşivin içinde ne olduğunu görün ve yalnızca istediğinizi çıkarın.\n• Parolalar (AES-256) ve büyük zip dosyalarını bölme.\n• Gezgin sağ tık menüsü, 18 dil ve açık/koyu mod."},
	"uk": {"• Створення архівів 7z (часто значно менших за zip), також із паролем і поділених на частини.\n• Розпакування tar, tar.gz, tar.bz2, tar.xz і tar.zst та окремих файлів .gz, .bz2, .xz і .zst.\n• Паролі zip з літерами на кшталт æ, ø і å тепер працюють і в 7-Zip.\n• Відкриття PDF у Yggdrasill PDF і нове вікно «Про програму».",
		"• Перша версія: пакування файлів і папок у zip, розпакування zip, 7z і rar (також із паролем і з кількох частин).\n• Перегляд вмісту архіву й розпакування лише потрібного.\n• Паролі (AES-256) і поділ великих zip-файлів.\n• Меню правої кнопки в Провіднику, 18 мов і світлий/темний режим."},
	"ru": {"• Создание архивов 7z (часто намного меньше zip), в том числе с паролем и разбитых на части.\n• Распаковка tar, tar.gz, tar.bz2, tar.xz и tar.zst, а также отдельных файлов .gz, .bz2, .xz и .zst.\n• Пароли zip с буквами вроде æ, ø и å теперь работают и в 7-Zip.\n• Открытие PDF в Yggdrasill PDF и новое окно «О программе».",
		"• Первая версия: упаковка файлов и папок в zip, распаковка zip, 7z и rar (в том числе с паролем и из нескольких частей).\n• Просмотр содержимого архива и распаковка только нужного.\n• Пароли (AES-256) и разбиение больших zip-файлов.\n• Меню правой кнопки в Проводнике, 18 языков и светлая/тёмная тема."},
	"zh": {"• 创建 7z 压缩包（通常比 zip 小得多），也可设置密码和分卷。\n• 解压 tar、tar.gz、tar.bz2、tar.xz 和 tar.zst，以及 .gz、.bz2、.xz 和 .zst 等单个文件。\n• 含有 æ、ø、å 等字母的 zip 密码现在也能在 7-Zip 中使用。\n• 在 Yggdrasill PDF 中打开 PDF，以及新的“关于”窗口。",
		"• 第一个版本：将文件和文件夹打包为 zip，解压 zip、7z 和 rar（包括带密码和分卷的）。\n• 查看压缩包里有什么，只解压你需要的内容。\n• 密码（AES-256）和大 zip 文件分卷。\n• 资源管理器右键菜单、18 种语言和浅色/深色模式。"},
	"ja": {"• 7z アーカイブの作成（zip よりかなり小さくなることが多い）。パスワード付きや分割にも対応。\n• tar、tar.gz、tar.bz2、tar.xz、tar.zst のほか、.gz、.bz2、.xz、.zst などの単一ファイルを展開。\n• æ、ø、å などの文字を含む zip のパスワードが 7-Zip でも使えるようになりました。\n• PDF を Yggdrasill PDF で開けるように、そして新しいバージョン情報ウィンドウ。",
		"• 最初のバージョン: ファイルやフォルダーを zip に圧縮し、zip、7z、rar を展開（パスワード付きや分割にも対応）。\n• アーカイブの中身を見て、必要なものだけを展開。\n• パスワード（AES-256）と大きな zip ファイルの分割。\n• エクスプローラーの右クリック メニュー、18 言語、ライト/ダーク モード。"},
	"ko": {"• 7z 압축 파일 만들기(zip보다 훨씬 작은 경우가 많음), 암호 설정과 분할도 가능.\n• tar, tar.gz, tar.bz2, tar.xz, tar.zst 및 .gz, .bz2, .xz, .zst 같은 단일 파일 압축 풀기.\n• æ, ø, å 같은 문자가 들어간 zip 암호가 이제 7-Zip에서도 작동합니다.\n• Yggdrasill PDF에서 PDF 열기, 그리고 새 정보 창.",
		"• 첫 번째 버전: 파일과 폴더를 zip으로 압축하고 zip, 7z, rar 압축 풀기(암호가 있거나 여러 부분으로 된 것도).\n• 압축 파일 안의 내용을 보고 원하는 것만 풀기.\n• 암호(AES-256)와 큰 zip 파일 분할.\n• 탐색기 마우스 오른쪽 메뉴, 18개 언어, 밝은/어두운 모드."},
}

func init() {
	for lang, v := range oldNewsTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range oldNewsKeys {
			translations[lang][k] = v[i]
		}
	}
	for lang, v := range rollbackTexts { // rollback_texts.go (felles med Yggdrasill PDF)
		if translations[lang] == nil {
			continue
		}
		for i, k := range rollbackKeys {
			translations[lang][k] = v[i]
		}
	}
}
