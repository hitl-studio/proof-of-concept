package models

type ListFilesInput struct {
	Path string `json:"path,omitempty" jsonschema:"Project-relative directory path. Defaults to the project root."`
}

type SearchFilesInput struct {
	Query      string `json:"query" jsonschema:"Literal case-sensitive text to search for."`
	Path       string `json:"path,omitempty" jsonschema:"Project-relative file or directory path. Defaults to the project root."`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"Maximum number of matches to return. Uses the server default when omitted."`
}

type ReadFileInput struct {
	Path string `json:"path" jsonschema:"Project-relative path of the text file to read."`
}
