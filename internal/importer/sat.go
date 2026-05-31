package importer

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// SATImportAll runs pdftotext on every test PDF in `inDir` and writes one
// markdown deck per (test, section) pair under `outDir`. Returns the list of
// files written and the total card count.
//
// Expected input filename pattern (College Board's convention):
//   sat-practice-test-N-digital.pdf          (questions)
//   sat-practice-test-N-answers-digital.pdf  (answer key)
//
// Output: <outDir>/test-N-rw.md and <outDir>/test-N-math.md.
//
// pdftotext (poppler) must be on PATH.
func SATImportAll(inDir, outDir string) (written []string, totalCards int, err error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return nil, 0, fmt.Errorf("pdftotext not found; install poppler (pacman -S poppler / apt install poppler-utils)")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, 0, err
	}

	// Find every "...test-N-digital.pdf" with a matching answers file.
	entries, err := os.ReadDir(inDir)
	if err != nil {
		return nil, 0, err
	}
	have := map[int]struct {
		q, a string
	}{}
	reTest := regexp.MustCompile(`^sat-practice-test-(\d+)-digital\.pdf$`)
	reAns := regexp.MustCompile(`^sat-practice-test-(\d+)-answers-digital\.pdf$`)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if m := reAns.FindStringSubmatch(e.Name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			x := have[n]
			x.a = filepath.Join(inDir, e.Name())
			have[n] = x
		} else if m := reTest.FindStringSubmatch(e.Name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			x := have[n]
			x.q = filepath.Join(inDir, e.Name())
			have[n] = x
		}
	}
	if len(have) == 0 {
		return nil, 0, fmt.Errorf("no SAT test PDFs found in %s", inDir)
	}

	// Stable order: by test number.
	var nums []int
	for n := range have {
		nums = append(nums, n)
	}
	sort.Ints(nums)

	// Parallelize across tests. pdftoppm + pdftotext are both CPU-bound per file
	// and the tests are independent, so this scales linearly with cores.
	type result struct {
		n    int
		rw   parsedSection
		math parsedSection
		err  error
	}
	jobs := nums
	resCh := make(chan result, len(jobs))
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for _, n := range jobs {
		pair := have[n]
		if pair.q == "" || pair.a == "" {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(n int, qpath, apath string) {
			defer wg.Done()
			defer func() { <-sem }()
			rw, math, err := importOneTest(n, qpath, apath, outDir)
			resCh <- result{n: n, rw: rw, math: math, err: err}
		}(n, pair.q, pair.a)
	}
	go func() { wg.Wait(); close(resCh) }()

	// Collect into a map so the final ordering by test number stays stable.
	results := map[int]result{}
	for r := range resCh {
		if r.err != nil {
			fmt.Fprintf(os.Stderr, "skip test %d: %v\n", r.n, r.err)
			continue
		}
		results[r.n] = r
	}
	for _, n := range nums {
		r, ok := results[n]
		if !ok {
			continue
		}
		for _, sec := range []parsedSection{r.rw, r.math} {
			if len(sec.cards) == 0 {
				continue
			}
			path := filepath.Join(outDir, fmt.Sprintf("test-%d-%s.md", n, sec.shortName))
			if err := os.WriteFile(path, []byte(sec.renderMarkdown(n)), 0o644); err != nil {
				return written, totalCards, err
			}
			written = append(written, path)
			totalCards += len(sec.cards)
		}
	}
	return written, totalCards, nil
}

type parsedSection struct {
	shortName   string // "rw" or "math"
	displayName string // "Reading & Writing" or "Math"
	cards       []satCard
}

type satCard struct {
	module     int    // 1 or 2
	num        int    // question number within the section
	difficulty string // air/easy/medium/hard
	stem       string
	choices    []string // 4 choices; nil for free response
	correctIdx int      // 0-3 for MCQ
	answer     string   // for free response
	explain    string   // first sentence(s) of the answer explanation
	image      string   // relative path to a page image, if attached
}

func (s parsedSection) renderMarkdown(testNum int) string {
	var b strings.Builder
	tag := s.shortName
	fmt.Fprintf(&b, "---\nname: SAT Test %d — %s\ntags: [sat, %s, test%d]\n---\n\n", testNum, s.displayName, tag, testNum)
	for i, c := range s.cards {
		if i > 0 {
			b.WriteString("\n---\n\n")
		}
		if c.choices == nil {
			fmt.Fprintf(&b, "# [%s] %s\n%s\n", c.difficulty, c.stem, c.answer)
			if c.explain != "" {
				fmt.Fprintf(&b, "\n%s\n", c.explain)
			}
			if c.image != "" {
				fmt.Fprintf(&b, "\n![figure](%s)\n", c.image)
			}
			continue
		}
		fmt.Fprintf(&b, "# [%s] Q: %s\n", c.difficulty, c.stem)
		for ci, ch := range c.choices {
			mark := " "
			if ci == c.correctIdx {
				mark = "x"
			}
			fmt.Fprintf(&b, "- [%s] %s\n", mark, ch)
		}
		if c.explain != "" {
			fmt.Fprintf(&b, "> %s\n", c.explain)
		}
		if c.image != "" {
			fmt.Fprintf(&b, "![figure](%s)\n", c.image)
		}
	}
	return b.String()
}

func importOneTest(testNum int, qPDF, aPDF, outDir string) (rw, math parsedSection, err error) {
	qTxt, err := runPdftotext(qPDF, false)
	if err != nil {
		return rw, math, err
	}
	aTxt, err := runPdftotext(aPDF, false)
	if err != nil {
		return rw, math, err
	}
	answers := parseSATAnswers(aTxt)
	rwQs, mathQs := parseSATQuestions(qTxt)

	// Extract every page of the question PDF as PNG to <outDir>/_figures/test-N/.
	// Cards then reference these via a relative path. We do this before merging so
	// the image attach step has files to point at.
	figs, err := extractPagesPNG(qPDF, outDir, testNum)
	if err != nil {
		// Non-fatal: continue without images.
		fmt.Fprintf(os.Stderr, "warn: image extract failed for test %d: %v\n", testNum, err)
		figs = nil
	}

	rw = parsedSection{shortName: "rw", displayName: "Reading & Writing", cards: mergeQA(rwQs, answers, "rw", figs, false)}
	math = parsedSection{shortName: "math", displayName: "Math", cards: mergeQA(mathQs, answers, "math", figs, true)}
	return rw, math, nil
}

// extractedFigures bundles a relative dir + a per-page filename map. pdftoppm
// pads page numbers to the width of the total page count, so the right way to
// reference a page is to read what pdftoppm actually wrote.
type extractedFigures struct {
	relDir   string         // path relative to deck file dir, e.g. "_figures/test-4"
	pageFile map[int]string // 1-based page -> filename (e.g. 34 -> "page-34.png")
}

// extractPagesPNG runs pdftoppm to render each page of the PDF as a PNG into
// <outDir>/_figures/test-N/page-NN.png and returns a map from page number to
// the actual filename pdftoppm produced.
func extractPagesPNG(pdf, outDir string, testNum int) (*extractedFigures, error) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return nil, err
	}
	rel := filepath.Join("_figures", fmt.Sprintf("test-%d", testNum))
	abs := filepath.Join(outDir, rel)
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	cmd := exec.Command("pdftoppm", "-png", "-r", "90", pdf, filepath.Join(abs, "page"))
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	// Scan output: filenames look like page-NN.png with N = page count width.
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	pageFile := map[int]string{}
	re := regexp.MustCompile(`^page-0*(\d+)\.png$`)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := re.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		p, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		pageFile[p] = e.Name()
	}
	return &extractedFigures{relDir: rel, pageFile: pageFile}, nil
}

func runPdftotext(pdf string, layout bool) (string, error) {
	args := []string{}
	if layout {
		args = append(args, "-layout")
	}
	args = append(args, pdf, "-")
	out, err := exec.Command("pdftotext", args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// --- Answer-key parser ------------------------------------------------------

type satAnswer struct {
	section    string // "rw" or "math"
	module     int
	num        int
	correctIdx int    // 0=A, 1=B, 2=C, 3=D; -1 for free response
	answer     string // for free response
	explain    string
}

func parseSATAnswers(txt string) map[string]satAnswer {
	out := map[string]satAnswer{} // key: "rw:1:1" = section:module:num
	lines := strings.Split(txt, "\n")
	curSection := ""
	curModule := 0
	reHeader := regexp.MustCompile(`(?i)(READING AND WRITING|MATH)\s*[:\-]?\s*MODULE\s*(\d)`)
	reQ := regexp.MustCompile(`^\s*QUESTION\s+(\d+)\s*$`)
	// Matches both "Choice B is the best answer" (R&W) and "Choice B is correct." (Math).
	reCorrect := regexp.MustCompile(`Choice\s+([A-D])\s+is\s+(?:the\s+(?:best|correct)\s+answer|correct)`)
	reFree := regexp.MustCompile(`(?i)The correct answer is\s+(.+?)\.`)

	curQ := -1
	var explainBuf []string
	flush := func() {
		if curQ < 0 || curSection == "" {
			return
		}
		ex := strings.Join(explainBuf, " ")
		ex = collapseSpaces(ex)
		correctIdx := -1
		answer := ""
		if m := reCorrect.FindStringSubmatch(ex); m != nil {
			correctIdx = int(m[1][0] - 'A')
		} else if m := reFree.FindStringSubmatch(ex); m != nil {
			answer = strings.TrimSpace(m[1])
		}
		// Trim explanation to ~2 sentences.
		brief := briefExplain(ex)
		key := fmt.Sprintf("%s:%d:%d", curSection, curModule, curQ)
		out[key] = satAnswer{
			section:    curSection,
			module:     curModule,
			num:        curQ,
			correctIdx: correctIdx,
			answer:     answer,
			explain:    brief,
		}
		explainBuf = explainBuf[:0]
	}
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if m := reHeader.FindStringSubmatch(t); m != nil {
			flush()
			head := strings.ToLower(m[1])
			if strings.Contains(head, "reading") {
				curSection = "rw"
			} else {
				curSection = "math"
			}
			curModule, _ = strconv.Atoi(m[2])
			curQ = -1
			continue
		}
		if m := reQ.FindStringSubmatch(t); m != nil {
			flush()
			curQ, _ = strconv.Atoi(m[1])
			continue
		}
		if curQ >= 0 && t != "" && !isAnswerNoise(t) {
			explainBuf = append(explainBuf, t)
		}
	}
	flush()
	return out
}

func isAnswerNoise(line string) bool {
	if strings.Contains(line, "SAT ANSWER EXPLANATIONS") {
		return true
	}
	if strings.HasPrefix(line, "SAT PRACTICE TEST") {
		return true
	}
	if strings.Contains(line, "© ") {
		return true
	}
	return false
}

func briefExplain(ex string) string {
	// First sentence, or first ~220 chars at a sentence boundary.
	ex = strings.TrimSpace(ex)
	if ex == "" {
		return ""
	}
	if i := strings.Index(ex, ". "); i > 0 && i < 240 {
		return strings.TrimSpace(ex[:i+1])
	}
	if len(ex) > 240 {
		return strings.TrimSpace(ex[:240]) + "…"
	}
	return ex
}

func collapseSpaces(s string) string {
	parts := strings.Fields(s)
	return strings.Join(parts, " ")
}

// --- Question parser --------------------------------------------------------

func parseSATQuestions(txt string) (rw, math []rawQuestion) {
	// Strategy: walk lines tracking section + module via headers. Each question is
	// delimited by a contiguous A) / B) / C) / D) quartet. Stem = text between the
	// previous question's D-line and this question's A-line. Question numbers are
	// assigned sequentially per module, starting at 1.
	lines := strings.Split(txt, "\n")
	choiceRE := regexp.MustCompile(`^([A-D])\)\s+(.*)$`)
	reModule := regexp.MustCompile(`^\s*Module\s*$`)
	reSection := regexp.MustCompile(`(?i)^\s*(Reading and Writing|Math)\s*$`)

	curSection := ""
	curModule := 0
	perModuleNum := map[string]int{} // counter keyed by section:module

	// Buffer non-choice lines as candidate-stem; when a complete A→D quartet appears
	// in sequence, finalize one question.
	var stemBuf []string
	var choiceTexts [4]string
	expecting := 0 // 0 expects A, 1 expects B, etc; 4 means complete

	// Skip the "DIRECTIONS" block that appears at the start of each section.
	inDirections := false

	// pdftotext emits form-feed (\f) between pages. We count occurrences in the
	// raw text and bump page on each one. Pre-process: split on \f explicitly.
	rawWithPages := strings.ReplaceAll(txt, "\f", "\n\fPAGE\f\n")
	lines = strings.Split(rawWithPages, "\n")
	curPage := 1

	finalize := func() {
		if expecting != 4 {
			return
		}
		if curSection == "" {
			expecting = 0
			return
		}
		mod := curModule
		if mod == 0 {
			mod = 1
		}
		key := fmt.Sprintf("%s:%d", curSection, mod)
		perModuleNum[key]++
		num := perModuleNum[key]
		stem := cleanStem(joinSmart(stemBuf))
		stem = trimStemArtifacts(stem)
		if len(stem) >= 10 {
			q := rawQuestion{
				num:     num,
				module:  mod,
				section: curSection,
				stem:    stem,
				choices: []string{choiceTexts[0], choiceTexts[1], choiceTexts[2], choiceTexts[3]},
				page:    curPage,
			}
			if curSection == "rw" {
				rw = append(rw, q)
			} else {
				math = append(math, q)
			}
		}
		stemBuf = stemBuf[:0]
		choiceTexts = [4]string{}
		expecting = 0
	}

	pendingModule := false
	for _, raw := range lines {
		t := strings.TrimSpace(raw)
		// Page-boundary marker injected above.
		if t == "PAGE" {
			curPage++
			continue
		}

		if pendingModule {
			if t == "" {
				continue // tolerate blank lines between "Module" and the digit
			}
			if n, err := strconv.Atoi(t); err == nil && (n == 1 || n == 2) {
				curModule = n
				pendingModule = false
				continue
			}
			pendingModule = false
		}
		if reModule.MatchString(t) {
			pendingModule = true
			continue
		}
		if m := reSection.FindStringSubmatch(t); m != nil {
			// If a partial question is in flight, drop it.
			stemBuf = stemBuf[:0]
			choiceTexts = [4]string{}
			expecting = 0
			if strings.EqualFold(m[1], "Math") {
				curSection = "math"
			} else {
				curSection = "rw"
			}
			continue
		}
		// Skip the directions block that prefaces each section.
		if t == "DIRECTIONS" {
			inDirections = true
			continue
		}
		if inDirections {
			// End of directions is signaled by a canonical closing sentence.
			// R&W ends with "single best answer.", Math with "your circled answer."
			// (the very last line of the math directions block).
			if strings.Contains(t, "single best answer.") ||
				strings.Contains(t, "your circled answer") {
				inDirections = false
				stemBuf = stemBuf[:0]
			}
			continue
		}
		if isQuestionNoise(t) {
			continue
		}
		// Skip lone integers — they're page-footer markers in pdftotext output.
		if _, err := strconv.Atoi(t); err == nil {
			continue
		}
		if m := choiceRE.FindStringSubmatch(t); m != nil {
			letterIdx := int(m[1][0] - 'A')
			if letterIdx == expecting {
				choiceTexts[letterIdx] = m[2]
				expecting++
				if expecting == 4 {
					finalize()
				}
				continue
			}
			// Out-of-order letter: a continuation that happens to start with a letter
			// could be misclassified. Reset choice state to avoid contamination.
			if letterIdx == 0 {
				// Restart from A — could be the start of the next question's choices
				// without our having seen D for the previous one (extraction artifact).
				stemBuf = append(stemBuf, "") // nothing to add
				choiceTexts = [4]string{}
				choiceTexts[0] = m[2]
				expecting = 1
				continue
			}
			// Otherwise skip this stray line.
			continue
		}
		// Continuation of the current choice if we're mid-quartet.
		if expecting > 0 && expecting < 4 && t != "" {
			choiceTexts[expecting-1] += " " + t
			continue
		}
		// Stem text.
		if t != "" {
			stemBuf = append(stemBuf, t)
		}
	}
	return rw, math
}

// trimStemArtifacts removes prefix junk that sometimes ends up in the stem
// buffer (pdftotext mangling of figures/axes, stray "Module" labels, etc.) and
// drops the first run of tokens that look like figure-extraction noise.
func trimStemArtifacts(s string) string {
	s = collapseSpaces(s)
	// Drop a leading run of tokens that look like figure/axis junk: tokens
	// containing <>{}\| , standalone short non-words, or pure punctuation.
	tokens := strings.Fields(s)
	junk := func(tok string) bool {
		if tok == "" {
			return true
		}
		if strings.ContainsAny(tok, "<>{}\\|") {
			return true
		}
		if strings.HasPrefix(tok, "::") || strings.HasPrefix(tok, "..") {
			return true
		}
		// Drop any token shorter than 3 chars — too short to be a real first word.
		// (Real questions start with capitalized words like "Which", "What", "If",
		// "The", "A", etc. Even "If" is short, but it's followed by content.)
		if len(tok) <= 2 {
			return true
		}
		// Tokens like "1-." or "..0" — mostly punctuation with a digit/letter.
		nonAlpha := 0
		for _, r := range tok {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
				nonAlpha++
			}
		}
		if nonAlpha >= 2 && len(tok) <= 5 {
			return true
		}
		return false
	}
	// Skip leading junk tokens until we find a "real" word starting a sentence
	// (capital letter, 3+ letters).
	start := 0
	for start < len(tokens) {
		t := tokens[start]
		if junk(t) {
			start++
			continue
		}
		// Also skip standalone tiny numbers (axis tick labels).
		if _, err := strconv.Atoi(t); err == nil && len(t) <= 2 {
			start++
			continue
		}
		// First "real-looking" word.
		break
	}
	cleaned := strings.Join(tokens[start:], " ")
	// Drop a leading bullet-list "directions remainder" block if it slipped through.
	for _, prefix := range []string{
		"DIRECTIONS ",
		"For multiple-choice questions",
		"For student-produced response",
	} {
		if i := strings.Index(cleaned, prefix); i >= 0 {
			rest := cleaned[i:]
			if j := strings.Index(rest, ". "); j > 0 {
				cleaned = cleaned[i+j+2:]
			}
		}
	}
	return strings.TrimSpace(cleaned)
}

type rawQuestion struct {
	num     int
	module  int
	section string
	stem    string
	choices []string // exactly 4 for MCQ; nil for free response
	page    int      // 1-based PDF page where the question's choices completed
}

func parseQuestionBlock(num, module int, lines []string) *rawQuestion {
	// Find lines starting with "A) ", "B) ", "C) ", "D) ".
	choiceRE := regexp.MustCompile(`^([A-D])\)\s+(.*)$`)
	type ch struct {
		idx int
		txt string
	}
	var choices []ch
	choiceStart := -1
	for i, l := range lines {
		if m := choiceRE.FindStringSubmatch(l); m != nil {
			if choiceStart == -1 {
				choiceStart = i
			}
			letterIdx := int(m[1][0] - 'A')
			// Continuation: if previous was a choice and this line doesn't start with A-D,
			// we'll fold below.
			choices = append(choices, ch{idx: letterIdx, txt: m[2]})
		}
	}
	q := &rawQuestion{num: num, module: module}
	if choiceStart >= 0 && len(choices) >= 4 {
		// Fold any continuation lines that follow a choice but aren't themselves a choice.
		expandedChoices := make([]string, 4)
		ci := -1
		for i := choiceStart; i < len(lines); i++ {
			l := lines[i]
			if m := choiceRE.FindStringSubmatch(l); m != nil {
				ci = int(m[1][0] - 'A')
				if ci >= 0 && ci < 4 {
					expandedChoices[ci] = m[2]
				}
			} else if ci >= 0 && ci < 4 && l != "" && !isQuestionNoise(l) {
				expandedChoices[ci] += " " + l
			}
		}
		// Verify we got all four.
		ok := true
		for _, c := range expandedChoices {
			if strings.TrimSpace(c) == "" {
				ok = false
				break
			}
		}
		if !ok {
			return nil
		}
		// Stem = everything before choiceStart, joined.
		stem := strings.TrimSpace(joinSmart(lines[:choiceStart]))
		stem = cleanStem(stem)
		if stem == "" || len(stem) < 10 {
			return nil
		}
		q.stem = stem
		q.choices = expandedChoices
		return q
	}
	// Free-response (Math only typically). Skip these for now to keep it simple.
	return nil
}

func isQuestionNoise(t string) bool {
	switch {
	case t == "":
		return true
	case strings.Contains(t, "Unauthorized copying"):
		return true
	case strings.HasPrefix(t, "CO NTI N U E"), strings.HasPrefix(t, "CONTINUE"), strings.HasPrefix(t, "STOP"):
		return true
	case t == "Module" || t == "Section":
		return true
	case strings.HasPrefix(t, "..."):
		return true
	case strings.HasPrefix(t, "------"), strings.HasPrefix(t, "─"):
		return true
	}
	return false
}

func joinSmart(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			if i > 0 {
				b.WriteString("\n")
			}
			continue
		}
		if b.Len() > 0 {
			last := b.String()[b.Len()-1]
			if last != '\n' && last != ' ' {
				b.WriteString(" ")
			}
		}
		b.WriteString(l)
	}
	return b.String()
}

func cleanStem(s string) string {
	s = strings.ReplaceAll(s, "_______", "____")
	s = collapseSpaces(s)
	return s
}

// --- Merge -----------------------------------------------------------------

func mergeQA(qs []rawQuestion, answers map[string]satAnswer, section string, figs *extractedFigures, alwaysAttach bool) []satCard {
	var out []satCard
	for _, q := range qs {
		key := fmt.Sprintf("%s:%d:%d", section, q.module, q.num)
		a, ok := answers[key]
		if !ok || a.correctIdx < 0 || a.correctIdx > 3 {
			continue
		}
		card := satCard{
			module:     q.module,
			num:        q.num,
			difficulty: difficultyForModule(q.module, q.num),
			stem:       q.stem,
			choices:    q.choices,
			correctIdx: a.correctIdx,
			explain:    a.explain,
		}
		// Attach the page PNG when the question references a figure, or
		// unconditionally for the Math section (formulas / diagrams are common).
		if figs != nil && q.page > 0 && (alwaysAttach || mentionsFigure(q.stem)) {
			if name, ok := figs.pageFile[q.page]; ok {
				card.image = filepath.Join(figs.relDir, name)
			}
		}
		out = append(out, card)
	}
	return out
}

// mentionsFigure returns true if a stem references a figure / graph / table /
// diagram that pdftotext can't represent.
func mentionsFigure(stem string) bool {
	low := strings.ToLower(stem)
	for _, kw := range []string{
		"the figure", "shown in the figure", "the graph", "the bar graph",
		"the line graph", "the scatterplot", "the scatter plot", "the chart",
		"the diagram", "the table shows", "the table above", "the table below",
		"shown above", "shown below", "as shown", "in the figure",
		"in the equation above", "the equation shown", "the function shown",
		"the points shown", "represents the", "represented by the",
	} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// difficultyForModule assigns a difficulty based on which module + question
// position. This is a heuristic since the source PDFs don't carry official
// difficulty markers — Module 1 leans easy→medium across its run, Module 2
// alternates the easier and harder adaptive variants.
func difficultyForModule(module, num int) string {
	if module == 1 {
		switch {
		case num <= 4:
			return "air"
		case num <= 10:
			return "easy"
		case num <= 22:
			return "medium"
		default:
			return "hard"
		}
	}
	// Module 2: the digital test ships both easier+harder variants packed
	// together. We assume the first ~half is the harder set, second ~half easier.
	// This isn't perfect but produces a useful spread.
	if num <= 22 {
		return "hard"
	}
	return "easy"
}

// --- Helpers --------------------------------------------------------------

// Debug exports for internal poking.

type DebugQ struct {
	Num     int
	Module  int
	Stem    string
	Choices []string
}

type DebugA struct {
	CorrectIdx int
	Explain    string
}

func DebugParseQuestions(txt string) (rw, math []DebugQ) {
	r, m := parseSATQuestions(txt)
	for _, q := range r {
		rw = append(rw, DebugQ{Num: q.num, Module: q.module, Stem: q.stem, Choices: q.choices})
	}
	for _, q := range m {
		math = append(math, DebugQ{Num: q.num, Module: q.module, Stem: q.stem, Choices: q.choices})
	}
	return
}

func DebugParseAnswers(txt string) map[string]DebugA {
	m := parseSATAnswers(txt)
	out := map[string]DebugA{}
	for k, v := range m {
		out[k] = DebugA{CorrectIdx: v.correctIdx, Explain: v.explain}
	}
	return out
}

// CountDeckFiles returns the number of .md files in dir (one level deep), used
// for reporting after an import.
func CountDeckFiles(dir string) int {
	n := 0
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			n++
		}
		return nil
	})
	return n
}
