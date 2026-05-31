package tui

// GlamourStyleJSONForPreview returns the custom style bytes so build-tag-gated
// preview tools under cmd/ can render samples without copying the JSON.
func GlamourStyleJSONForPreview() []byte { return glamourStyleJSON }


// glamourStyleJSON is a custom Glamour style tuned to pracq's palette so
// rendered Markdown blends with the rest of the UI instead of importing a
// stock theme that clashes.
//
// Built off the structure of styles/dark.json from glamour upstream; colors
// swapped to our violet primary / cyan secondary / pink tertiary palette.
var glamourStyleJSON = []byte(`{
  "document": {
    "block_prefix": "",
    "block_suffix": "",
    "color": "#E8EAF0",
    "margin": 0
  },
  "block_quote": {
    "color": "#9098B0",
    "indent": 1,
    "indent_token": "│ "
  },
  "paragraph": {},
  "list": {
    "level_indent": 2
  },
  "heading": {
    "block_suffix": "",
    "color": "#A78BFA",
    "bold": true
  },
  "h1": {
    "prefix": "",
    "color": "#A78BFA",
    "bold": true
  },
  "h2": { "prefix": "", "color": "#C4B5FD", "bold": true },
  "h3": { "prefix": "", "color": "#C4B5FD", "bold": true },
  "h4": { "prefix": "", "color": "#7DD3FC", "bold": true },
  "h5": { "prefix": "", "color": "#7DD3FC" },
  "h6": { "prefix": "", "color": "#9098B0" },
  "text": {},
  "strikethrough": { "crossed_out": true },
  "emph": { "color": "#F0A5B5", "italic": true },
  "strong": { "color": "#E8EAF0", "bold": true },
  "hr": {
    "color": "#565B70",
    "format": "\n────────\n"
  },
  "item": { "block_prefix": "• " },
  "enumeration": { "block_prefix": ". " },
  "task": {
    "ticked": "[✓] ",
    "unticked": "[ ] "
  },
  "link": { "color": "#7DD3FC", "underline": true },
  "link_text": { "color": "#7DD3FC", "bold": true },
  "image": { "color": "#F0A5B5", "underline": true },
  "image_text": {
    "color": "#9098B0",
    "format": "▣ {{.text}}"
  },
  "code": {
    "prefix": " ",
    "suffix": " ",
    "color": "#C4B5FD",
    "background_color": "#262936"
  },
  "code_block": {
    "color": "#E8EAF0",
    "margin": 2,
    "chroma": {
      "text":            { "color": "#E8EAF0" },
      "error":           { "color": "#FB7185" },
      "comment":         { "color": "#565B70", "italic": true },
      "comment_preproc": { "color": "#9098B0" },
      "keyword":         { "color": "#A78BFA", "bold": true },
      "keyword_reserved":{ "color": "#A78BFA", "bold": true },
      "keyword_namespace":{"color": "#A78BFA", "bold": true },
      "keyword_type":    { "color": "#7DD3FC" },
      "operator":        { "color": "#F0A5B5" },
      "punctuation":     { "color": "#9098B0" },
      "name":            { "color": "#E8EAF0" },
      "name_builtin":    { "color": "#7DD3FC" },
      "name_tag":        { "color": "#A78BFA" },
      "name_attribute":  { "color": "#C4B5FD" },
      "name_class":      { "color": "#7DD3FC", "bold": true },
      "name_constant":   { "color": "#F0A5B5" },
      "name_decorator":  { "color": "#F0A5B5" },
      "name_exception":  { "color": "#FB7185" },
      "name_function":   { "color": "#C4B5FD", "bold": true },
      "name_other":      { "color": "#E8EAF0" },
      "literal":         { "color": "#86EFAC" },
      "literal_number":  { "color": "#86EFAC" },
      "literal_date":    { "color": "#86EFAC" },
      "literal_string":  { "color": "#86EFAC" },
      "literal_string_escape": { "color": "#F0A5B5" },
      "generic_deleted": { "color": "#FB7185" },
      "generic_emph":    { "color": "#F0A5B5", "italic": true },
      "generic_inserted":{ "color": "#86EFAC" },
      "generic_strong":  { "color": "#E8EAF0", "bold": true },
      "generic_subheading":{"color": "#A78BFA" },
      "background":      { "background_color": "#1A1B26" }
    }
  },
  "table": {
    "center_separator": "│",
    "column_separator": "│",
    "row_separator":    "─"
  },
  "definition_list": {},
  "definition_term": {},
  "definition_description": { "block_prefix": "\n┊ " }
}`)
