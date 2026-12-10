package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type SBTJSONMarshaler struct {
	hint.BaseHinter
	ID       uint64       `json:"sbt_idx"`
	Active   bool         `json:"active"`
	Issuer   base.Address `json:"issuer"`
	Owner    base.Address `json:"owner"`
	Hash     SBTHash      `json:"hash"`
	URI      URI          `json:"uri"`
	BurnAuth BurnAuth     `json:"burn_auth"`
}

func (s SBT) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(SBTJSONMarshaler{
		BaseHinter: s.BaseHinter,
		ID:         s.id,
		Active:     s.active,
		Issuer:     s.issuer,
		Owner:      s.owner,
		Hash:       s.hash,
		URI:        s.uri,
		BurnAuth:   s.burnAuth,
	})
}

type SBTJSONUnmarshaler struct {
	Hint     hint.Hint `json:"_hint"`
	ID       uint64    `json:"sbt_idx"`
	Active   bool      `json:"active"`
	Issuer   string    `json:"issuer"`
	Owner    string    `json:"owner"`
	Hash     string    `json:"hash"`
	URI      string    `json:"uri"`
	BurnAuth BurnAuth  `json:"burn_auth"`
}

func (s *SBT) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of SBT")

	var u SBTJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	return s.unpack(enc, u.Hint, u.ID, u.Active, u.Issuer, u.Owner, u.Hash, u.URI, u.BurnAuth)
}
