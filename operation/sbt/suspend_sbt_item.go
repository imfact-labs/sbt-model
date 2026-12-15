package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var SuspendSBTItemHint = hint.MustNewHint("mitum-sbt-suspend-sbt-item-v0.0.1")

type SuspendSBTItem struct {
	hint.BaseHinter
	contract base.Address
	sbtIdx   uint64
}

func NewSuspendSBTItem(contract base.Address, id uint64) SuspendSBTItem {
	return SuspendSBTItem{BaseHinter: hint.NewBaseHinter(SuspendSBTItemHint), contract: contract, sbtIdx: id}
}

func (i SuspendSBTItem) Bytes() []byte {
	return util.ConcatBytesSlice(i.contract.Bytes(), util.Uint64ToBytes(i.sbtIdx))
}

func (i SuspendSBTItem) IsValid([]byte) error {
	return util.CheckIsValiders(nil, false, i.BaseHinter, i.contract)
}

func (i SuspendSBTItem) Contract() base.Address { return i.contract }
func (i SuspendSBTItem) SBT() uint64            { return i.sbtIdx }
