package sbt

import (
	"context"
	"fmt"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	"github.com/imfact-labs/currency-model/types"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
)

var (
	RestoreSBTFactHint = hint.MustNewHint("mitum-sbt-restore-sbt-operation-fact-v0.0.1")
	RestoreSBTHint     = hint.MustNewHint("mitum-sbt-restore-sbt-operation-v0.0.1")
)

type RestoreSBTFact struct {
	base.BaseFact
	sender   base.Address
	items    []RestoreSBTItem
	currency ctypes.CurrencyID
}

func NewRestoreSBTFact(t []byte, s base.Address, i []RestoreSBTItem, c ctypes.CurrencyID) RestoreSBTFact {
	f := RestoreSBTFact{BaseFact: base.NewBaseFact(RestoreSBTFactHint, t), sender: s, items: i, currency: c}
	f.SetHash(f.GenerateHash())
	return f
}

func (f RestoreSBTFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, f.BaseHinter, f.sender, f.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(f.items) < 1 {
		return common.ErrFactInvalid.Errorf("empty restore items")
	}
	seen := map[string]struct{}{}
	for _, i := range f.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
		k := fmt.Sprintf("%s:%d", i.contract.String(), i.sbtIdx)
		if _, ok := seen[k]; ok {
			return common.ErrFactInvalid.Errorf("duplicate restore item, %s", k)
		}
		seen[k] = struct{}{}
	}
	return common.IsValidOperationFact(f, b)
}

func (f RestoreSBTFact) Hash() util.Hash         { return f.BaseFact.Hash() }
func (f RestoreSBTFact) GenerateHash() util.Hash { return valuehash.NewSHA256(f.Bytes()) }

func (f RestoreSBTFact) Bytes() []byte {
	b := make([][]byte, len(f.items))
	for n := range f.items {
		b[n] = f.items[n].Bytes()
	}
	return util.ConcatBytesSlice(f.Token(), f.sender.Bytes(), f.currency.Bytes(), util.ConcatBytesSlice(b...))
}

func (f RestoreSBTFact) Token() base.Token                  { return f.BaseFact.Token() }
func (f RestoreSBTFact) Sender() base.Address               { return f.sender }
func (f RestoreSBTFact) Items() []RestoreSBTItem            { return f.items }
func (f RestoreSBTFact) Currency() ctypes.CurrencyID        { return f.currency }
func (f RestoreSBTFact) Addresses() ([]base.Address, error) { return []base.Address{f.sender}, nil }
func (f RestoreSBTFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return f.currency, len(f.items), len(f.Bytes()), extras.HasItem
}
func (f RestoreSBTFact) FeePayer() base.Address { return f.sender }
func (f RestoreSBTFact) FactUser() base.Address { return f.sender }
func (f RestoreSBTFact) Signer() base.Address   { return f.sender }
func (f RestoreSBTFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(f.items))
	for n := range f.items {
		a[n] = f.items[n].contract
	}
	return a
}
func (f RestoreSBTFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)

	dupSet := make(map[string]struct{}, len(f.items))
	for _, item := range f.items {
		_, found := dupSet[item.contract.String()]
		if !found {
			r[extras.DuplicationKeyTypeContractStatus] = append(
				r[extras.DuplicationKeyTypeContractStatus],
				item.contract.String(),
			)
			dupSet[item.contract.String()] = struct{}{}
		}
	}

	return r, nil
}

type RestoreSBT struct{ extras.ExtendedOperation }

func NewRestoreSBT(f RestoreSBTFact) (RestoreSBT, error) {
	return RestoreSBT{ExtendedOperation: extras.NewExtendedOperation(RestoreSBTHint, f)}, nil
}

func (o RestoreSBT) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	return r, extras.AddOperationFeePayerDupKeys(r, o)
}

func (RestoreSBT) Process(context.Context, base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}
