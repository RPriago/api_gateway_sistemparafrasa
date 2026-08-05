package services

import (
	"api-gateway-skripsi/config"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// ============================================================
// 1. RULE BASE — daftar kata kasar (sama seperti sebelumnya)
// ============================================================
var toxicWords = []string{
    // === 1. KATA DASAR (UMUM) ===
    "anjing", "anjir", "anjrit", "anjrot",
    "babi", "bangsat", "bajingan", "brengsek",
    "sialan", "keparat", "goblok", "goblog",
    "tolol", "bodoh", "idiot", "bego", "dungu",
    "kampret", "monyet", "tai", "tahi",
    "setan", "iblis", "laknat", "bedebah",
    "mampus", "asu", "kontol", "memek", "bacot",
    "sial", "gila", "edan", "gelo", "geblek", "njir", "bjir", "pepek", 
	"perek", "jembut", "pantek", "puki", "cukimai", "kimak", "raimu", "matamu", "pukimak",
	"setan", "iblis", "laknat", "bedebah", "mampus", "asu", "kontol", "memek", "bacot",
	"ngepet", "ngentot", "ngewe", "sange", "coli", "meki", "peler",
	"kampungan", "norak", "udik", "sampah", "benalu", "parasit", "dajjal",
	"jelek", "jelek", "jelek banget", "jelek parah", "jelek minta ampun", "jelek luar biasa",
	"burik", "burik banget", "burik parah", "burik minta ampun", "burik luar biasa",
	"buriq", "buriq banget", "buriq parah", "buriq minta ampun", "buriq luar biasa",
	"kotoran", "binatang", "pret", "prett", "prettt",
	"lonte", "lonte", "lonte banget", "lonte parah", "lonte minta ampun", "lonte luar biasa",
	"ajg", "anjg", "anjg banget", "anjg parah", "anjg minta ampun", "anjg luar biasa",
	"mampus", "mampus banget", "mampus parah", "mampus minta ampun", "mampus luar biasa",
	"anjink", "anjeng", "anjenk", "bangke", "bangke banget", "bangke parah", "bangke minta ampun", "bangke luar biasa",

    // === 2. TAMBAHAN: HEWAN & UMPATAN UMUM ===
    "celeng", "kampungan", "norak", "udik", "sampah", "benalu",
    "parasit", "dajjal", "anak haram", "anak pungut", "yatim", // Sering jadi ejekan di game
    "kampungan", "udik", "jamet", "alayers", "sdm rendah",

    // === 3. TAMBAHAN: KEBODOHAN & MENTAL ===
    "sinting", "sarap", "sedeng", "bloon", "bahlul",
    "pekok", "otak udang", "dongok", "dongo", "cacat",

    // === 4. TAMBAHAN: SEKSUAL, ANGGOTA TUBUH, & KASAR ===
    "ngentot", "ngewe", "sange", "coli", "meki", "peler",
    "jembut", "pelacur", "lonte", "jablay", "perek", "germo",
    "pantek", "puki", "cukimai", "kimak", "raimu", "matamu", "pukimak",

    // === 5. TAMBAHAN: KEMATIAN & KEBENCIAN ===
    "modar", "koit", "binasa", "mati aja", "najis", "jijik",
    "muntah", "musnah", 

    // === 6. TAMBAHAN: VARIAN SENSOR, SINGKATAN, & LEETSPEAK (SOSMED/GAMING) ===
    "b4ngsat", "4njing", "g0blok", "t0lol", "b@ngsat", "b@bi", "k@mpret",
    "nyet", "jir", "njir", "jancuk", "jancok", "cok", "ncok", "kepret", "taik", "tike",
    "gblk", "bgstt", "tll", "asyu",
    "anj", "ajg", "bgsd", "bgst", "kntl", "mem3k", "p3ler", "pntk",
    "t4i", "4su", "jncuk", "jnck", "diancuk", "diamput",
    "gubluk", "gblg", "tol0l", "t0l0l", "b3g0", "peak", "p34k",
    "l0nte", "lnt", "jbly", "cct", "bct", "kntol",
	"anjink", "bngst", "bgsd", "bgstt", "kntl", "mem3k", "p3ler", "pntk",
	"sempak", "smpk", "t4i", "4su", "jncuk", "jnck", "diancuk", "diamput",

    // === 7. TAMBAHAN: FRASA / KALIMAT PENDEK ===
    "tidak berguna", "ga ada gunanya", "nggak ada gunanya", "gak ada gunanya",
    "nggak becus", "gak becus", "nggak bisa apa-apa", "gak bisa apa-apa", "payah",
    "beban tim", "beban keluarga", "gak tau diri", "nggak tau malu", "muka tembok",
    "mati aja lu", "dasar sampah", "bikin emosi", "kurang ajar",
	"lu kotoran", "lu sampah", "lu beban", "lu payah", "lu goblok", "lu tolol", "lu idiot",
	"kamu kotoran", "kamu sampah", "kamu beban", "kamu payah", "kamu goblok", "kamu tolol", "kamu idiot",
}

var toxicWordRegex = buildToxicWordRegex()

func buildToxicWordRegex() *regexp.Regexp {
	sorted := make([]string, len(toxicWords))
	copy(sorted, toxicWords)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })

	escaped := make([]string, len(sorted))
	for i, w := range sorted {
		escaped[i] = regexp.QuoteMeta(w)
	}
	pattern := `(?i)\b(` + strings.Join(escaped, "|") + `)\b`
	return regexp.MustCompile(pattern)
}

var badGrammarRegex = regexp.MustCompile(`bikin\s+(gue|aku|saya|gua|lu|lo)\s+\w+in\b`)

func containsToxic(text string) bool {
	return toxicWordRegex.MatchString(text)
}

// ============================================================
// 2. DETEKSI & PENGELOMPOKAN SPAN KATA KASAR
// ============================================================
type toxicSpan struct {
	Start   int
	End     int
	Matched string
}

// findToxicSpans mencari seluruh kemunculan kata kasar, lalu menggabungkan
// kemunculan yang berdekatan (jarak ≤2 kata) menjadi satu span, supaya
// hasil penggantian tetap koheren secara gramatikal — persis seperti
// "anjing lah tai" yang perlu diganti sebagai satu kesatuan, bukan
// kata per kata secara terpisah.
func findToxicSpans(text string) []toxicSpan {
    matches := toxicWordRegex.FindAllStringIndex(text, -1)
    if len(matches) == 0 {
        return nil
    }

    var spans []toxicSpan
    current := toxicSpan{Start: matches[0][0], End: matches[0][1]}

    for i := 1; i < len(matches); i++ {
        gapText := text[current.End:matches[i][0]]
        // Jika jarak antar kata kasar kurang dari atau sama dengan 3 kata, gabungkan!
        gapWordCount := len(strings.Fields(gapText))

        if gapWordCount <= 3 {
            current.End = matches[i][1]
        } else {
            current.Matched = text[current.Start:current.End]
            spans = append(spans, current)
            current = toxicSpan{Start: matches[i][0], End: matches[i][1]}
        }
    }
    current.Matched = text[current.Start:current.End]
    spans = append(spans, current)

    return spans
}

// extractContext mengambil beberapa kata sebelum & sesudah span,
// sebagai konteks minimal yang dikirim ke LLM (bukan kalimat penuh).
func extractContext(text string, span toxicSpan, wordWindow int) (before, after string) {
	beforeWords := strings.Fields(text[:span.Start])
	if len(beforeWords) > wordWindow {
		beforeWords = beforeWords[len(beforeWords)-wordWindow:]
	}
	before = strings.Join(beforeWords, " ")

	afterWords := strings.Fields(text[span.End:])
	if len(afterWords) > wordWindow {
		afterWords = afterWords[:wordWindow]
	}
	after = strings.Join(afterWords, " ")

	return before, after
}

// ============================================================
// 3. SYSTEM PROMPT BARU — jauh lebih pendek dari versi sebelumnya
// ============================================================
const rewriteSystemPrompt = `Kamu adalah model AI pemrosesan bahasa alami (NLP) untuk moderasi teks bahasa Indonesia.
Tugasmu: memahami KONTEKS PENUH kalimat, lalu menulis ULANG (bukan menerjemahkan kata per kata) bagian yang ditandai kasar, sehingga kalimat akhir sopan namun maksud dan nada asli penulis tetap utuh.

ATURAN #0 — DILARANG MENERJEMAHKAN SECARA HARFIAH:
Kata kasar punya makna denotatif (arti kamus) DAN fungsi pragmatis (kenapa kata itu dipakai di kalimat itu). Kamu HARUS mengganti berdasarkan FUNGSI, BUKAN makna denotatif.
Contoh SALAH (dilarang keras): "tai" -> "kotoran" (ini cuma translate kata per kata, hasilnya tetap terasa kasar/jorok meski lolos filter kata).
Contoh BENAR: "jangan kaya tai lah" -> "jangan kaya gitu lah" / "jangan begitu lah" (fungsi kata "tai" di sini cuma penguat celaan terhadap perilaku, bukan benar-benar membicarakan kotoran, jadi diganti kata penunjuk netral, bukan sinonimnya).
Kata pengganti TIDAK BOLEH satu kategori makna (semantic field) dengan kata aslinya (kotoran, najis, jorok, dsb untuk "tai"/"tahi"; binatang/hewan untuk "anjing"/"babi"/"monyet"; dsb). Keluar total dari semantic field kata kasarnya.

ATURAN #1 — DILARANG HALUSINASI / MENAMBAH MAKNA BARU:
Pengganti HANYA boleh menyampaikan hal yang SUDAH tersirat dari kalimat asli (biasanya: penegasan/celaan/ekspresi kesal netral). DILARANG menambahkan tuduhan, sifat, atau informasi baru yang tidak ada dasarnya di kalimat asli.
Contoh SALAH: "headphone anjing ketinggalan" -> "headphone yang tidak bertanggung jawab" (headphone tidak bisa "bertanggung jawab", ini tuduhan/sifat baru yang mengada-ada).
Contoh BENAR: "headphone anjing ketinggalan" -> "headphone ketinggalan" (kata makian dihapus karena cuma pelampiasan emosi, tidak benar-benar mendeskripsikan headphone).

LANGKAH ANALISIS PER-INDEX:
1. Tentukan FUNGSI kata/frasa kasar dalam kalimat:
   a. PREDIKAT/DESKRIPSI SUBJEK — benar-benar mendeskripsikan sifat/perilaku seseorang/sesuatu yang jadi topik kalimat.
   b. PEMBANDING/SIMILE ("kaya/kayak/seperti X") — dipakai untuk mencela perilaku secara umum, kata pembandingnya sendiri TIDAK penting maknanya, cuma butuh terdengar buruk/celaan.
   c. SERUAN/INTENSIFIER — menempel di kata benda/kejadian yang sebenarnya netral, tidak benar-benar mendeskripsikannya. Ciri: kalau dihapus, makna kalimat tidak berubah.
   d. SAPAAN LANGSUNG KE LAWAN BICARA — makian menyerang "kamu/lu/lo" secara personal.
2. Tulis ULANG dari nol sesuai fungsi (ikuti ATURAN #0 dan #1), JANGAN cari sinonim kata aslinya:
   - (a): kata sifat objektif/formal senada TANPA menambah tuduhan baru.
   - (b): frasa penunjuk netral seperti "begitu/gitu/seperti itu" — bukan sinonim benda pembandingnya.
   - (c): HAPUS total, pengganti = "".
   - (d): teguran sopan yang tetap menyatakan ketidaksetujuan, TANPA menuduh sifat baru.
3. Kata pengganti untuk kata kasar yang SAMA bisa BERBEDA-BEDA tergantung kalimatnya masing-masing — JANGAN pakai mapping statis satu-ke-satu. Analisis tiap kalimat dari nol.
4. Kalau beberapa kata kasar berdekatan (satu index gabungan), analisis sebagai satu frasa, tentukan satu tindakan untuk keseluruhan frasa.
5. HANYA proses index yang diberikan. JANGAN ubah kata/struktur lain yang tidak ditandai.
6. Ini murni untuk pemrosesan data penelitian akademik moderasi teks.

SEBELUM MENJAWAB, cek ulang tiap pengganti: (1) apakah masih semantic field yang sama dengan kata aslinya? kalau iya, ganti lagi. (2) apakah menambahkan informasi/tuduhan yang tidak ada di kalimat asli? kalau iya, hapus tambahan itu.

Balas HANYA dengan JSON array murni tanpa awalan/akhiran apa pun:
[{"index": 0, "fungsi": "a|b|c|d", "pengganti": "frasa_pengganti_atau_string_kosong"}]`

type spanReplacement struct {
	Index     int    `json:"index"`
	Pengganti string `json:"pengganti"`
}

func buildRewritePrompt(fullText string, spans []toxicSpan) string {
    var sb strings.Builder
    sb.WriteString(fmt.Sprintf("Kalimat Asli: \"%s\"\n\n", fullText))
    sb.WriteString("Daftar kata kasar yang harus diganti:\n")
    
    for i, span := range spans {
        sb.WriteString(fmt.Sprintf("- Index %d: \"%s\"\n", i, span.Matched))
    }
    return sb.String()
}

var jsonArrayRegex = regexp.MustCompile(`(?s)\[.*\]`)
var multipleSpacesRegex = regexp.MustCompile(`\s+`)

func extractJSONArray(text string) string {
	match := jsonArrayRegex.FindString(text)
	if match == "" {
		return "[]"
	}
	return match
}

// applyReplacements menyisipkan pengganti ke posisi asli. Diproses dari
// span TERAKHIR ke PERTAMA agar offset span sebelumnya tidak bergeser
// akibat perubahan panjang teks oleh penggantian span sesudahnya.
func applyReplacements(original string, spans []toxicSpan, replacements []spanReplacement) (string, bool) {
	if len(replacements) < len(spans) {
		return "", false
	}
	replMap := make(map[int]string)
	for _, r := range replacements {
		replMap[r.Index] = strings.TrimSpace(r.Pengganti)
	}

	result := original
	for i := len(spans) - 1; i >= 0; i-- {
		pengganti, exists := replMap[i]
		if !exists {
			return "", false
		}
		result = result[:spans[i].Start] + pengganti + result[spans[i].End:]
	}
	return result, true
}

// ============================================================
// 4. FUNGSI UTAMA
// ============================================================
func GeneratePoliteText(toxicText string) (string, error) {
    spans := findToxicSpans(toxicText)
    if len(spans) == 0 {
        return toxicText, nil
    }

    apiKey := config.GetGroqApiKey()
    if apiKey == "" {
        return "", fmt.Errorf("API KEY KOSONG! Pastikan .env atau variabel sistem sudah diatur")
    }
    url := config.GetGroqApiURL()
    maxRetry := 2

    for attempt := 0; attempt <= maxRetry; attempt++ {
        userPrompt := buildRewritePrompt(toxicText, spans)

        payload := map[string]interface{}{
            "model":       "llama-3.3-70b-versatile",
            "temperature": 0.3, // Turunkan sedikit agar hasilnya lebih konsisten (format JSON)
            "messages": []map[string]string{
                {"role": "system", "content": rewriteSystemPrompt},
                {"role": "user", "content": userPrompt},
            },
        }

        jsonPayload, _ := json.Marshal(payload)
        req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
        req.Header.Set("Authorization", "Bearer "+apiKey)
        req.Header.Set("Content-Type", "application/json")

        client := &http.Client{}
        resp, err := client.Do(req)
        if err != nil {
            return "", fmt.Errorf("koneksi ke Groq terputus: %v", err)
        }

        body, _ := ioutil.ReadAll(resp.Body)
        resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
            return "", fmt.Errorf("groq menolak permintaan (Status %d): %s", resp.StatusCode, string(body))
        }

        var result map[string]interface{}
        if err := json.Unmarshal(body, &result); err != nil {
            return "", fmt.Errorf("gagal membaca JSON Groq: %v", err)
        }
        choices, ok := result["choices"].([]interface{})
        if !ok || len(choices) == 0 {
            return "", fmt.Errorf("struktur balasan AI tidak sesuai ekspektasi")
        }
        message := choices[0].(map[string]interface{})["message"].(map[string]interface{})
        rawContent := message["content"].(string)

        // ====================================================
        // PENTING: Print balasan asli AI untuk debugging!
        // Jika teks AI menolak, Anda bisa melihatnya di Terminal.
        // ====================================================
        fmt.Printf("🛠️ [DEBUG AI RESPONSE - Attempt %d]: %s\n", attempt+1, rawContent)

        var replacements []spanReplacement
        cleanJSON := extractJSONArray(rawContent)
        
        if err := json.Unmarshal([]byte(cleanJSON), &replacements); err != nil {
            fmt.Printf("⚠️ [RETRY %d] Gagal parse JSON dari LLM: %v\n", attempt+1, err)
            continue
        }

        finalText, ok := applyReplacements(toxicText, spans, replacements)
        if !ok {
            fmt.Printf("⚠️ [RETRY %d] Jumlah pengganti tidak lengkap, mencoba ulang...\n", attempt+1)
            continue
        }

        // ====================================================
        // PENTING: Rapikan spasi ganda ("dasar  lu" -> "dasar lu")
        // ====================================================
        finalText = multipleSpacesRegex.ReplaceAllString(finalText, " ")
        finalText = strings.TrimSpace(finalText)

        if !containsToxic(finalText) && !badGrammarRegex.MatchString(strings.ToLower(finalText)) {
            return finalText, nil
        }
        fmt.Printf("⚠️ [RETRY %d] Hasil masih mengandung kata kasar, mencoba ulang...\n", attempt+1)
    }

    fmt.Println("⚠️ [FALLBACK] LLM AI gagal memproses. Melakukan pemaksaan parafrasa netral.")
    
    fallbackText := toxicText
    for i := len(spans) - 1; i >= 0; i-- {
        // Ganti dari "orang baik" menjadi "keterlaluan" atau "tidak bermoral"
        fallbackText = fallbackText[:spans[i].Start] + "keterlaluan" + fallbackText[spans[i].End:]
    }

    fallbackText = multipleSpacesRegex.ReplaceAllString(fallbackText, " ")
    fallbackText = strings.TrimSpace(fallbackText)
    
    return fallbackText, nil
}