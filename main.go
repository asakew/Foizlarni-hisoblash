package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
)

type Translation struct {
	PageTitle    string
	Title        string
	EnterAmount  string
	EnterPercent string
	ResultFormat string
	UZS          string
	RUB          string
	USD          string
	EUR          string
	JPY          string
	NZD          string
	AUD          string
	CHF          string
	GBP          string
	UZSName      string
	RUBName      string
	USDName      string
	EURName      string
	JPYName      string
	NZDName      string
	AUDName      string
	CHFName      string
	GBPName      string
}

var translations = map[string]Translation{
	"uz": {
		PageTitle:    "Foizlarni hisoblash",
		Title:        "Foiz Kalkulyatori",
		EnterAmount:  "Summa {currency} - ni yozing...",
		EnterPercent: "Foiz %...",
		ResultFormat: "{percent}% dan {total} {currency} = {result} {currency}",
		UZSName:      "O'zbekiston So'mi (UZS)",
		RUBName:      "Rossiya Rubl (RUB)",
		USDName:      "AQSh Dollari (USD)",
		EURName:      "Yevro (EUR)",
		JPYName:      "Yapon Iyena (JPY)",
		NZDName:      "Yangi Zeland Doli (NZD)",
		AUDName:      "Avstraliya Doli (AUD)",
		CHFName:      "Shveysariya Franki (CHF)",
		GBPName:      "Britaniya Funt (GBP)",
	},
	"ru": {
		PageTitle:    "Расчет процентов",
		Title:        "Калькулятор процентов",
		EnterAmount:  "Введите сумму {currency}...",
		EnterPercent: "Процент %...",
		ResultFormat: "{percent}% от {total} {currency} = {result} {currency}",
		UZSName:      "Узбекский сум (UZS)",
		RUBName:      "Российский рубль (RUB)",
		USDName:      "Доллар США (USD)",
		EURName:      "Евро (EUR)",
		JPYName:      "Японская иена (JPY)",
		NZDName:      "Новозеландский доллар (NZD)",
		AUDName:      "Австралийский доллар (AUD)",
		CHFName:      "Швейцарский франк (CHF)",
		GBPName:      "Британский фунт (GBP)",
	},
	"en": {
		PageTitle:    "Percentage Calculator",
		Title:        "Percentage Calculator",
		EnterAmount:  "Enter amount {currency}...",
		EnterPercent: "Percentage %...",
		ResultFormat: "{percent}% of {total} {currency} = {result} {currency}",
		UZSName:      "Uzbek Sum (UZS)",
		RUBName:      "Russian Ruble (RUB)",
		USDName:      "US Dollar (USD)",
		EURName:      "Euro (EUR)",
		JPYName:      "Japanese Yen (JPY)",
		NZDName:      "New Zealand Dollar (NZD)",
		AUDName:      "Australian Dollar (AUD)",
		CHFName:      "Swiss Franc (CHF)",
		GBPName:      "British Pound (GBP)",
	},
}

func getTranslation(lang string) Translation {
	if t, ok := translations[lang]; ok {
		return t
	}
	return translations["uz"] // Default to Uzbek
}

func main() {
	// Create a new engine
	engine := html.New("./", ".html")

	// Create a new Fiber instance with custom configuration
	app := fiber.New(fiber.Config{
		AppName:       "Foizlarni hisoblash",
		Views:         engine,
		Prefork:       true, // Enable prefork for better performance + multicore utilization
		CaseSensitive: true, // Enable case-sensitive routing + distinguish /Route and /route
		StrictRouting: true, // Enable strict routing + distinguish /route and /route/
	})

	// Serve static from the "public" directory
	app.Static("/static", "./public")

	app.Use(recover.New()) // Recover from panics
	app.Use(logger.New())  // Log requests

	// Define routes for different languages
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("uz")
	})

	app.Get("/:lang", func(c *fiber.Ctx) error {
		lang := c.Params("lang")
		if lang != "uz" && lang != "ru" && lang != "en" {
			lang = "uz"
		}

		t := getTranslation(lang)

		return c.Render("index", fiber.Map{
			"pageTitle": t.PageTitle,
			"Title":     t.Title,
			"Lang":      lang,
			"T":         t,
		})
	})

	log.Fatal(app.Listen(":3000"))
}
