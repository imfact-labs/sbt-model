package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var AcceptIssuanceItemHint = hint.MustNewHint("mitum-sbt-accept-issuance-item-v0.0.1")

type AcceptIssuanceItem struct {
	hint.BaseHinter
	contract        base.Address
	mintProposalIdx uint64
}

func NewAcceptIssuanceItem(contract base.Address, sbtIdx uint64) AcceptIssuanceItem {
	return AcceptIssuanceItem{
		BaseHinter:      hint.NewBaseHinter(AcceptIssuanceItemHint),
		contract:        contract,
		mintProposalIdx: sbtIdx,
	}
}

func (it AcceptIssuanceItem) Bytes() []byte {
	return util.ConcatBytesSlice(
		it.contract.Bytes(),
		util.Uint64ToBytes(it.mintProposalIdx),
	)
}

func (it AcceptIssuanceItem) IsValid([]byte) error {
	return util.CheckIsValiders(nil, false,
		it.BaseHinter,
		it.contract,
	)
}

func (it AcceptIssuanceItem) MintProposal() uint64 {
	return it.mintProposalIdx
}

func (it AcceptIssuanceItem) Contract() base.Address {
	return it.contract
}
