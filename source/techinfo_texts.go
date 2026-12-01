package main

// Tekstene til «Legg ved teknisk info» i tilbakemeldingsvinduet, på alle 18 språk
// (samme tekster som i Yggdrasill PDF). Rekkefølge: avkrysning, knapp,
// «dette sendes» (%s = alt som sendes), linje i personvern-avsnittet i Om.

var techKeys = []string{"fbTech", "fbTechShow", "fbTechWhat", "aboutPrivacyTech"}

var techTexts = map[string][]string{
	"nb": {"Legg ved teknisk info om PC-en (anbefales ved feil)", "Vis hva som sendes",
		"Dette sendes med meldingen:\n\n%s\n\nIngen navn, brukernavn, filnavn, mappenavn eller serienumre sendes.",
		"• Teknisk info om PC-en (prosessor, minne, skjermkort, skjerm og ledig diskplass) sendes bare hvis du selv huker av for det i tilbakemeldingsvinduet, og du kan se nøyaktig hva som sendes først."},
	"en": {"Include technical info about the PC (recommended for bugs)", "Show what is sent",
		"This is sent with your message:\n\n%s\n\nNo names, user names, file names, folder names or serial numbers are sent.",
		"• Technical info about the PC (processor, memory, graphics card, screen and free disk space) is only sent if you tick it yourself in the feedback window, and you can see exactly what is sent first."},
	"sv": {"Bifoga teknisk info om datorn (rekommenderas vid fel)", "Visa vad som skickas",
		"Detta skickas med meddelandet:\n\n%s\n\nInga namn, användarnamn, filnamn, mappnamn eller serienummer skickas.",
		"• Teknisk info om datorn (processor, minne, grafikkort, skärm och ledigt diskutrymme) skickas bara om du själv kryssar i det i feedbackfönstret, och du kan först se exakt vad som skickas."},
	"da": {"Vedhæft teknisk info om pc'en (anbefales ved fejl)", "Vis hvad der sendes",
		"Dette sendes med beskeden:\n\n%s\n\nIngen navne, brugernavne, filnavne, mappenavne eller serienumre sendes.",
		"• Teknisk info om pc'en (processor, hukommelse, grafikkort, skærm og ledig diskplads) sendes kun, hvis du selv sætter flueben i feedbackvinduet, og du kan først se præcis, hvad der sendes."},
	"fi": {"Liitä tekniset tiedot tietokoneesta (suositellaan virheissä)", "Näytä, mitä lähetetään",
		"Tämä lähetetään viestin mukana:\n\n%s\n\nNimiä, käyttäjänimiä, tiedostonimiä, kansionimiä tai sarjanumeroita ei lähetetä.",
		"• Tietokoneen tekniset tiedot (suoritin, muisti, näytönohjain, näyttö ja vapaa levytila) lähetetään vain, jos valitset sen itse palauteikkunassa, ja näet ensin tarkalleen, mitä lähetetään."},
	"de": {"Technische Infos zum PC mitsenden (bei Fehlern empfohlen)", "Anzeigen, was gesendet wird",
		"Dies wird mit Ihrer Nachricht gesendet:\n\n%s\n\nEs werden keine Namen, Benutzernamen, Dateinamen, Ordnernamen oder Seriennummern gesendet.",
		"• Technische Infos zum PC (Prozessor, Arbeitsspeicher, Grafikkarte, Bildschirm und freier Speicherplatz) werden nur gesendet, wenn Sie das im Feedback-Fenster selbst ankreuzen, und Sie sehen vorher genau, was gesendet wird."},
	"fr": {"Joindre des infos techniques sur le PC (conseillé en cas de bug)", "Voir ce qui est envoyé",
		"Ceci est envoyé avec votre message :\n\n%s\n\nAucun nom, nom d'utilisateur, nom de fichier, nom de dossier ni numéro de série n'est envoyé.",
		"• Les infos techniques sur le PC (processeur, mémoire, carte graphique, écran et espace disque libre) ne sont envoyées que si vous cochez vous-même la case dans la fenêtre de commentaires, et vous pouvez voir exactement ce qui est envoyé avant."},
	"es": {"Adjuntar información técnica del PC (recomendado si hay errores)", "Ver qué se envía",
		"Esto se envía con tu mensaje:\n\n%s\n\nNo se envían nombres, nombres de usuario, nombres de archivos o carpetas ni números de serie.",
		"• La información técnica del PC (procesador, memoria, tarjeta gráfica, pantalla y espacio libre en disco) solo se envía si tú marcas la casilla en la ventana de comentarios, y antes puedes ver exactamente qué se envía."},
	"pt": {"Incluir informações técnicas do PC (recomendado em caso de erro)", "Ver o que é enviado",
		"Isto é enviado com sua mensagem:\n\n%s\n\nNenhum nome, nome de usuário, nome de arquivo, nome de pasta ou número de série é enviado.",
		"• As informações técnicas do PC (processador, memória, placa de vídeo, tela e espaço livre em disco) só são enviadas se você mesmo marcar a opção na janela de comentários, e você pode ver exatamente o que é enviado antes."},
	"it": {"Allega info tecniche sul PC (consigliato in caso di errori)", "Mostra cosa viene inviato",
		"Questo viene inviato con il messaggio:\n\n%s\n\nNon vengono inviati nomi, nomi utente, nomi di file o cartelle né numeri di serie.",
		"• Le info tecniche sul PC (processore, memoria, scheda video, schermo e spazio libero su disco) vengono inviate solo se spunti tu la casella nella finestra del feedback, e prima puoi vedere esattamente cosa viene inviato."},
	"nl": {"Technische info over de pc meesturen (aanbevolen bij fouten)", "Tonen wat er wordt verzonden",
		"Dit wordt met je bericht meegestuurd:\n\n%s\n\nEr worden geen namen, gebruikersnamen, bestandsnamen, mapnamen of serienummers verzonden.",
		"• Technische info over de pc (processor, geheugen, videokaart, scherm en vrije schijfruimte) wordt alleen verzonden als je dat zelf aanvinkt in het feedbackvenster, en je kunt eerst precies zien wat er wordt verzonden."},
	"pl": {"Dołącz informacje techniczne o komputerze (zalecane przy błędach)", "Pokaż, co zostanie wysłane",
		"To zostanie wysłane z wiadomością:\n\n%s\n\nNie są wysyłane żadne nazwiska, nazwy użytkownika, nazwy plików i folderów ani numery seryjne.",
		"• Informacje techniczne o komputerze (procesor, pamięć, karta graficzna, ekran i wolne miejsce na dysku) są wysyłane tylko wtedy, gdy sam zaznaczysz to w oknie opinii, a wcześniej możesz zobaczyć dokładnie, co zostanie wysłane."},
	"tr": {"Bilgisayar hakkında teknik bilgi ekle (hatalarda önerilir)", "Gönderilenleri göster",
		"Mesajınızla birlikte şunlar gönderilir:\n\n%s\n\nAd, kullanıcı adı, dosya adı, klasör adı veya seri numarası gönderilmez.",
		"• Bilgisayarla ilgili teknik bilgiler (işlemci, bellek, ekran kartı, ekran ve boş disk alanı) yalnızca geri bildirim penceresinde kendiniz işaretlerseniz gönderilir ve önce tam olarak neyin gönderileceğini görebilirsiniz."},
	"uk": {"Додати технічну інформацію про ПК (рекомендовано при помилках)", "Показати, що надсилається",
		"Разом із повідомленням надсилається:\n\n%s\n\nІмена, імена користувачів, назви файлів і папок та серійні номери не надсилаються.",
		"• Технічна інформація про ПК (процесор, пам’ять, відеокарта, екран і вільне місце на диску) надсилається лише тоді, коли ви самі позначите це у вікні відгуку, і спершу можна побачити, що саме надсилається."},
	"ru": {"Приложить техническую информацию о ПК (рекомендуется при ошибках)", "Показать, что отправляется",
		"Вместе с сообщением отправляется:\n\n%s\n\nИмена, имена пользователей, названия файлов и папок и серийные номера не отправляются.",
		"• Техническая информация о ПК (процессор, память, видеокарта, экран и свободное место на диске) отправляется только если вы сами отметите это в окне отзыва, и сначала можно увидеть, что именно отправляется."},
	"zh": {"附带电脑技术信息（出错时建议勾选）", "查看发送内容",
		"以下内容将随你的消息一起发送：\n\n%s\n\n不会发送任何姓名、用户名、文件名、文件夹名或序列号。",
		"• 电脑技术信息（处理器、内存、显卡、屏幕和可用磁盘空间）只有在你自己于反馈窗口中勾选时才会发送，并且发送前可以看到确切内容。"},
	"ja": {"PC の技術情報を添付（不具合時におすすめ）", "送信内容を表示",
		"メッセージと一緒に次の内容が送信されます:\n\n%s\n\n名前、ユーザー名、ファイル名、フォルダー名、シリアル番号は送信されません。",
		"• PC の技術情報（プロセッサ、メモリ、グラフィックカード、画面、ディスクの空き容量）は、フィードバック画面であなたがチェックした場合にのみ送信され、事前に送信内容を確認できます。"},
	"ko": {"PC 기술 정보 첨부(오류 시 권장)", "보낼 내용 보기",
		"메시지와 함께 다음 내용이 전송됩니다:\n\n%s\n\n이름, 사용자 이름, 파일 이름, 폴더 이름, 일련번호는 전송되지 않습니다.",
		"• PC 기술 정보(프로세서, 메모리, 그래픽 카드, 화면, 남은 디스크 공간)는 피드백 창에서 직접 선택한 경우에만 전송되며, 전송 전에 정확한 내용을 볼 수 있습니다."},
}

func init() {
	for lang, v := range techTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range techKeys {
			translations[lang][k] = v[i]
		}
	}
}
