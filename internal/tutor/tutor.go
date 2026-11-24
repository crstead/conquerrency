// Package tutor runs the Tutor chat and Tutor Verdicts for an Attempt on
// top of an agent CLI backend. The exercise, Rubric and Reference solution
// go in the instructions once; each message carries the learner's code and
// check results only when they've changed. Hard gates (passing checks,
// stated reasoning) are enforced here, not left to the model (ADR 0001).
package tutor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"text/template"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// PromptVersion names the prompt templates in use; it's recorded with
// each Tutor-graded Attempt so grading drift can be traced.
const PromptVersion = "v1"

//go:embed prompts
var promptFS embed.FS

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).ParseFS(promptFS, "prompts/"+PromptVersion+"/*.md"))

// Tutor talks to one backend.
type Tutor struct {
	b backend.Backend
}

// New returns a Tutor using b.
func New(b backend.Backend) *Tutor { return &Tutor{b: b} }

// Name is the backend's name.
func (t *Tutor) Name() string { return t.b.Name() }

// Conversation is the Tutor side of an Attempt's chat, saved with the
// Attempt in progress so it can be resumed.
type Conversation struct {
	Backend string `json:"backend"`
	Session string `json:"session"`
	// Hashes of the context last sent, so unchanged context isn't resent.
	Code  string `json:"code,omitempty"`
	Check string `json:"check,omitempty"`
	Run   string `json:"run,omitempty"`
}

// Input is the state of the Attempt, or of the Drill Rep, at the time of a
// message.
type Input struct {
	Exercise     *exercise.Exercise // nil during a Rep
	Drill        *exercise.Drill    // set during a Rep
	ConceptTitle string             // for a Drill, its Concept tags' titles, if any
	Code         check.Files        // the learner's current workspace code
	Check        string             // latest check results, if any
	Run          string             // latest /run output, if any
	Transcript   []attempts.Message // the chat before this message
}

// Say sends a learner message and returns the Tutor's reply.
func (t *Tutor) Say(ctx context.Context, c *Conversation, in Input, msg string) (string, error) {
	return t.turn(ctx, c, in, "<learner_message>\n"+msg+"\n</learner_message>", nil)
}

// turn sends one prompt with whatever context changed. If the saved
// conversation can't be continued it starts a fresh one, replaying the
// chat so far.
func (t *Tutor) turn(ctx context.Context, c *Conversation, in Input, body string, schema []byte) (string, error) {
	if c.Backend != t.b.Name() {
		*c = Conversation{Backend: t.b.Name()}
	}
	system, err := systemPrompt(in)
	if err != nil {
		return "", err
	}
	send := func() (backend.Response, error) {
		next := *c
		prompt := contextBlocks(&next, in) + body
		r, err := t.b.Turn(ctx, backend.Request{Session: c.Session, System: system, Prompt: prompt, Schema: schema})
		if err == nil {
			next.Session = r.Session
			*c = next
		}
		return r, err
	}
	r, err := send()
	if err != nil && c.Session != "" && ctx.Err() == nil {
		*c = Conversation{Backend: t.b.Name()}
		r, err = send()
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(r.Text), nil
}

// contextBlocks is the context to send ahead of a message: the earlier chat
// when starting a fresh conversation, then code, check results and run
// output if they changed since they were last sent. It records what it
// sent in c.
func contextBlocks(c *Conversation, in Input) string {
	var b strings.Builder
	if c.Session == "" && len(in.Transcript) > 0 {
		b.WriteString("<earlier_chat>\nThis chat started earlier; here it is so far.\n")
		for _, m := range in.Transcript {
			fmt.Fprintf(&b, "[%s] %s\n", m.Role, m.Text)
		}
		b.WriteString("</earlier_chat>\n\n")
	}
	if h := hash(filesText(in.Code)); h != c.Code {
		fmt.Fprintf(&b, "<learner_code>\nThe learner's current workspace code:\n%s</learner_code>\n\n", filesText(in.Code))
		c.Code = h
	}
	if h := hash(in.Check); in.Check != "" && h != c.Check {
		fmt.Fprintf(&b, "<latest_check>\n%s\n</latest_check>\n\n", in.Check)
		c.Check = h
	}
	if h := hash(in.Run); in.Run != "" && h != c.Run {
		fmt.Fprintf(&b, "<run_output>\nThe learner ran the code (after answering):\n%s\n</run_output>\n\n", in.Run)
		c.Run = h
	}
	return b.String()
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

type namedFile struct{ Name, Body string }

func sortedFiles(fs check.Files) []namedFile {
	var out []namedFile
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		out = append(out, namedFile{name, strings.TrimRight(string(fs[name]), "\n")})
	}
	return out
}

func filesText(fs check.Files) string {
	var b strings.Builder
	for _, f := range sortedFiles(fs) {
		fmt.Fprintf(&b, "--- %s\n%s\n", f.Name, f.Body)
	}
	return b.String()
}

// systemPrompt is the instructions for the exercise or Drill.
func systemPrompt(in Input) (string, error) {
	if k := in.Drill; k != nil {
		return render("drill.md", map[string]any{
			"Title": k.Title, "Concept": in.ConceptTitle, "Spec": strings.TrimSpace(k.Spec),
			"Given": sortedFiles(k.Starter), "Canonical": sortedFiles(k.Canonical),
			"Notes": strings.TrimSpace(k.Notes), "Tests": sortedFiles(k.Tests),
		})
	}
	return render("system.md", systemData(in))
}

func systemData(in Input) map[string]any {
	e := in.Exercise
	d := map[string]any{
		"Kind": string(e.Kind), "Title": e.Title, "Concept": in.ConceptTitle, "Difficulty": e.Difficulty,
		"Prompt": strings.TrimSpace(e.Prompt), "Given": sortedFiles(e.Workspace()),
		"Explanation": strings.TrimSpace(e.Explanation),
	}
	if e.Kind == exercise.Construction {
		d["Solution"] = sortedFiles(e.ReferenceFiles())
		d["Tests"] = sortedFiles(e.Tests)
	} else {
		d["Tests"] = sortedFiles(e.Probe)
	}
	return d
}

func render(name string, data any) (string, error) {
	var b bytes.Buffer
	if err := templates.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return b.String(), nil
}

// Gates are the hard requirements for a pass, checked by the app.
type Gates struct {
	ChecksPass bool // Construction: the Standard checks and Bespoke tests pass
	Reasoned   bool // the learner stated their reasoning in the chat
}

// Point is the Tutor's judgement of one Rubric point.
type Point struct {
	Point  int    `json:"point"`
	Status string `json:"status"` // matched, missed or wrong
	Note   string `json:"note"`
}

// Verdict is a Tutor Verdict.
type Verdict struct {
	Outcome          attempts.Outcome `json:"outcome"`
	Rubric           []Point          `json:"rubric"`
	Independence     string           `json:"independence"` // independent, helped or tutor-led
	IndependenceNote string           `json:"independence_note"`
	OutsideRubric    []string         `json:"outside_rubric"`
	Justification    string           `json:"justification"`
	// Capped lists why the app lowered the Tutor's outcome, if it did.
	Capped []string `json:"-"`
}

const verdictSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["outcome", "rubric", "independence", "independence_note", "outside_rubric", "justification"],
  "properties": {
    "outcome": {"type": "string", "enum": ["pass", "partly correct", "fail"]},
    "rubric": {"type": "array", "items": {
      "type": "object",
      "additionalProperties": false,
      "required": ["point", "status", "note"],
      "properties": {
        "point": {"type": "integer"},
        "status": {"type": "string", "enum": ["matched", "missed", "wrong"]},
        "note": {"type": "string"}
      }
    }},
    "independence": {"type": "string", "enum": ["independent", "helped", "tutor-led"]},
    "independence_note": {"type": "string"},
    "outside_rubric": {"type": "array", "items": {"type": "string"}},
    "justification": {"type": "string"}
  }
}`

// Verdict asks the Tutor for the Verdict on the Attempt, then applies the
// gates and the outcome rules the Tutor was given.
func (t *Tutor) Verdict(ctx context.Context, c *Conversation, in Input, g Gates) (Verdict, error) {
	body, err := render("verdict.md", map[string]any{
		"Rubric": in.Exercise.Rubric, "ChecksPass": g.ChecksPass, "Reasoned": g.Reasoned,
	})
	if err != nil {
		return Verdict{}, err
	}
	text, err := t.turn(ctx, c, in, "<verdict_request>\n"+body+"</verdict_request>\n", []byte(verdictSchema))
	if err != nil {
		return Verdict{}, err
	}
	v, err := parseVerdict(text, len(in.Exercise.Rubric))
	if err != nil {
		return Verdict{}, err
	}
	v.enforce(g)
	return v, nil
}

func parseVerdict(text string, points int) (Verdict, error) {
	var v Verdict
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(text)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, fmt.Errorf("the Tutor's Verdict isn't valid JSON: %w", err)
	}
	var errs []error
	switch v.Outcome {
	case attempts.Pass, attempts.Partly, attempts.Fail:
	default:
		errs = append(errs, fmt.Errorf("outcome %q", v.Outcome))
	}
	switch v.Independence {
	case "independent", "helped", "tutor-led":
	default:
		errs = append(errs, fmt.Errorf("independence %q", v.Independence))
	}
	seen := map[int]bool{}
	for _, p := range v.Rubric {
		switch p.Status {
		case "matched", "missed", "wrong":
		default:
			errs = append(errs, fmt.Errorf("point %d status %q", p.Point, p.Status))
		}
		if p.Point < 1 || p.Point > points || seen[p.Point] {
			errs = append(errs, fmt.Errorf("unexpected Rubric point %d", p.Point))
		}
		seen[p.Point] = true
	}
	if len(seen) != points {
		errs = append(errs, fmt.Errorf("judged %d of %d Rubric points", len(seen), points))
	}
	if err := errors.Join(errs...); err != nil {
		return v, fmt.Errorf("the Tutor's Verdict is malformed: %w", err)
	}
	slices.SortFunc(v.Rubric, func(a, b Point) int { return a.Point - b.Point })
	return v, nil
}

// enforce lowers the outcome to what the gates and rules allow.
func (v *Verdict) enforce(g Gates) {
	limit := func(o attempts.Outcome, why string) {
		if rank(v.Outcome) > rank(o) {
			v.Outcome = o
			v.Capped = append(v.Capped, why)
		}
	}
	if !g.ChecksPass {
		limit(attempts.Partly, "the checks don't pass")
	}
	if !g.Reasoned {
		limit(attempts.Partly, "no reasoning was stated in the chat")
	}
	if v.Independence == "tutor-led" {
		limit(attempts.Fail, "the Tutor did most of the work")
	}
	if v.Independence == "helped" {
		limit(attempts.Partly, "the Tutor's help carried a significant part")
	}
	for _, p := range v.Rubric {
		if p.Status == "wrong" {
			limit(attempts.Fail, fmt.Sprintf("Rubric point %d is wrong", p.Point))
			break
		}
		if p.Status == "missed" {
			limit(attempts.Partly, fmt.Sprintf("Rubric point %d was missed", p.Point))
		}
	}
}

func rank(o attempts.Outcome) int {
	switch o {
	case attempts.Pass:
		return 2
	case attempts.Partly:
		return 1
	}
	return 0
}
