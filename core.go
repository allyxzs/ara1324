
// core.go — ARA 1324 Old Photography Atelier: project planner for historic
// photographic processes. Pure and deterministic, standard library only.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Process struct {
	Name         string
	Materials    []string
	BaseCost     float64 // starter kit
	SessionCost  float64
	PrintCost    float64
	Safety       string
	Steps        []string
}

var Processes = map[string]Process{
	"cyanotype": {"Cyanotype (1842)", []string{"ferric ammonium citrate", "potassium ferricyanide", "cotton paper", "glass contact frame", "UV sunlight"}, 45, 6, 1.2,
		"Low toxicity, but wear gloves and keep chemistry away from food areas.",
		[]string{"Coat paper and dry in the dark", "Make contact negatives", "Expose in sunlight", "Wash in water until blue deepens", "Dry flat and mount"}},
	"pinhole": {"Pinhole (camera obscura)", []string{"light-tight box or tin", "brass shim with pinhole", "photo paper or film", "black tape", "tripod"}, 30, 4, 0.8,
		"No chemistry if using paper negatives developed later; mind sharp tin edges.",
		[]string{"Build and light-seal the camera", "Test exposure times", "Shoot the series", "Develop paper negatives", "Scan or contact-print"}},
	"gelatin-silver": {"Gelatin silver (1871)", []string{"B&W film", "developer", "stop bath", "fixer", "enlarger or contact frame", "RC paper"}, 120, 14, 2.5,
		"Ventilate the darkroom, wear gloves, never mix fixer with acids in closed containers.",
		[]string{"Shoot two rolls on the theme", "Develop film", "Make contact sheets", "Print selected frames", "Wash, dry and sequence"}},
	"albumen": {"Albumen (1855)", []string{"egg whites", "silver nitrate", "thin paper", "glass negatives or transparencies", "contact frame"}, 90, 12, 3.0,
		"Silver nitrate stains and is an oxidiser: gloves, goggles, labelled bottles.",
		[]string{"Salt and coat paper with albumen", "Sensitise with silver nitrate", "Contact-print in sunlight", "Tone and fix", "Mount on card"}},
	"instant": {"Instant film (1948)", []string{"instant camera", "instant film packs", "notebook", "album"}, 80, 18, 1.0,
		"Do not puncture film packs; dispose of empty packs per local rules.",
		[]string{"Scout locations", "Shoot one pack per session", "Annotate each print", "Sequence the story", "Assemble the album"}},
}

type PlanInput struct {
	Theme    string  `json:"theme"`
	Process  string  `json:"process"`
	Sessions int     `json:"sessions"`
	Prints   int     `json:"prints"`
	Budget   float64 `json:"budget"`
}

type Plan struct {
	Agente    string                 `json:"agente"`
	Theme     string                 `json:"theme"`
	Process   string                 `json:"process"`
	Materials []string               `json:"materials"`
	Costs     map[string]float64     `json:"costs"`
	Within    bool                   `json:"withinBudget"`
	Schedule  []string               `json:"schedule"`
	Steps     []string               `json:"steps"`
	Safety    string                 `json:"safety"`
	Stats     map[string]interface{} `json:"stats"`
	Summary   []string               `json:"summary"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func MakePlan(in PlanInput) (Plan, error) {
	key := strings.ToLower(strings.TrimSpace(in.Process))
	proc, ok := Processes[key]
	if !ok {
		names := make([]string, 0, len(Processes))
		for k := range Processes { names = append(names, k) }
		sort.Strings(names)
		return Plan{}, fmt.Errorf("unknown process %q; choose one of: %s", in.Process, strings.Join(names, ", "))
	}
	if strings.TrimSpace(in.Theme) == "" { return Plan{}, fmt.Errorf("theme must not be empty") }
	if in.Sessions < 1 || in.Sessions > 52 { return Plan{}, fmt.Errorf("sessions must be between 1 and 52") }
	if in.Prints < 1 || in.Prints > 1000 { return Plan{}, fmt.Errorf("prints must be between 1 and 1000") }
	if in.Budget <= 0 { return Plan{}, fmt.Errorf("budget must be positive") }
	sessions := round2(proc.SessionCost * float64(in.Sessions))
	prints := round2(proc.PrintCost * float64(in.Prints))
	total := round2(proc.BaseCost + sessions + prints)
	within := total <= in.Budget
	schedule := []string{"Week 1: research the process and scout the theme"}
	for i := 1; i <= in.Sessions; i++ {
		schedule = append(schedule, fmt.Sprintf("Week %d: session %d — %s", i+1, i, proc.Steps[(i-1)%len(proc.Steps)]))
	}
	schedule = append(schedule, fmt.Sprintf("Week %d: select, sequence and exhibit %d prints", in.Sessions+2, in.Prints))
	summary := []string{
		fmt.Sprintf("Project %q in %s: %d sessions, %d prints.", in.Theme, proc.Name, in.Sessions, in.Prints),
		fmt.Sprintf("Materials: %s.", strings.Join(proc.Materials, ", ")),
		fmt.Sprintf("Costs: starter %.2f + sessions %.2f + prints %.2f = %.2f (budget %.2f).", proc.BaseCost, sessions, prints, total, in.Budget),
	}
	if within {
		summary = append(summary, fmt.Sprintf("Within budget, %.2f to spare.", round2(in.Budget-total)))
	} else {
		summary = append(summary, fmt.Sprintf("OVER budget by %.2f — cut prints or sessions, or raise the budget.", round2(total-in.Budget)))
	}
	summary = append(summary, "Safety: "+proc.Safety)
	return Plan{
		Agente: "ara1324", Theme: in.Theme, Process: proc.Name, Materials: proc.Materials,
		Costs: map[string]float64{"starter": proc.BaseCost, "sessions": sessions, "prints": prints, "total": total, "budget": in.Budget},
		Within: within, Schedule: schedule, Steps: proc.Steps, Safety: proc.Safety,
		Stats: map[string]interface{}{"sessions": in.Sessions, "prints": in.Prints, "totalCost": total, "weeks": in.Sessions + 2},
		Summary: summary,
	}, nil
}

var DemoInput = PlanInput{Theme: "Grandparents street in 1960", Process: "cyanotype", Sessions: 4, Prints: 12, Budget: 300}

func Demo() Plan { p, _ := MakePlan(DemoInput); return p }

func DemoText() string {
	return "ARA 1324 · Old Photography Atelier — offline demo (fictional fixed project)\n" +
		strings.Join(Demo().Summary, "\n") + "\n"
}

func ChartSVG() string {
	p := Demo()
	rows := []struct{ label string; value float64 }{
		{"Starter kit", p.Costs["starter"]}, {"Sessions", p.Costs["sessions"]},
		{"Prints", p.Costs["prints"]}, {"Total", p.Costs["total"]}, {"Budget", p.Costs["budget"]},
	}
	var b strings.Builder
	h := 80 + len(rows)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" width=\"760\" height=\"%d\">\n", h, h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#03150b\"/><text x=\"16\" y=\"34\" font-family=\"sans-serif\" font-size=\"20\" font-weight=\"bold\" fill=\"#ecfdf5\">ARA 1324 · project costs</text>\n", h)
	for i, r := range rows {
		y := 56 + i*44
		w := int(r.value * 1.35)
		fmt.Fprintf(&b, "<text x=\"16\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#ecfdf5\">%s</text><rect x=\"240\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"6\" fill=\"#4ade80\"/><text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#4ade80\">%.2f</text>\n",
			y+18, r.label, y, w, 252+w, y+18, r.value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
