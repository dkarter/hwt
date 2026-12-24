package session

type Result struct {
	WorkspaceID string
	PaneID      string
	TerminalID  string
	Reused      bool
	NewSpace    bool
	RexIDs
}

type RexIDs struct {
	RexSessionID string `json:"rex_session_id,omitempty"`
	RexWindowID  string `json:"rex_window_id,omitempty"`
	RexBlockID   string `json:"rex_block_id,omitempty"`
}
