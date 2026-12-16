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
	SuspendSBTFactHint = hint.MustNewHint("mitum-sbt-suspend-sbt-operation-fact-v0.0.1")
	SuspendSBTHint     = hint.MustNewHint("mitum-sbt-suspend-sbt-operation-v0.0.1")
)

type SuspendSBTFact struct {
	base.BaseFact
	sender   base.Address
	items    []SuspendSBTItem
	currency ctypes.CurrencyID
}

func NewSuspendSBTFact(t []byte, s base.Address, i []SuspendSBTItem, c ctypes.CurrencyID) SuspendSBTFact {
	f := SuspendSBTFact{BaseFact: base.NewBaseFact(SuspendSBTFactHint, t), sender: s, items: i, currency: c}
	f.SetHash(f.GenerateHash())
	return f
}

func (f SuspendSBTFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, f.BaseHinter, f.sender, f.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(f.items) < 1 {
		return common.ErrFactInvalid.Errorf("empty suspend items")
	}
	seen := map[string]struct{}{}
	for _, i := range f.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
		k := fmt.Sprintf("%s:%d", i.contract.String(), i.sbtIdx)
		if _, ok := seen[k]; ok {
			return common.ErrFactInvalid.Errorf("duplicate suspend item, %s", k)
		}
		seen[k] = struct{}{}
	}
	return common.IsValidOperationFact(f, b)
}

func (f SuspendSBTFact) Hash() util.Hash         { return f.BaseFact.Hash() }
func (f SuspendSBTFact) GenerateHash() util.Hash { return valuehash.NewSHA256(f.Bytes()) }

func (f SuspendSBTFact) Bytes() []byte {
	b := make([][]byte, len(f.items))
	for n := range f.items {
		b[n] = f.items[n].Bytes()
	}
	return util.ConcatBytesSlice(f.Token(), f.sender.Bytes(), f.currency.Bytes(), util.ConcatBytesSlice(b...))
}

func (f SuspendSBTFact) Token() base.Token                  { return f.BaseFact.Token() }
func (f SuspendSBTFact) Sender() base.Address               { return f.sender }
func (f SuspendSBTFact) Items() []SuspendSBTItem            { return f.items }
func (f SuspendSBTFact) Currency() ctypes.CurrencyID        { return f.currency }
func (f SuspendSBTFact) Addresses() ([]base.Address, error) { return []base.Address{f.sender}, nil }
func (f SuspendSBTFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return f.currency, len(f.items), len(f.Bytes()), extras.HasItem
}
func (f SuspendSBTFact) FeePayer() base.Address { return f.sender }
func (f SuspendSBTFact) FactUser() base.Address { return f.sender }
func (f SuspendSBTFact) Signer() base.Address   { return f.sender }
func (f SuspendSBTFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(f.items))
	for n := range f.items {
		a[n] = f.items[n].contract
	}
	return a
}
func (f SuspendSBTFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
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

type SuspendSBT struct{ extras.ExtendedOperation }

func NewSuspendSBT(f SuspendSBTFact) (SuspendSBT, error) {
	return SuspendSBT{ExtendedOperation: extras.NewExtendedOperation(SuspendSBTHint, f)}, nil
}

func (o SuspendSBT) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	return r, extras.AddOperationFeePayerDupKeys(r, o)
}

func (SuspendSBT) Process(context.Context, base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}
