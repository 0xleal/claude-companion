package hook

import "encoding/json"

type Event interface{}

type SessionStartEvent struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
}

type SessionEndEvent struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
}

type ToolUseEvent struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	ToolName       string
	FilePath       string
	Offset         int
	Limit          int
	OldString      string
	NewString      string
	Content        string
}

type rawToolUse struct {
	SessionID      string          `json:"session_id"`
	TranscriptPath string          `json:"transcript_path"`
	ToolName       string          `json:"tool_name"`
	ToolInput      json.RawMessage `json:"tool_input"`
}

type readInput struct {
	FilePath string `json:"file_path"`
	Offset   *int   `json:"offset"`
	Limit    *int   `json:"limit"`
}

type editInput struct {
	FilePath  string `json:"file_path"`
	OldString string `json:"old_string"`
	NewString string `json:"new_string"`
}

type writeInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

func Parse(eventType string, data []byte) (Event, error) {
	switch eventType {
	case "session-start":
		var e SessionStartEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	case "session-end":
		var e SessionEndEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	case "tool-use":
		var raw rawToolUse
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}

		switch raw.ToolName {
		case "Read":
			var input readInput
			if err := json.Unmarshal(raw.ToolInput, &input); err != nil {
				return nil, err
			}
			offset := 0
			limit := 2000
			if input.Offset != nil {
				offset = *input.Offset
			}
			if input.Limit != nil {
				limit = *input.Limit
			}
			return ToolUseEvent{
				SessionID: raw.SessionID, TranscriptPath: raw.TranscriptPath,
				ToolName: "Read", FilePath: input.FilePath, Offset: offset, Limit: limit,
			}, nil

		case "Edit":
			var input editInput
			if err := json.Unmarshal(raw.ToolInput, &input); err != nil {
				return nil, err
			}
			return ToolUseEvent{
				SessionID: raw.SessionID, TranscriptPath: raw.TranscriptPath,
				ToolName: "Edit", FilePath: input.FilePath, OldString: input.OldString, NewString: input.NewString,
			}, nil

		case "Write":
			var input writeInput
			if err := json.Unmarshal(raw.ToolInput, &input); err != nil {
				return nil, err
			}
			return ToolUseEvent{
				SessionID: raw.SessionID, TranscriptPath: raw.TranscriptPath,
				ToolName: "Write", FilePath: input.FilePath, Content: input.Content,
			}, nil

		default:
			return nil, nil
		}

	default:
		return nil, nil
	}
}
