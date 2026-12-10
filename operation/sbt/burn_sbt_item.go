package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var BurnSBTItemHint = hint.MustNewHint("mitum-sbt-burn-sbt-item-v0.0.1")

type BurnSBTItem struct {
	hint.BaseHinter
	contract base.Address
	sbtIdx   uint64
}

func NewBurnSBTItem(contract base.Address, id uint64) BurnSBTItem {
	return BurnSBTItem{BaseHinter: hint.NewBaseHinter(BurnSBTItemHint), contract: contract, sbtIdx: id}
}

func (i BurnSBTItem) Bytes() []byte {
	return util.ConcatBytesSlice(i.contract.Bytes(), util.Uint64ToBytes(i.sbtIdx))
}

func (i BurnSBTItem) IsValid([]byte) error {
	return util.CheckIsValiders(nil, false, i.BaseHinter, i.contract)
}

func (i BurnSBTItem) Contract() base.Address { return i.contract }
func (i BurnSBTItem) SBT() uint64            { return i.sbtIdx }
