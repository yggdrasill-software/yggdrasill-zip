package main

// Tekstene til krasjrapportene, på alle 18 språk (samme som i Yggdrasill PDF).
// Rekkefølge: spørsmålet ved oppstart (%s = programnavn), overskrift i meldingen,
// linje i personvern-avsnittet i Om.

var crashKeys = []string{"crashAsk", "crashIntro", "aboutPrivacyCrash"}

var crashTexts = map[string][]string{
	"nb": {"%s stoppet uventet forrige gang. Vil du sende en feilrapport, så feilen kan rettes?\n\nRapporten inneholder bare tekniske detaljer om feilen (ingen filer, filnavn eller brukernavn). Du ser den før noe sendes.",
		"Feilrapport (programmet stoppet uventet):",
		"• Stopper programmet uventet, lagres en feilrapport bare på din PC. Neste gang spør programmet om du vil sende den, og du ser hva den inneholder først."},
	"en": {"%s stopped unexpectedly last time. Do you want to send an error report so the problem can be fixed?\n\nThe report only contains technical details about the error (no files, file names or user names). You will see it before anything is sent.",
		"Error report (the program stopped unexpectedly):",
		"• If the program stops unexpectedly, an error report is saved on your PC only. Next time the program asks whether you want to send it, and you see what it contains first."},
	"sv": {"%s stängdes oväntat förra gången. Vill du skicka en felrapport så att felet kan rättas?\n\nRapporten innehåller bara tekniska detaljer om felet (inga filer, filnamn eller användarnamn). Du ser den innan något skickas.",
		"Felrapport (programmet stängdes oväntat):",
		"• Om programmet stängs oväntat sparas en felrapport bara på din dator. Nästa gång frågar programmet om du vill skicka den, och du ser först vad den innehåller."},
	"da": {"%s stoppede uventet sidste gang. Vil du sende en fejlrapport, så fejlen kan rettes?\n\nRapporten indeholder kun tekniske detaljer om fejlen (ingen filer, filnavne eller brugernavne). Du ser den, før noget sendes.",
		"Fejlrapport (programmet stoppede uventet):",
		"• Hvis programmet stopper uventet, gemmes en fejlrapport kun på din pc. Næste gang spørger programmet, om du vil sende den, og du ser først, hvad den indeholder."},
	"fi": {"%s pysähtyi odottamatta viime kerralla. Haluatko lähettää virheraportin, jotta vika voidaan korjata?\n\nRaportti sisältää vain virheen tekniset tiedot (ei tiedostoja, tiedostonimiä tai käyttäjänimiä). Näet sen ennen kuin mitään lähetetään.",
		"Virheraportti (ohjelma pysähtyi odottamatta):",
		"• Jos ohjelma pysähtyy odottamatta, virheraportti tallennetaan vain tietokoneellesi. Seuraavalla kerralla ohjelma kysyy, haluatko lähettää sen, ja näet ensin sen sisällön."},
	"de": {"%s wurde beim letzten Mal unerwartet beendet. Möchten Sie einen Fehlerbericht senden, damit der Fehler behoben werden kann?\n\nDer Bericht enthält nur technische Details zum Fehler (keine Dateien, Dateinamen oder Benutzernamen). Sie sehen ihn, bevor etwas gesendet wird.",
		"Fehlerbericht (das Programm wurde unerwartet beendet):",
		"• Wird das Programm unerwartet beendet, wird ein Fehlerbericht nur auf Ihrem PC gespeichert. Beim nächsten Start fragt das Programm, ob Sie ihn senden möchten, und Sie sehen vorher, was er enthält."},
	"fr": {"%s s'est arrêté de façon inattendue la dernière fois. Voulez-vous envoyer un rapport d'erreur pour que le problème soit corrigé ?\n\nLe rapport ne contient que des détails techniques sur l'erreur (aucun fichier, nom de fichier ou nom d'utilisateur). Vous le verrez avant tout envoi.",
		"Rapport d'erreur (le programme s'est arrêté de façon inattendue) :",
		"• Si le programme s'arrête de façon inattendue, un rapport d'erreur est enregistré uniquement sur votre PC. La fois suivante, le programme vous demande si vous voulez l'envoyer, et vous voyez d'abord ce qu'il contient."},
	"es": {"%s se cerró inesperadamente la última vez. ¿Quieres enviar un informe de error para que se pueda corregir?\n\nEl informe solo contiene detalles técnicos del error (ningún archivo, nombre de archivo ni nombre de usuario). Lo verás antes de que se envíe nada.",
		"Informe de error (el programa se cerró inesperadamente):",
		"• Si el programa se cierra inesperadamente, se guarda un informe de error solo en tu PC. La próxima vez, el programa te pregunta si quieres enviarlo y primero ves lo que contiene."},
	"pt": {"%s parou inesperadamente da última vez. Quer enviar um relatório de erro para que o problema seja corrigido?\n\nO relatório contém apenas detalhes técnicos do erro (nenhum arquivo, nome de arquivo ou nome de usuário). Você o verá antes de qualquer envio.",
		"Relatório de erro (o programa parou inesperadamente):",
		"• Se o programa parar inesperadamente, um relatório de erro é salvo só no seu PC. Na próxima vez, o programa pergunta se você quer enviá-lo, e você vê primeiro o que ele contém."},
	"it": {"%s si è chiuso inaspettatamente l'ultima volta. Vuoi inviare una segnalazione d'errore per poterlo correggere?\n\nLa segnalazione contiene solo dettagli tecnici sull'errore (nessun file, nome di file o nome utente). La vedrai prima che venga inviato qualcosa.",
		"Segnalazione d'errore (il programma si è chiuso inaspettatamente):",
		"• Se il programma si chiude inaspettatamente, una segnalazione d'errore viene salvata solo sul tuo PC. La volta successiva il programma ti chiede se vuoi inviarla, e prima vedi cosa contiene."},
	"nl": {"%s is de vorige keer onverwacht gestopt. Wil je een foutrapport sturen zodat de fout kan worden verholpen?\n\nHet rapport bevat alleen technische details over de fout (geen bestanden, bestandsnamen of gebruikersnamen). Je ziet het voordat er iets wordt verzonden.",
		"Foutrapport (het programma stopte onverwacht):",
		"• Als het programma onverwacht stopt, wordt een foutrapport alleen op je pc opgeslagen. De volgende keer vraagt het programma of je het wilt versturen, en zie je eerst wat erin staat."},
	"pl": {"%s nieoczekiwanie zakończył działanie ostatnim razem. Czy chcesz wysłać raport o błędzie, aby można go było naprawić?\n\nRaport zawiera tylko techniczne szczegóły błędu (bez plików, nazw plików i nazw użytkowników). Zobaczysz go, zanim cokolwiek zostanie wysłane.",
		"Raport o błędzie (program nieoczekiwanie zakończył działanie):",
		"• Jeśli program nieoczekiwanie zakończy działanie, raport o błędzie jest zapisywany tylko na Twoim komputerze. Następnym razem program zapyta, czy chcesz go wysłać, a najpierw zobaczysz jego treść."},
	"tr": {"%s geçen sefer beklenmedik şekilde kapandı. Sorunun düzeltilebilmesi için hata raporu göndermek ister misiniz?\n\nRapor yalnızca hatayla ilgili teknik ayrıntılar içerir (dosya, dosya adı veya kullanıcı adı yok). Bir şey gönderilmeden önce raporu görürsünüz.",
		"Hata raporu (program beklenmedik şekilde kapandı):",
		"• Program beklenmedik şekilde kapanırsa, hata raporu yalnızca bilgisayarınıza kaydedilir. Bir dahaki sefere program göndermek isteyip istemediğinizi sorar ve önce içeriğini görürsünüz."},
	"uk": {"%s минулого разу несподівано завершив роботу. Надіслати звіт про помилку, щоб її можна було виправити?\n\nЗвіт містить лише технічні подробиці помилки (без файлів, назв файлів чи імен користувачів). Ви побачите його до надсилання.",
		"Звіт про помилку (програма несподівано завершила роботу):",
		"• Якщо програма несподівано завершить роботу, звіт про помилку зберігається лише на вашому ПК. Наступного разу програма спитає, чи надіслати його, і спершу покаже його вміст."},
	"ru": {"%s в прошлый раз неожиданно завершился. Отправить отчёт об ошибке, чтобы её можно было исправить?\n\nОтчёт содержит только технические подробности ошибки (без файлов, имён файлов и имён пользователей). Вы увидите его до отправки.",
		"Отчёт об ошибке (программа неожиданно завершилась):",
		"• Если программа неожиданно завершится, отчёт об ошибке сохраняется только на вашем ПК. В следующий раз программа спросит, отправить ли его, и сначала покажет содержимое."},
	"zh": {"%s 上次意外停止。要发送错误报告以便修复问题吗？\n\n报告只包含有关错误的技术细节（不含文件、文件名或用户名）。发送前你会先看到它。",
		"错误报告（程序意外停止）：",
		"• 如果程序意外停止，错误报告只保存在你的电脑上。下次程序会询问你是否发送，并先让你查看内容。"},
	"ja": {"%s は前回予期せず終了しました。問題を修正できるよう、エラーレポートを送信しますか？\n\nレポートにはエラーの技術的な詳細だけが含まれます（ファイル、ファイル名、ユーザー名は含まれません）。送信前に内容を確認できます。",
		"エラーレポート（プログラムが予期せず終了しました）:",
		"• プログラムが予期せず終了した場合、エラーレポートはあなたの PC にのみ保存されます。次回起動時に送信するかどうかを尋ね、先に内容を確認できます。"},
	"ko": {"%s이(가) 지난번에 예기치 않게 종료되었습니다. 문제를 고칠 수 있도록 오류 보고서를 보내시겠습니까?\n\n보고서에는 오류에 대한 기술적 정보만 들어 있습니다(파일, 파일 이름, 사용자 이름 없음). 보내기 전에 내용을 볼 수 있습니다.",
		"오류 보고서(프로그램이 예기치 않게 종료됨):",
		"• 프로그램이 예기치 않게 종료되면 오류 보고서는 사용자 PC에만 저장됩니다. 다음에 프로그램이 보낼지 묻고, 먼저 내용을 보여 줍니다."},
}

func init() {
	for lang, v := range crashTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range crashKeys {
			translations[lang][k] = v[i]
		}
	}
}
