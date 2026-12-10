package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type AcceptIssuanceItemJSONMarshaler struct {
	hint.BaseHinter
	Contract        base.Address `json:"contract"`
	MintProposalIdx uint64       `json:"mint_proposal_idx"`
}

func (it AcceptIssuanceItem) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(AcceptIssuanceItemJSONMarshaler{
		BaseHinter:      it.BaseHinter,
		Contract:        it.contract,
		MintProposalIdx: it.mintProposalIdx,
	})
}

type AcceptIssuanceItemJSONUnmarshaler struct {
	Hint            hint.Hint `json:"_hint"`
	Contract        string    `json:"contract"`
	MintProposalIdx uint64    `json:"mint_proposal_idx"`
}

func (it *AcceptIssuanceItem) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u AcceptIssuanceItemJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *it)
	}

	if err := it.unpack(enc, u.Hint, u.Contract, u.MintProposalIdx); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *it)
	}

	return nil
}
