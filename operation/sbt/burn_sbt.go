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
	BurnSBTFactHint = hint.MustNewHint("mitum-sbt-burn-sbt-operation-fact-v0.0.1")
	BurnSBTHint     = hint.MustNewHint("mitum-sbt-burn-sbt-operation-v0.0.1")
)

type BurnSBTFact struct {
	base.BaseFact
	sender   base.Address
	items    []BurnSBTItem
	currency ctypes.CurrencyID
}

func NewBurnSBTFact(t []byte, s base.Address, i []BurnSBTItem, c ctypes.CurrencyID) BurnSBTFact {
	f := BurnSBTFact{BaseFact: base.NewBaseFact(BurnSBTFactHint, t), sender: s, items: i, currency: c}
	f.SetHash(f.GenerateHash())
	return f
}

func (f BurnSBTFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, f.BaseHinter, f.sender, f.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(f.items) < 1 {
		return common.ErrFactInvalid.Errorf("empty burn items")
	}
	seen := map[string]struct{}{}
	for _, i := range f.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
		k := fmt.Sprintf("%s:%d", i.contract.String(), i.sbtIdx)
		if _, ok := seen[k]; ok {
			return common.ErrFactInvalid.Errorf("duplicate burn item, %s", k)
		}
		seen[k] = struct{}{}
	}
	return common.IsValidOperationFact(f, b)
}

func (f BurnSBTFact) Hash() util.Hash         { return f.BaseFact.Hash() }
func (f BurnSBTFact) GenerateHash() util.Hash { return valuehash.NewSHA256(f.Bytes()) }

func (f BurnSBTFact) Bytes() []byte {
	b := make([][]byte, len(f.items))
	for n := range f.items {
		b[n] = f.items[n].Bytes()
	}
	return util.ConcatBytesSlice(f.Token(), f.sender.Bytes(), f.currency.Bytes(), util.ConcatBytesSlice(b...))
}

func (f BurnSBTFact) Token() base.Token                  { return f.BaseFact.Token() }
func (f BurnSBTFact) Sender() base.Address               { return f.sender }
func (f BurnSBTFact) Items() []BurnSBTItem               { return f.items }
func (f BurnSBTFact) Currency() ctypes.CurrencyID        { return f.currency }
func (f BurnSBTFact) Addresses() ([]base.Address, error) { return []base.Address{f.sender}, nil }
func (f BurnSBTFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return f.currency, len(f.items), len(f.Bytes()), extras.HasItem
}
func (f BurnSBTFact) FeePayer() base.Address { return f.sender }
func (f BurnSBTFact) FactUser() base.Address { return f.sender }
func (f BurnSBTFact) Signer() base.Address   { return f.sender }
func (f BurnSBTFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(f.items))
	for n := range f.items {
		a[n] = f.items[n].contract
	}
	return a
}
func (f BurnSBTFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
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

type BurnSBT struct{ extras.ExtendedOperation }

func NewBurnSBT(f BurnSBTFact) (BurnSBT, error) {
	return BurnSBT{ExtendedOperation: extras.NewExtendedOperation(BurnSBTHint, f)}, nil
}

func (o BurnSBT) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	return r, extras.AddOperationFeePayerDupKeys(r, o)
}

func (BurnSBT) Process(context.Context, base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}
