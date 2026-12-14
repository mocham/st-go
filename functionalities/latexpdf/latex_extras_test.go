package latexpdf

import (
	"strings"
	"testing"
)

func TestBorelStyleCommands(t *testing.T) {
	source := `\documentclass{article}
\definecolor{accent}{HTML}{006962}
\definecolor{shade}{HTML}{EFF6F6}
\newcommand{\heading}[1]{\par{\fontsize{17.28}{21}\selectfont\bfseries\sffamily\color{accent}#1\par}\nobreak}
\newcommand{\tablink}[2]{\hyperlink{screen#1.0}{\ifnum\value{page}=#1\bfseries\color{accent}\fi 0#1\enspace #2}}
\newcommand{\screen}[2]{\ifnum#1>1\newpage\fi\pdfbookmark[0]{#2}{screen#1}}
\begin{document}
\fontsize{14.4}{18.4}\selectfont
\screen{1}{First}
\tablink{1}{One}\tablink{2}{Two}
\screen{2}{Second}
\tablink{1}{One}\tablink{2}{Two}
\heading{Heading}
{\setlength{\fboxsep}{9pt}\noindent\colorbox{shade}{\parbox{\dimexpr\linewidth-2\fboxsep\relax}{\centering\fontsize{16}{20}\selectfont $x$}}
{\color{accent}\hrule height .8pt}
\end{document}`

	result := NewRenderer().RenderHTML(source, "borel-style")
	body := string(result.Body)
	if result.MathErrors != 0 || strings.Contains(body, "unknown-command") {
		t.Fatalf("Borel-style commands failed: errors=%d %#v\n%s", result.MathErrors, result.MathErrorExpressions, body)
	}
	for _, wanted := range []string{
		`data-tex-size="1.44"`, `font-size:1.44em`,
		`data-tex-size="1.728"`, `font-family:sans-serif`,
		`id="screen1"`, `id="screen2"`,
		`href="#screen1.0"`, `href="#screen2.0"`,
		`padding:9pt`, `background-color:#eff6f6`,
		`width:calc(100% - 18pt)`, `class="latex-hrule"`,
		`color:#006962`,
	} {
		if !strings.Contains(body, wanted) {
			t.Errorf("rendered body is missing %q: %s", wanted, body)
		}
	}
	// The first tablink is active on page 1; the second screen's first link is not.
	if strings.Count(body, `<strong><span style="color:#006962">`) != 2 {
		t.Errorf("conditional page styling did not follow \\newpage: %s", body)
	}
	for _, unwanted := range []string{`\ifnum`, `\fi`, `\nobreak`, `\selectfont`, `\sffamily`, `\colorbox`, `\parbox`, `\fboxsep`, `\dimexpr`, `\pdfbookmark`, `\hyperlink`, `\value`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("command %q leaked into rendered HTML: %s", unwanted, body)
		}
	}
}

func TestMathGroupingAndSetlengthDeclarations(t *testing.T) {
	source := `\begin{document}
\[
U=\begingroup\setlength{\arraycolsep}{11pt}\renewcommand{\arraystretch}{1.12}\begin{pmatrix}1&0\\F&1\end{pmatrix}\endgroup
\]
\end{document}`
	result := NewRenderer().RenderHTML(source, "math-grouping")
	if result.MathErrors != 0 || strings.Contains(string(result.Body), `class="math-error"`) {
		t.Fatalf("matrix with TeX declarations failed: %#v\n%s", result.MathErrorExpressions, result.Body)
	}
}

func TestGatheredEnvironment(t *testing.T) {
	source := `\begin{document}
\begin{gathered}
a = b + c \\
d = e
\end{gathered}
\end{document}`
	result := NewRenderer().RenderHTML(source, "gathered-environment")
	body := string(result.Body)
	if result.MathErrors != 0 || strings.Contains(body, "unknown-command") {
		t.Fatalf("gathered environment failed: errors=%d %#v\n%s", result.MathErrors, result.MathErrorExpressions, body)
	}
	if !strings.Contains(body, `class="math-display"`) || !strings.Contains(body, `data-tex="\begin{gathered}`) {
		t.Fatalf("gathered environment did not render as display math: %s", body)
	}
	_, pages := PreparePages(source, 2048)
	if len(pages) != 1 || !strings.Contains(pages[0].Source, `\begin{gathered}`) {
		t.Fatalf("gathered environment was split during pagination: %#v", pages)
	}
}

func TestQEDAndNestedBlockEnvironment(t *testing.T) {
	source := `\documentclass{article}
\newcommand{\heading}[1]{{\fontsize{13.8}{17.6}\selectfont #1}}
\begin{document}
\heading{Before}
\begin{center}\begin{tabular*}{\linewidth}{@{\extracolsep{\fill}}ll@{}}
\toprule
A & B \\
\midrule
$\frac{a}{b}$ & text \\
\bottomrule
\end{tabular*}\end{center}
Proof done.\qed
\end{document}`
	result := NewRenderer().RenderHTML(source, "nested-table-qed")
	body := string(result.Body)
	if result.MathErrors != 0 || strings.Contains(body, "unknown-command") {
		t.Fatalf("nested table/qed failed: errors=%d %#v\n%s", result.MathErrors, result.MathErrorExpressions, body)
	}
	if !strings.Contains(body, "□") || !strings.Contains(body, `class="math-display"`) || !strings.Contains(body, "text") {
		t.Fatalf("nested table or qed output missing: %s", body)
	}
}
