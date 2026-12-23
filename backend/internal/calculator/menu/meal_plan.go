package menu

import (
	"fmt"
	"math"
	"strings"

	"hitung-gizi-api/internal/calculator"
)

type MealPlanOtomatis struct{}

func NewMealPlanOtomatis() *MealPlanOtomatis { return &MealPlanOtomatis{} }
func (c *MealPlanOtomatis) Slug() string     { return "meal-plan-otomatis" }

type dietSpec struct {
	label   string
	proPct  float64
	fatPct  float64
	note    string
}

var mealPlanDiets = map[string]dietSpec{
	"normal":            {label: "Diet biasa (tanpa pantangan)", proPct: 15, fatPct: 25, note: "Gizi seimbang sesuai prinsip isi piringku."},
	"dm":                {label: "Diet Diabetes Melitus", proPct: 18, fatPct: 25, note: "Karbohidrat kompleks, batasi gula sederhana, jadwal 3J."},
	"rendah_garam":      {label: "Diet Rendah Garam", proPct: 15, fatPct: 25, note: "Batasi natrium, hindari makanan olahan/kaleng."},
	"jantung":           {label: "Diet Jantung", proPct: 15, fatPct: 25, note: "Rendah lemak jenuh, rendah garam, tinggi serat."},
	"rendah_lemak":      {label: "Diet Rendah Lemak", proPct: 18, fatPct: 20, note: "Pilih teknik kukus, rebus, panggang; hindari gorengan."},
	"rendah_kolesterol": {label: "Diet Rendah Kolesterol", proPct: 16, fatPct: 22, note: "Batasi lemak jenuh & jeroan; utamakan lemak tak jenuh."},
	"dash":              {label: "Diet DASH", proPct: 18, fatPct: 25, note: "Tinggi sayur, buah, serealia utuh, rendah natrium."},
	"mediterania":       {label: "Diet Mediterania", proPct: 16, fatPct: 30, note: "Minyak zaitun, ikan, kacang-kacangan, dan sayur segar."},
	"tktp":              {label: "Diet Tinggi Kalori Tinggi Protein", proPct: 20, fatPct: 25, note: "Padat energi & protein hewani/nabati di tiap waktu makan."},
	"tinggi_protein":    {label: "Diet Tinggi Protein", proPct: 22, fatPct: 25, note: "Prioritaskan lauk hewani rendah lemak, telur, dan kedelai."},
	"rendah_protein":    {label: "Diet Rendah Protein", proPct: 10, fatPct: 25, note: "Batasi protein sesuai fungsi ginjal; penuhi energi dari KH/lemak."},
	"ginjal_hd":         {label: "Diet Ginjal Hemodialisis", proPct: 20, fatPct: 25, note: "Tinggi protein bernilai biologi tinggi, batasi natrium, kalium, fosfat."},
	"rendah_kalium":     {label: "Diet Rendah Kalium", proPct: 15, fatPct: 25, note: "Pilih sayur/buah rendah kalium atau rendam/buang air rebusan."},
	"rendah_purin":      {label: "Diet Rendah Purin", proPct: 15, fatPct: 25, note: "Hindari jeroan, sarden, kaldu pekat, dan minuman manis."},
	"lambung":           {label: "Diet Lambung", proPct: 15, fatPct: 25, note: "Tekstur lunak, tidak merangsang (pedas/asam), porsi kecil tapi sering."},
	"hati":              {label: "Diet Hati", proPct: 18, fatPct: 22, note: "Protein cukup/bertahap, rendah lemak bila ada steatorea, rendah garam bila asites."},
	"rendah_serat":      {label: "Diet Rendah Serat", proPct: 15, fatPct: 25, note: "Pilih sayur/buah rendah sisa, hindari biji-bijian utuh sementara."},
	"tinggi_serat":      {label: "Diet Tinggi Serat", proPct: 15, fatPct: 25, note: "Perbanyak sayur, buah utuh, kacang-kacangan, dan cairan cukup."},
	"lcd":               {label: "Diet Rendah Kalori (LCD)", proPct: 20, fatPct: 25, note: "Defisit energi terkontrol dengan protein cukup menjaga massa otot."},
	"fat_loss":          {label: "Diet Turun Massa Lemak", proPct: 22, fatPct: 25, note: "Protein tinggi untuk rasa kenyang & pertahankan massa bebas lemak."},
	"muscle_gain":       {label: "Diet Naik Massa Otot", proPct: 22, fatPct: 25, note: "Surplus energi ringan dengan distribusi protein merata tiap makan."},
	"weight_gain":       {label: "Diet Naik Berat Badan", proPct: 16, fatPct: 28, note: "Padat gizi, tambahkan selingan berenergi tinggi."},
	"plant_based":       {label: "Diet Berbasis Nabati (Plant-Based)", proPct: 15, fatPct: 25, note: "Kombinasikan kacang, tahu/tempe, dan biji-bijian untuk asam amino lengkap."},
	"ibu_hamil":         {label: "Diet Ibu Hamil", proPct: 16, fatPct: 25, note: "Cukupi zat besi, asam folat, kalsium, dan protein berkualitas."},
	"ibu_menyusui":      {label: "Diet Ibu Menyusui", proPct: 16, fatPct: 25, note: "Tambahan energi, protein, dan hidrasi optimal untuk produksi ASI."},
}

type dayMenu struct {
	pagi   string
	snack1 string
	siang  string
	snack2 string
	malam  string
}

var cuisineMenus = map[string][]dayMenu{
	"nusantara": {
		{pagi: "Nasi uduk, telur dadar iris, tempe orek, lalap timun", snack1: "Pisang rebus & teh tawar", siang: "Nasi putih, ayam bakar kecap, sayur asem, tahu bacem, pepaya", snack2: "Bubur kacang hijau", malam: "Nasi merah, ikan kembung pesmol, tumis kangkung, tempe goreng tipis"},
		{pagi: "Bubur ayam suwir, telur rebus, seledri", snack1: "Buah melon potong", siang: "Nasi putih, rendang daging/ayam tanpa santan kental, daun singkong rebus, jeruk", snack2: "Kue lumpur / nagasari", malam: "Nasi putih, pepes ikan nila, sayur bayam bening, tahu kukus"},
		{pagi: "Nasi goreng kampung minim minyak, telur ceplok, tomat", snack1: "Apel potong", siang: "Nasi putih, soto ayam lamongan, soun, perkedel tahu, semangka", snack2: "Puding susu rendah gula", malam: "Nasi putih, gado-gado sayur rebus, telur rebus, lontong secukupnya"},
	},
	"asia_tenggara": {
		{pagi: "Bubur ikan gaya Thailand, jahe & daun bawang", snack1: "Mangga segar", siang: "Nasi putih, ayam panggang serai Vietnam, tumis pakcoy, sup bening", snack2: "Ketan mangga porsi kecil", malam: "Bihun sup bening isi ayam & sawi hijau, tahu kukus"},
		{pagi: "Roti bakar gandum selai kaya tipis, telur setengah matang", snack1: "Jambu biji", siang: "Nasi putih, ikan kukus asam manis Thailand, tumis buncis", snack2: "Salad buah segar", malam: "Nasi putih, tom yam bening udang/ayam & jamur, sayuran"},
	},
	"jepang": {
		{pagi: "Nasi hangat, salmon panggang garam (shioyaki), sup miso tofu", snack1: "Edamame rebus", siang: "Nasi, chicken teriyaki, salad kubis wijen, buah pir", snack2: "Buah jeruk & teh hijau", malam: "Udon kuah bening dashi dengan telur rebus & bayam"},
		{pagi: "Onigiri isi tuna, telur tamagoyaki, edamame", snack1: "Apel iris", siang: "Nasi, beef/tofu gyudon minim minyak, acar lobak, sup miso", snack2: "Yogurt plain & buah", malam: "Nasi, ikan kembung/saba panggang, tumis tauge & jamur shiitake"},
	},
	"korea": {
		{pagi: "Sup tahu lembut (sundubu) bening, nasi hangat, telur dadar gulung", snack1: "Pir Korea / apel", siang: "Bibimbap (nasi, daging/ayam tumis, bayam, tauge, wortel, telur)", snack2: "Ubi Cilembu/Korea kukus", malam: "Nasi, ayam panggang saus gochujang ringan, sup rumput laut (miyeok-guk)"},
		{pagi: "Bubur ayam & labu Korea (dakjuk)", snack1: "Jeruk", siang: "Nasi, bulgogi daging/tempe panggang, selada segar, sup bening", snack2: "Telur rebus & tomat ceri", malam: "Nasi, ikan panggang, tumis zucchini & jamur"},
	},
	"chinese": {
		{pagi: "Bubur ayam jamur, telur pitan/rebus, cakwe panggang secukupnya", snack1: "Buah naga", siang: "Nasi, tim ikan jahe kecap asin, cah pokcoy bawang putih, tahu sutra", snack2: "Sup kacang hijau hangat", malam: "Nasi, capcay kuah isi ayam/udang & sayuran warna-warni"},
		{pagi: "Bihun kuah bakso ikan & sawi hijau", snack1: "Pir segar", siang: "Nasi, ayam kungpao kacang mete minim minyak, brokoli kukus", snack2: "Puding almond / buah potong", malam: "Nasi, sapo tahu sayuran & daging cincang"},
	},
	"western": {
		{pagi: "Oatmeal susu rendah lemak, pisang iris, telur rebus", snack1: "Apel & kacang almond", siang: "Kentang panggang/mash, dada ayam panggang herb, brokoli & wortel kukus", snack2: "Yogurt plain & stroberi", malam: "Pasta gandum aglio olio dengan ikan/ayam panggang & bayam"},
		{pagi: "Roti gandum panggang, telur orak-arik, tomat panggang", snack1: "Pir / pisang", siang: "Nasi/quinoa, grilled salmon/tuna lemon, salad sayur minyak zaitun", snack2: "Smoothie buah tanpa gula", malam: "Sup krim labu kuning ringan, roti gandum, dada ayam panggang"},
	},
	"india": {
		{pagi: "Roti chapati gandum, telur dadar tomat bawang, teh rempah tawar", snack1: "Pepaya potong", siang: "Nasi basmati, kari ayam yogurt ringan, tumis bayam & kacang polong", snack2: "Kacang arab (chickpea) panggang", malam: "Chapati/nasi, dal lentil kuning, tumis buncis & wortel"},
		{pagi: "Bubur oat gurih rempah & sayuran", snack1: "Pisang", siang: "Nasi basmati, ikan panggang tandoori, salad timun raita yogurt", snack2: "Buah apel", malam: "Nasi/chapati, tahu/paneer panggang saus tomat rempah"},
	},
	"timur_tengah": {
		{pagi: "Roti pita gandum, telur rebus, hummus, tomat & timun", snack1: "Kurma 2–3 butir & teh tawar", siang: "Nasi kebuli/mandi minim minyak, ayam panggang rempah, salad tabbouleh", snack2: "Buah delima / jeruk", malam: "Sup lentil merah hangat, roti pita, daging/ayam panggang"},
		{pagi: "Oatmeal hangat dengan kayu manis & potongan apel", snack1: "Buah ara / pir", siang: "Nasi basmati, kebab ayam panggang, salad timun tomat yogurt", snack2: "Kacang pistachio/almond secukupnya", malam: "Ikan panggang lemon & sumac, kentang panggang, tumis buncis"},
	},
	"mediterania": {
		{pagi: "Roti gandum, alpukat tumbuk, telur rebus, tomat ceri", snack1: "Anggur / jeruk", siang: "Nasi/couscous, ikan panggang lemon oregano, Greek salad minyak zaitun", snack2: "Yogurt Yunani & buah beri", malam: "Sup minestrone kacang & sayuran, ayam panggang herb"},
		{pagi: "Yogurt Yunani, oat, irisan pisang & kacang kenari", snack1: "Apel", siang: "Kentang panggang rosemary, tuna/ayam panggang, tumis zucchini & paprika", snack2: "Hummus & stik wortel/timun", malam: "Pasta gandum saus tomat segar, bola daging/ayam rendah lemak, bayam"},
	},
}

func (c *MealPlanOtomatis) Validate(inputs map[string]any) error {
	kcal, err := calculator.GetFloat(inputs, "target_kcal")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("target_kcal", kcal, 600, 6000); err != nil {
		return err
	}
	diet := calculator.GetOptionalString(inputs, "diet_type", "normal")
	if _, ok := mealPlanDiets[diet]; !ok {
		return fmt.Errorf("invalid diet_type %q", diet)
	}
	return nil
}

func cycleDays(cycle string) (int, bool) {
	switch cycle {
	case "3":
		return 3, false
	case "7":
		return 7, false
	case "5+1":
		return 6, true
	case "10":
		return 10, false
	case "10+1":
		return 11, true
	default:
		return 1, false
	}
}

func extractCuisines(inputs map[string]any) []string {
	arr, ok := inputs["cuisines"].([]any)
	if !ok || len(arr) == 0 {
		return []string{"nusantara"}
	}
	out := make([]string, 0, len(arr))
	seen := map[string]bool{}
	for _, v := range arr {
		if s, ok := v.(string); ok && !seen[s] {
			if _, exists := cuisineMenus[s]; exists {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 {
		return []string{"nusantara"}
	}
	return out
}

func (c *MealPlanOtomatis) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	kcal, _ := calculator.GetFloat(inputs, "target_kcal")
	dietKey := calculator.GetOptionalString(inputs, "diet_type", "normal")
	diet := mealPlanDiets[dietKey]
	cycle := calculator.GetOptionalString(inputs, "cycle", "1")
	days, hasDay31 := cycleDays(cycle)
	cuisines := extractCuisines(inputs)

	proG, _ := calculator.GetOptionalFloat(inputs, "protein_g", 0)
	fatG, _ := calculator.GetOptionalFloat(inputs, "fat_g", 0)
	carbG, _ := calculator.GetOptionalFloat(inputs, "carb_g", 0)

	if proG <= 0 {
		proG = calculator.Round((kcal*diet.proPct/100.0)/4.0, 1)
	}
	if fatG <= 0 {
		fatG = calculator.Round((kcal*diet.fatPct/100.0)/9.0, 1)
	}
	if carbG <= 0 {
		rem := kcal - (proG*4.0 + fatG*9.0)
		if rem < 0 {
			rem = 0
		}
		carbG = calculator.Round(rem/4.0, 1)
	}

	proPct := calculator.Round((proG*4.0/kcal)*100.0, 0)
	fatPct := calculator.Round((fatG*9.0/kcal)*100.0, 0)
	carbPct := math.Max(0, 100-proPct-fatPct)

	type slot struct {
		name string
		pct  float64
	}
	slots := []slot{
		{"Makan Pagi", 20},
		{"Selingan Pagi", 10},
		{"Makan Siang", 30},
		{"Selingan Sore", 10},
		{"Makan Malam", 30},
	}

	metrics := []calculator.Metric{
		{
			Key:            "macro_target",
			Label:          "Target Makro Harian",
			Value:          fmt.Sprintf("P %.0fg | L %.0fg | KH %.0fg", proG, fatG, carbG),
			Interpretation: fmt.Sprintf("%s (P %.0f%% · L %.0f%% · KH %.0f%%)", diet.label, proPct, fatPct, carbPct),
		},
	}
	for _, s := range slots {
		sk := calculator.Round(kcal*(s.pct/100.0), 0)
		metrics = append(metrics, calculator.Metric{
			Key:            s.name,
			Label:          s.name,
			Value:          sk,
			Unit:           "kkal",
			Interpretation: fmt.Sprintf("%.0f%% dari total", s.pct),
		})
	}

	steps := []string{
		fmt.Sprintf("Diet: %s — %s", diet.label, diet.note),
		fmt.Sprintf("Target Harian: %.0f kkal | Protein %.1f g (%.0f%%) | Lemak %.1f g (%.0f%%) | KH %.1f g (%.0f%%)", kcal, proG, proPct, fatG, fatPct, carbG, carbPct),
		fmt.Sprintf("Siklus: %d hari · Masakan: %s", days, strings.Join(cuisines, ", ")),
	}

	for d := 1; d <= days; d++ {
		cKey := cuisines[(d-1)%len(cuisines)]
		pool := cuisineMenus[cKey]
		menu := pool[(d-1)%len(pool)]
		dayLabel := fmt.Sprintf("Hari %d", d)
		if hasDay31 && d == days {
			dayLabel = fmt.Sprintf("Hari %d (Khusus Tanggal 31)", d)
		}
		steps = append(steps, fmt.Sprintf("%s [%s]: Pagi: %s | Selingan: %s | Siang: %s | Sore: %s | Malam: %s",
			dayLabel, strings.Title(strings.ReplaceAll(cKey, "_", " ")), menu.pagi, menu.snack1, menu.siang, menu.snack2, menu.malam))
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Meal Plan %.0f kkal · %d Hari (%s)", kcal, days, diet.label),
			Status:   "info",
		},
		HeroLabel: "Target Energi & Siklus",
		HeroSub:   fmt.Sprintf("%s · P %.0fg · L %.0fg · KH %.0fg", diet.label, proG, fatG, carbG),
		HeroValue: fmt.Sprintf("%.0f kkal (%d hari)", kcal, days),
		Metrics:   metrics,
		Steps:     steps,
		References: []string{
			"Pedoman Gizi Seimbang & Penuntun Diet Rumah Sakit (Kemenkes RI / PERSAGI)",
		},
		CopyText: strings.Join(steps, "\n"),
	}, nil
}

func joinStr(parts []string, sep string) string {
	return strings.Join(parts, sep)
}
