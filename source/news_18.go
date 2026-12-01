package main

// Flere punkter i «Hva er nytt» for 1.8, på alle 18 språk.
var news18Texts = map[string]string{
	"nb": "• Fremdrift i prosent mens programmet pakker og pakker ut, og en vennlig forklaring hvis du prøver å lage en RAR-fil.",
	"en": "• Progress in percent while zipping and extracting, and a friendly explanation if you try to create a RAR file.",
	"sv": "• Förlopp i procent när programmet packar och packar upp, och en vänlig förklaring om du försöker skapa en RAR-fil.",
	"da": "• Fremskridt i procent, når programmet pakker og pakker ud, og en venlig forklaring, hvis du prøver at lave en RAR-fil.",
	"fi": "• Edistyminen prosentteina pakatessa ja purettaessa, ja ystävällinen selitys, jos yrität luoda RAR-tiedoston.",
	"de": "• Fortschritt in Prozent beim Packen und Entpacken, und eine freundliche Erklärung, wenn Sie eine RAR-Datei erstellen möchten.",
	"fr": "• Progression en pourcentage pendant la compression et l'extraction, et une explication claire si vous essayez de créer un fichier RAR.",
	"es": "• Progreso en porcentaje al comprimir y extraer, y una explicación amable si intentas crear un archivo RAR.",
	"pt": "• Progresso em porcentagem ao compactar e extrair, e uma explicação amigável se você tentar criar um arquivo RAR.",
	"it": "• Avanzamento in percentuale durante compressione ed estrazione, e una spiegazione chiara se provi a creare un file RAR.",
	"nl": "• Voortgang in procenten tijdens inpakken en uitpakken, en een vriendelijke uitleg als je een RAR-bestand probeert te maken.",
	"pl": "• Postęp w procentach podczas pakowania i rozpakowywania oraz przyjazne wyjaśnienie, gdy próbujesz utworzyć plik RAR.",
	"tr": "• Sıkıştırma ve çıkarma sırasında yüzde olarak ilerleme ve RAR dosyası oluşturmaya çalışırsanız dostça bir açıklama.",
	"uk": "• Поступ у відсотках під час пакування й розпакування, а також зрозуміле пояснення, якщо ви намагаєтеся створити RAR-файл.",
	"ru": "• Ход работы в процентах при упаковке и распаковке, а также понятное объяснение, если вы пытаетесь создать RAR-файл.",
	"zh": "• 压缩和解压时显示百分比进度；尝试创建 RAR 文件时会给出友好的说明。",
	"ja": "• 圧縮や展開中に進行状況をパーセントで表示し、RAR ファイルを作成しようとしたときはわかりやすく説明します。",
	"ko": "• 압축하고 풀 때 진행률을 퍼센트로 표시하며, RAR 파일을 만들려고 하면 친절하게 설명합니다.",
}

func init() {
	for lang, v := range news18Texts {
		if translations[lang] != nil {
			translations[lang]["news.more18"] = v
		}
	}
}
