package domain

// AnchorIntent describes what an anchor adapter should commit on-chain for a
// reality record. It is transport/chain-neutral vocabulary: how the intent
// becomes a PER definition and a chain transaction is the adapter's concern.
type AnchorIntent struct {
	SubjectID     string `json:"subject_id"`           // reality object id
	IssuerDID     string `json:"issuer_did,omitempty"` // empty = adapter default issuer
	HolderDID     string `json:"holder_did"`           // rights holder DID (must be did:...)
	ContentHash   string `json:"content_hash"`         // content commitment source string
	DataReference string `json:"data_reference,omitempty"`
	MediaType     string `json:"media_type,omitempty"`
	Category      string `json:"category,omitempty"` // reality category A..I (metadata)
}
