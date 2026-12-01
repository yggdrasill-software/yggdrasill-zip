package main

// Tekstene til «Del»-knappen, på alle 18 språk. Legges inn i translations ved oppstart.

var shareKeys = []string{"btnShare", "shareMail", "shareCopy", "shareCopied", "shareNoMail"}

var shareTexts = map[string][]string{
	"nb": {"Del  ▾", "Del med e-post, Teams og andre apper…", "Kopier fila (lim inn i e-post, chat eller mappe)", "Fila er kopiert. Lim den inn (Ctrl + V) i en e-post, en chat eller en mappe.", "Fant ikke noe e-postprogram som kan legge ved filer. Fila er kopiert i stedet: lim den inn (Ctrl + V) i e-posten."},
	"en": {"Share  ▾", "Share by email, Teams and other apps…", "Copy the file (paste into email, chat or a folder)", "The file has been copied. Paste it (Ctrl + V) into an email, a chat or a folder.", "No email program that can attach files was found. The file has been copied instead: paste it (Ctrl + V) into your email."},
	"sv": {"Dela  ▾", "Dela via e-post, Teams och andra appar…", "Kopiera filen (klistra in i e-post, chatt eller mapp)", "Filen har kopierats. Klistra in den (Ctrl + V) i ett e-postmeddelande, en chatt eller en mapp.", "Hittade inget e-postprogram som kan bifoga filer. Filen har kopierats i stället: klistra in den (Ctrl + V) i e-posten."},
	"da": {"Del  ▾", "Del via e-mail, Teams og andre apps…", "Kopiér filen (indsæt i e-mail, chat eller mappe)", "Filen er kopieret. Indsæt den (Ctrl + V) i en e-mail, en chat eller en mappe.", "Der blev ikke fundet noget e-mailprogram, der kan vedhæfte filer. Filen er kopieret i stedet: indsæt den (Ctrl + V) i e-mailen."},
	"fi": {"Jaa  ▾", "Jaa sähköpostilla, Teamsissa ja muissa sovelluksissa…", "Kopioi tiedosto (liitä sähköpostiin, chattiin tai kansioon)", "Tiedosto on kopioitu. Liitä se (Ctrl + V) sähköpostiin, chattiin tai kansioon.", "Liitteitä tukevaa sähköpostiohjelmaa ei löytynyt. Tiedosto kopioitiin sen sijaan: liitä se (Ctrl + V) sähköpostiin."},
	"de": {"Teilen  ▾", "Per E-Mail, Teams und andere Apps teilen…", "Datei kopieren (in E-Mail, Chat oder Ordner einfügen)", "Die Datei wurde kopiert. Fügen Sie sie (Strg + V) in eine E-Mail, einen Chat oder einen Ordner ein.", "Es wurde kein E-Mail-Programm gefunden, das Dateien anhängen kann. Die Datei wurde stattdessen kopiert: fügen Sie sie (Strg + V) in die E-Mail ein."},
	"fr": {"Partager  ▾", "Partager par e-mail, Teams et autres applis…", "Copier le fichier (coller dans un e-mail, un chat ou un dossier)", "Le fichier a été copié. Collez-le (Ctrl + V) dans un e-mail, un chat ou un dossier.", "Aucun programme de messagerie capable de joindre des fichiers n'a été trouvé. Le fichier a été copié à la place : collez-le (Ctrl + V) dans votre e-mail."},
	"es": {"Compartir  ▾", "Compartir por correo, Teams y otras apps…", "Copiar el archivo (pegar en correo, chat o carpeta)", "El archivo se ha copiado. Pégalo (Ctrl + V) en un correo, un chat o una carpeta.", "No se encontró ningún programa de correo que pueda adjuntar archivos. El archivo se ha copiado: pégalo (Ctrl + V) en el correo."},
	"pt": {"Compartilhar  ▾", "Compartilhar por e-mail, Teams e outros apps…", "Copiar o arquivo (colar em e-mail, chat ou pasta)", "O arquivo foi copiado. Cole-o (Ctrl + V) em um e-mail, um chat ou uma pasta.", "Nenhum programa de e-mail capaz de anexar arquivos foi encontrado. O arquivo foi copiado: cole-o (Ctrl + V) no e-mail."},
	"it": {"Condividi  ▾", "Condividi via e-mail, Teams e altre app…", "Copia il file (incolla in e-mail, chat o cartella)", "Il file è stato copiato. Incollalo (Ctrl + V) in un'e-mail, una chat o una cartella.", "Non è stato trovato un programma di posta in grado di allegare file. Il file è stato copiato: incollalo (Ctrl + V) nell'e-mail."},
	"nl": {"Delen  ▾", "Delen via e-mail, Teams en andere apps…", "Bestand kopiëren (plakken in e-mail, chat of map)", "Het bestand is gekopieerd. Plak het (Ctrl + V) in een e-mail, een chat of een map.", "Er is geen e-mailprogramma gevonden dat bijlagen kan toevoegen. Het bestand is gekopieerd: plak het (Ctrl + V) in de e-mail."},
	"pl": {"Udostępnij  ▾", "Udostępnij e-mailem, w Teams i innych aplikacjach…", "Kopiuj plik (wklej do e-maila, czatu lub folderu)", "Plik został skopiowany. Wklej go (Ctrl + V) do e-maila, czatu lub folderu.", "Nie znaleziono programu pocztowego, który dołącza pliki. Plik został skopiowany: wklej go (Ctrl + V) do e-maila."},
	"tr": {"Paylaş  ▾", "E-posta, Teams ve diğer uygulamalarla paylaş…", "Dosyayı kopyala (e-postaya, sohbete veya klasöre yapıştır)", "Dosya kopyalandı. E-postaya, sohbete veya bir klasöre yapıştırın (Ctrl + V).", "Dosya ekleyebilen bir e-posta programı bulunamadı. Bunun yerine dosya kopyalandı: e-postaya yapıştırın (Ctrl + V)."},
	"uk": {"Поділитися  ▾", "Поділитися поштою, у Teams та інших програмах…", "Копіювати файл (вставити в лист, чат або папку)", "Файл скопійовано. Вставте його (Ctrl + V) у лист, чат або папку.", "Не знайдено поштової програми, яка може додавати вкладення. Файл скопійовано: вставте його (Ctrl + V) у лист."},
	"ru": {"Поделиться  ▾", "Поделиться по почте, в Teams и других приложениях…", "Копировать файл (вставить в письмо, чат или папку)", "Файл скопирован. Вставьте его (Ctrl + V) в письмо, чат или папку.", "Не найдена почтовая программа, которая может добавлять вложения. Файл скопирован: вставьте его (Ctrl + V) в письмо."},
	"zh": {"分享  ▾", "通过邮件、Teams 和其他应用分享…", "复制文件（粘贴到邮件、聊天或文件夹）", "文件已复制。可将其粘贴（Ctrl + V）到邮件、聊天或文件夹中。", "找不到可以添加附件的邮件程序。已改为复制文件：请将其粘贴（Ctrl + V）到邮件中。"},
	"ja": {"共有  ▾", "メール、Teams、その他のアプリで共有…", "ファイルをコピー（メール、チャット、フォルダーに貼り付け）", "ファイルをコピーしました。メール、チャット、フォルダーに貼り付けてください（Ctrl + V）。", "ファイルを添付できるメールプログラムが見つかりません。代わりにファイルをコピーしました。メールに貼り付けてください（Ctrl + V）。"},
	"ko": {"공유  ▾", "이메일, Teams 및 다른 앱으로 공유…", "파일 복사(이메일, 채팅, 폴더에 붙여넣기)", "파일이 복사되었습니다. 이메일, 채팅 또는 폴더에 붙여넣으세요(Ctrl + V).", "파일을 첨부할 수 있는 이메일 프로그램을 찾지 못했습니다. 대신 파일을 복사했습니다. 이메일에 붙여넣으세요(Ctrl + V)."},
}

func init() {
	for lang, v := range shareTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range shareKeys {
			translations[lang][k] = v[i]
		}
	}
}
