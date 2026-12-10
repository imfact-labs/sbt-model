package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type MintProposalJSONMarshaler struct {
	hint.BaseHinter
	ID       uint64         `json:"id"`
	Issuer   base.Address   `json:"issuer"`
	Receiver base.Address   `json:"receiver"`
	Hash     SBTHash        `json:"hash"`
	URI      URI            `json:"uri"`
	BurnAuth BurnAuth       `json:"burn_auth"`
	Status   ProposalStatus `json:"status"`
}

func (mp MintProposal) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(MintProposalJSONMarshaler{
		BaseHinter: mp.BaseHinter,
		ID:         mp.id,
		Issuer:     mp.issuer,
		Receiver:   mp.receiver,
		Hash:       mp.hash,
		URI:        mp.uri,
		BurnAuth:   mp.burnAuth,
		Status:     mp.status,
	})
}

type MintProposalJSONUnmarshaler struct {
	Hint     hint.Hint      `json:"_hint"`
	ID       uint64         `json:"id"`
	Issuer   string         `json:"issuer"`
	Receiver string         `json:"receiver"`
	Hash     string         `json:"hash"`
	URI      string         `json:"uri"`
	BurnAuth BurnAuth       `json:"burn_auth"`
	Status   ProposalStatus `json:"status"`
}

func (mp *MintProposal) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of MintProposal")

	var u MintProposalJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	return mp.unpack(enc, u.Hint, u.ID, u.Issuer, u.Receiver, u.Hash, u.URI, u.BurnAuth, u.Status)
}
