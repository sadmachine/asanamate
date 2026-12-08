package asana

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// DateDays parses a date (YYYY-MM-DD) and counts the calendar days from
// today to it, negative when it has passed. ok is false for no or a bad date.
func DateDays(on *string, today time.Time) (date time.Time, days int, ok bool) {
	if on == nil {
		return time.Time{}, 0, false
	}
	date, err := time.Parse(time.DateOnly, *on)
	if err != nil {
		return time.Time{}, 0, false
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return date, int(date.Sub(day).Hours() / 24), true
}

// Ref is a compact Asana object: a gid and a display name.
type Ref struct {
	GID       string `json:"gid"`
	Name      string `json:"name"`
	Color     string `json:"color,omitempty"`     // project color, when requested
	Completed bool   `json:"completed,omitempty"` // a dependency's completion, when requested
}

// Membership places a task in a project section.
type Membership struct {
	Project Ref  `json:"project"`
	Section *Ref `json:"section,omitempty"`
}

// EnumOption is one choice of an enum custom field. Color is Asana's name for
// its color, such as "red" or "cool-gray", and "none" when it has none; list
// and detail requests fill it only for a field's chosen option.
type EnumOption struct {
	GID   string `json:"gid"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// Custom field types (resource_subtype values).
const (
	FieldText      = "text"
	FieldNumber    = "number"
	FieldEnum      = "enum"
	FieldMultiEnum = "multi_enum"
	FieldDate      = "date"
	FieldPeople    = "people"
)

// CustomField is a custom field value on a task.
type CustomField struct {
	GID                string       `json:"gid"`
	Name               string       `json:"name"`
	ResourceSubtype    string       `json:"resource_subtype"`
	RepresentationType string       `json:"representation_type,omitempty"` // refines ResourceSubtype: custom_id, formula
	DisplayValue       *string      `json:"display_value"`
	IsValueReadOnly    bool         `json:"is_value_read_only,omitempty"`
	IsFormulaField     bool         `json:"is_formula_field,omitempty"`
	EnumOptions        []EnumOption `json:"enum_options,omitempty"`
	EnumValue          *EnumOption  `json:"enum_value,omitempty"`
	MultiEnumValues    []EnumOption `json:"multi_enum_values,omitempty"`
	PeopleValue        []Ref        `json:"people_value,omitempty"`
	DateValue          *DateValue   `json:"date_value,omitempty"`
}

// DateValue is a date custom field's value.
type DateValue struct {
	Date string `json:"date"` // YYYY-MM-DD
}

// Task is an Asana task. List endpoints fill a subset of the fields.
type Task struct {
	GID             string        `json:"gid"`
	Name            string        `json:"name"`
	Completed       bool          `json:"completed"`
	DueOn           *string       `json:"due_on,omitempty"`
	DueAt           *string       `json:"due_at,omitempty"`
	StartOn         *string       `json:"start_on,omitempty"`
	Assignee        *Ref          `json:"assignee,omitempty"`
	AssigneeSection *Ref          `json:"assignee_section,omitempty"`
	Memberships     []Membership  `json:"memberships,omitempty"`
	Tags            []Ref         `json:"tags,omitempty"`
	PermalinkURL    string        `json:"permalink_url,omitempty"`
	HTMLNotes       string        `json:"html_notes,omitempty"`
	CustomFields    []CustomField `json:"custom_fields,omitempty"`
	Dependencies    []Ref         `json:"dependencies,omitempty"`
	Dependents      []Ref         `json:"dependents,omitempty"`
	Parent          *Ref          `json:"parent,omitempty"`
	CreatedAt       string        `json:"created_at,omitempty"`
	ModifiedAt      string        `json:"modified_at,omitempty"`
	NumSubtasks     int           `json:"num_subtasks,omitempty"`
}

// DeadlineDate returns the task's due date, or the local date of its due time.
func (t Task) DeadlineDate(loc *time.Location) *string {
	if t.DueOn != nil || t.DueAt == nil {
		return t.DueOn
	}
	deadline, err := time.Parse(time.RFC3339, *t.DueAt)
	if err != nil {
		return nil
	}
	return new(deadline.In(loc).Format(time.DateOnly))
}

// Status is "done" for completed tasks, else "open".
func (t Task) Status() string {
	if t.Completed {
		return "done"
	}
	return "open"
}

// SectionIn returns the task's section name in the given project, or "".
func (t Task) SectionIn(projectGID string) string {
	for _, m := range t.Memberships {
		if m.Project.GID == projectGID && m.Section != nil {
			return m.Section.Name
		}
	}
	return ""
}

// SectionFor returns the section shown for the task in a view: the My Tasks
// section when projectGID is empty, otherwise the section in that project.
func (t Task) SectionFor(projectGID string) string {
	if projectGID != "" {
		return t.SectionIn(projectGID)
	}
	if t.AssigneeSection != nil {
		return t.AssigneeSection.Name
	}
	return ""
}

// Field returns the task's custom field with the given name, ignoring case and
// surrounding spaces. Fields are separate objects that may share a name (for
// example one per project); see PickField for which one wins.
func (t Task) Field(name string, preferred map[string]bool) (CustomField, bool) {
	matches := t.FieldsNamed(name)
	if len(matches) == 0 {
		return CustomField{}, false
	}
	return PickField(matches, preferred), true
}

// idValue matches an ID field's value: its prefix, a dash, and a number.
var idValue = regexp.MustCompile(`^\S+-\d+$`)

// CustomID returns the value of the task's first ID field, or "". Task
// responses omit representation_type, so an ID field is a read-only,
// non-formula field holding a value such as "ENG-123".
func (t Task) CustomID() string {
	for _, f := range t.CustomFields {
		if v := f.Value(); f.IsValueReadOnly && !f.IsFormulaField && idValue.MatchString(v) {
			return v
		}
	}
	return ""
}

// FieldsNamed returns the task's custom fields with the given name, ignoring
// case and surrounding spaces, in task order.
func (t Task) FieldsNamed(name string) []CustomField {
	var matches []CustomField
	for _, f := range t.CustomFields {
		if SameFieldName(f.Name, name) {
			matches = append(matches, f)
		}
	}
	return matches
}

// PickField chooses among same-named fields: one whose gid is in preferred
// (the fields of the active project), else the first with a value, else the
// first.
func PickField(fields []CustomField, preferred map[string]bool) CustomField {
	for _, f := range fields {
		if preferred[f.GID] {
			return f
		}
	}
	for _, f := range fields {
		if f.Value() != "" {
			return f
		}
	}
	return fields[0]
}

// SameFieldName compares custom field names, ignoring case and surrounding spaces.
func SameFieldName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// Value returns the field's display value, or "" when unset.
func (f CustomField) Value() string {
	if f.DisplayValue == nil {
		return ""
	}
	return *f.DisplayValue
}

// Color returns the Asana color of an enum field's chosen option, or "" when
// it has none.
func (f CustomField) Color() string {
	if f.EnumValue == nil || f.EnumValue.Color == "none" {
		return ""
	}
	return f.EnumValue.Color
}

// Names returns the refs' names, in order.
func Names(refs []Ref) []string {
	names := make([]string, len(refs))
	for i, r := range refs {
		names[i] = r.Name
	}
	return names
}

// Story is an entry in a task's activity feed; comments have Type "comment".
type Story struct {
	GID             string      `json:"gid"`
	Type            string      `json:"type"`
	ResourceSubtype string      `json:"resource_subtype"`
	CreatedAt       string      `json:"created_at"`
	CreatedBy       *Ref        `json:"created_by,omitempty"`
	Text            string      `json:"text"`
	HTMLText        string      `json:"html_text"`
	IsEditable      bool        `json:"is_editable"` // the authenticated user can edit this story
	Target          *Ref        `json:"target,omitempty"`
	Assignee        *Ref        `json:"assignee,omitempty"`
	OldDates        *StoryDates `json:"old_dates,omitempty"`
	NewDates        *StoryDates `json:"new_dates,omitempty"`
	// Reactions are the story's emoji reactions, one per emoji.
	Reactions []Reaction `json:"reaction_summary,omitempty"`
	// Attachments are the files attached to a comment, including its inline
	// images. Asana's API reads this field but does not document or write it.
	Attachments []Ref `json:"attachments,omitempty"`
}

// StoryDates is the date state before or after a task's date change.
type StoryDates struct {
	DueOn   *string `json:"due_on"`
	DueAt   *string `json:"due_at"`
	StartOn *string `json:"start_on"`
}

// Reaction counts the reactions on a story with one emoji.
type Reaction struct {
	Base    string `json:"emoji_base,omitempty"` // Emoji without a skin tone
	Emoji   string `json:"variant"`
	Count   int    `json:"count"`
	Reacted bool   `json:"reacted"` // the authenticated user reacted with Emoji
}

// Attachment is a file attached to a task.
type Attachment struct {
	GID          string  `json:"gid"`
	Name         string  `json:"name"`
	Host         string  `json:"host"`
	DownloadURL  *string `json:"download_url,omitempty"`
	PermanentURL string  `json:"permanent_url,omitempty"`
	ViewURL      string  `json:"view_url,omitempty"`
}

// User is the authenticated user.
type User struct {
	GID        string `json:"gid"`
	Name       string `json:"name"`
	Workspaces []Ref  `json:"workspaces"`
}

// Project is an Asana project with its members.
type Project struct {
	GID     string `json:"gid"`
	Name    string `json:"name"`
	Color   string `json:"color,omitempty"` // Asana's name for it, such as "dark-green"; "none" for none
	Members []Ref  `json:"members"`
}

// TaskGIDFromURL returns the task GID in an HTTPS app.asana.com task URL, in
// either the /0/<project>/<task>[/f] or the /1/<workspace>/.../task/<task>[/f]
// form, or "" when rawURL is not one. Credentials, ports, and ambiguous paths
// are rejected. packages/asana-sessions/test/fixtures/task-urls.json holds the
// cases this shares with asana-sessions.
func TaskGIDFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "app.asana.com") || u.User != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	// tail reports whether the GID at i ends the path, optionally followed by "f".
	tail := func(i int) bool {
		return len(parts) == i+1 || (len(parts) == i+2 && parts[i+1] == "f")
	}
	switch {
	case len(parts) >= 3 && parts[0] == "0":
		if ValidGID(parts[1]) && ValidGID(parts[2]) && tail(2) {
			return parts[2]
		}
	case len(parts) >= 2 && parts[0] == "1" && ValidGID(parts[1]):
		i := slices.Index(parts, "task")
		if i > 1 && i+1 < len(parts) && !slices.Contains(parts[i+1:], "task") && ValidGID(parts[i+1]) && tail(i+1) {
			return parts[i+1]
		}
	}
	return ""
}
