package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var RevokeSBTItemHint = hint.MustNewHint("mitum-sbt-revoke-sbt-item-v0.0.1")

type RevokeSBTItem struct {
	hint.BaseHinter
	contract base.Address
	sbtIdx   uint64
}

func NewRevokeSBTItem(contract base.Address, id uint64) RevokeSBTItem {
	return RevokeSBTItem{BaseHinter: hint.NewBaseHinter(RevokeSBTItemHint), contract: contract, sbtIdx: id}
}

func (i RevokeSBTItem) Bytes() []byte {
	return util.ConcatBytesSlice(i.contract.Bytes(), util.Uint64ToBytes(i.sbtIdx))
}

func (i RevokeSBTItem) IsValid([]byte) error {
	return util.CheckIsValiders(nil, false, i.BaseHinter, i.contract)
}

func (i RevokeSBTItem) Contract() base.Address { return i.contract }
func (i RevokeSBTItem) SBT() uint64            { return i.sbtIdx }
