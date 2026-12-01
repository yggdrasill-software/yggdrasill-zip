package main

// Vennlig forklaring når noen prøver å lage en RAR-fil, på alle 18 språk.
// Rekkefølge: forklaring + spørsmål (%s = zip eller 7z), WinRAR finnes, WinRAR finnes ikke.

var rarKeys = []string{"rarCreateInfo", "rarHasWinrar", "rarNoWinrar"}

var rarTexts = map[string][]string{
	"nb": {"RAR-filer kan ikke lages her. RAR-formatet eies av WinRAR, og bare WinRAR har lov til å lage RAR-filer (det gjelder alle andre programmer, også 7-Zip). Du kan fortsatt pakke ut RAR-filer her.\n\nFor de fleste fungerer zip og 7z like godt. Vil du lage en %s-fil i stedet?",
		"WinRAR finnes på denne PC-en. Vil du likevel ha RAR: høyreklikk filene i Utforsker og velg «Legg til i arkiv…».",
		"Trenger du likevel RAR, kan WinRAR lastes ned fra win-rar.com."},
	"en": {"RAR files can't be created here. The RAR format is owned by WinRAR, and only WinRAR may create RAR files (this applies to all other programs, including 7-Zip). You can still extract RAR files here.\n\nFor most people, zip and 7z work just as well. Do you want to create a %s file instead?",
		"WinRAR is installed on this PC. If you still want RAR: right-click the files in Explorer and choose “Add to archive…”.",
		"If you still need RAR, WinRAR can be downloaded from win-rar.com."},
	"sv": {"RAR-filer kan inte skapas här. RAR-formatet ägs av WinRAR, och bara WinRAR får skapa RAR-filer (det gäller alla andra program, även 7-Zip). Du kan fortfarande packa upp RAR-filer här.\n\nFör de flesta fungerar zip och 7z lika bra. Vill du skapa en %s-fil i stället?",
		"WinRAR finns på den här datorn. Vill du ändå ha RAR: högerklicka på filerna i Utforskaren och välj ”Lägg till i arkiv…”.",
		"Behöver du ändå RAR kan WinRAR laddas ned från win-rar.com."},
	"da": {"RAR-filer kan ikke laves her. RAR-formatet ejes af WinRAR, og kun WinRAR må lave RAR-filer (det gælder alle andre programmer, også 7-Zip). Du kan stadig pakke RAR-filer ud her.\n\nFor de fleste virker zip og 7z lige så godt. Vil du lave en %s-fil i stedet?",
		"WinRAR findes på denne pc. Vil du alligevel have RAR: højreklik på filerne i Stifinder, og vælg »Føj til arkiv…«.",
		"Har du alligevel brug for RAR, kan WinRAR hentes fra win-rar.com."},
	"fi": {"RAR-tiedostoja ei voi luoda täällä. RAR-muodon omistaa WinRAR, ja vain WinRAR saa luoda RAR-tiedostoja (tämä koskee kaikkia muita ohjelmia, myös 7-Zipiä). RAR-tiedostoja voit silti purkaa täällä.\n\nUseimmille zip ja 7z toimivat yhtä hyvin. Haluatko luoda %s-tiedoston sen sijaan?",
		"WinRAR on asennettu tähän tietokoneeseen. Jos haluat silti RAR-tiedoston: napsauta tiedostoja hiiren kakkospainikkeella Resurssienhallinnassa ja valitse ”Lisää arkistoon…”.",
		"Jos tarvitset silti RAR-tiedoston, WinRARin voi ladata osoitteesta win-rar.com."},
	"de": {"RAR-Dateien können hier nicht erstellt werden. Das RAR-Format gehört WinRAR, und nur WinRAR darf RAR-Dateien erstellen (das gilt für alle anderen Programme, auch 7-Zip). RAR-Dateien entpacken können Sie hier weiterhin.\n\nFür die meisten funktionieren zip und 7z genauso gut. Möchten Sie stattdessen eine %s-Datei erstellen?",
		"WinRAR ist auf diesem PC installiert. Wenn Sie trotzdem RAR möchten: Klicken Sie die Dateien im Explorer mit der rechten Maustaste an und wählen Sie „Zum Archiv hinzufügen…“.",
		"Wenn Sie trotzdem RAR brauchen, können Sie WinRAR von win-rar.com herunterladen."},
	"fr": {"Les fichiers RAR ne peuvent pas être créés ici. Le format RAR appartient à WinRAR, et seul WinRAR a le droit de créer des fichiers RAR (c'est le cas pour tous les autres programmes, 7-Zip compris). Vous pouvez toujours extraire des fichiers RAR ici.\n\nPour la plupart des usages, zip et 7z conviennent tout aussi bien. Voulez-vous créer un fichier %s à la place ?",
		"WinRAR est installé sur ce PC. Si vous voulez quand même du RAR : faites un clic droit sur les fichiers dans l'Explorateur et choisissez « Ajouter à l'archive… ».",
		"Si vous avez quand même besoin de RAR, WinRAR peut être téléchargé sur win-rar.com."},
	"es": {"Aquí no se pueden crear archivos RAR. El formato RAR pertenece a WinRAR, y solo WinRAR puede crear archivos RAR (esto vale para todos los demás programas, incluido 7-Zip). Aquí sí puedes extraer archivos RAR.\n\nPara la mayoría, zip y 7z funcionan igual de bien. ¿Quieres crear un archivo %s en su lugar?",
		"WinRAR está instalado en este PC. Si aun así quieres RAR: haz clic derecho en los archivos en el Explorador y elige «Añadir al archivo…».",
		"Si aun así necesitas RAR, puedes descargar WinRAR desde win-rar.com."},
	"pt": {"Não é possível criar arquivos RAR aqui. O formato RAR pertence ao WinRAR, e só o WinRAR pode criar arquivos RAR (isso vale para todos os outros programas, inclusive o 7-Zip). Você ainda pode extrair arquivos RAR aqui.\n\nPara a maioria, zip e 7z funcionam igualmente bem. Deseja criar um arquivo %s em vez disso?",
		"O WinRAR está instalado neste PC. Se ainda quiser RAR: clique com o botão direito nos arquivos no Explorador e escolha “Adicionar ao arquivo…”.",
		"Se ainda precisar de RAR, o WinRAR pode ser baixado em win-rar.com."},
	"it": {"Qui non si possono creare file RAR. Il formato RAR appartiene a WinRAR, e solo WinRAR può creare file RAR (vale per tutti gli altri programmi, anche 7-Zip). Qui puoi comunque estrarre i file RAR.\n\nPer la maggior parte delle persone zip e 7z vanno benissimo. Vuoi creare un file %s invece?",
		"WinRAR è installato su questo PC. Se vuoi comunque un RAR: fai clic destro sui file in Esplora file e scegli «Aggiungi all'archivio…».",
		"Se ti serve comunque un RAR, puoi scaricare WinRAR da win-rar.com."},
	"nl": {"RAR-bestanden kunnen hier niet worden gemaakt. Het RAR-formaat is van WinRAR, en alleen WinRAR mag RAR-bestanden maken (dat geldt voor alle andere programma's, ook 7-Zip). RAR-bestanden uitpakken kan hier wel.\n\nVoor de meeste mensen werken zip en 7z net zo goed. Wil je in plaats daarvan een %s-bestand maken?",
		"WinRAR is op deze pc geïnstalleerd. Wil je toch RAR: klik in Verkenner met de rechtermuisknop op de bestanden en kies ‘Toevoegen aan archief…’.",
		"Heb je toch RAR nodig, dan kun je WinRAR downloaden van win-rar.com."},
	"pl": {"Tutaj nie można tworzyć plików RAR. Format RAR należy do WinRAR i tylko WinRAR może tworzyć pliki RAR (dotyczy to wszystkich innych programów, także 7-Zip). Pliki RAR nadal możesz tu rozpakowywać.\n\nDla większości osób zip i 7z sprawdzają się równie dobrze. Czy chcesz zamiast tego utworzyć plik %s?",
		"WinRAR jest zainstalowany na tym komputerze. Jeśli mimo to chcesz RAR: kliknij pliki prawym przyciskiem w Eksploratorze i wybierz „Dodaj do archiwum…”.",
		"Jeśli mimo to potrzebujesz RAR, WinRAR można pobrać ze strony win-rar.com."},
	"tr": {"Burada RAR dosyası oluşturulamaz. RAR biçimi WinRAR'a aittir ve RAR dosyalarını yalnızca WinRAR oluşturabilir (bu, 7-Zip dahil diğer tüm programlar için geçerlidir). RAR dosyalarını burada yine de çıkarabilirsiniz.\n\nÇoğu kişi için zip ve 7z aynı derecede iyi çalışır. Bunun yerine bir %s dosyası oluşturmak ister misiniz?",
		"Bu bilgisayarda WinRAR yüklü. Yine de RAR istiyorsanız: Gezgin'de dosyalara sağ tıklayıp “Arşive ekle…” seçeneğini seçin.",
		"Yine de RAR gerekiyorsa WinRAR'ı win-rar.com adresinden indirebilirsiniz."},
	"uk": {"Тут не можна створювати RAR-файли. Формат RAR належить WinRAR, і лише WinRAR має право створювати RAR-файли (це стосується всіх інших програм, зокрема 7-Zip). Розпаковувати RAR-файли тут можна, як і раніше.\n\nДля більшості zip і 7z підходять так само добре. Створити натомість файл %s?",
		"WinRAR встановлено на цьому ПК. Якщо все ж потрібен RAR: клацніть файли правою кнопкою в Провіднику й виберіть «Додати до архіву…».",
		"Якщо все ж потрібен RAR, WinRAR можна завантажити з win-rar.com."},
	"ru": {"Здесь нельзя создавать RAR-файлы. Формат RAR принадлежит WinRAR, и только WinRAR может создавать RAR-файлы (это касается всех остальных программ, включая 7-Zip). Распаковывать RAR-файлы здесь можно, как и раньше.\n\nДля большинства zip и 7z подходят не хуже. Создать вместо этого файл %s?",
		"WinRAR установлен на этом ПК. Если всё же нужен RAR: щёлкните файлы правой кнопкой в Проводнике и выберите «Добавить в архив…».",
		"Если всё же нужен RAR, WinRAR можно скачать с win-rar.com."},
	"zh": {"这里不能创建 RAR 文件。RAR 格式归 WinRAR 所有，只有 WinRAR 才能创建 RAR 文件（所有其他程序都是如此，包括 7-Zip）。你仍然可以在这里解压 RAR 文件。\n\n对大多数人来说，zip 和 7z 同样好用。要改为创建 %s 文件吗？",
		"此电脑上已安装 WinRAR。如果仍想要 RAR：在资源管理器中右键单击文件，然后选择“添加到压缩文件…”。",
		"如果仍需要 RAR，可以从 win-rar.com 下载 WinRAR。"},
	"ja": {"ここでは RAR ファイルを作成できません。RAR 形式は WinRAR が所有しており、RAR ファイルを作成できるのは WinRAR だけです（7-Zip を含む他のすべてのプログラムも同じです）。RAR ファイルの展開はここでも引き続き行えます。\n\nほとんどの場合、zip や 7z で十分です。代わりに %s ファイルを作成しますか？",
		"この PC には WinRAR がインストールされています。それでも RAR が必要な場合は、エクスプローラーでファイルを右クリックし、「書庫に圧縮…」を選んでください。",
		"それでも RAR が必要な場合は、win-rar.com から WinRAR をダウンロードできます。"},
	"ko": {"여기서는 RAR 파일을 만들 수 없습니다. RAR 형식은 WinRAR 소유이며, RAR 파일은 WinRAR만 만들 수 있습니다(7-Zip을 포함한 다른 모든 프로그램도 마찬가지). RAR 파일 압축 풀기는 여기서도 계속 할 수 있습니다.\n\n대부분은 zip이나 7z로도 충분합니다. 대신 %s 파일을 만들까요?",
		"이 PC에 WinRAR가 설치되어 있습니다. 그래도 RAR가 필요하면 탐색기에서 파일을 마우스 오른쪽 단추로 클릭하고 '압축 파일에 추가…'를 선택하세요.",
		"그래도 RAR가 필요하면 win-rar.com에서 WinRAR를 내려받을 수 있습니다."},
}

func init() {
	for lang, v := range rarTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range rarKeys {
			translations[lang][k] = v[i]
		}
	}
}
