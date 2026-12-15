package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var RestoreSBTItemHint = hint.MustNewHint("mitum-sbt-restore-sbt-item-v0.0.1")

type RestoreSBTItem struct {
	hint.BaseHinter
	contract base.Address
	sbtIdx   uint64
}

func NewRestoreSBTItem(contract base.Address, id uint64) RestoreSBTItem {
	return RestoreSBTItem{BaseHinter: hint.NewBaseHinter(RestoreSBTItemHint), contract: contract, sbtIdx: id}
}

func (i RestoreSBTItem) Bytes() []byte {
	return util.ConcatBytesSlice(i.contract.Bytes(), util.Uint64ToBytes(i.sbtIdx))
}

func (i RestoreSBTItem) IsValid([]byte) error {
	return util.CheckIsValiders(nil, false, i.BaseHinter, i.contract)
}

func (i RestoreSBTItem) Contract() base.Address { return i.contract }
func (i RestoreSBTItem) SBT() uint64            { return i.sbtIdx }
