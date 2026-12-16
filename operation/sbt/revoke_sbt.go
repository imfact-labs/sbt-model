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
	RevokeSBTFactHint = hint.MustNewHint("mitum-sbt-revoke-sbt-operation-fact-v0.0.1")
	RevokeSBTHint     = hint.MustNewHint("mitum-sbt-revoke-sbt-operation-v0.0.1")
)

type RevokeSBTFact struct {
	base.BaseFact
	sender   base.Address
	items    []RevokeSBTItem
	currency ctypes.CurrencyID
}

func NewRevokeSBTFact(t []byte, s base.Address, i []RevokeSBTItem, c ctypes.CurrencyID) RevokeSBTFact {
	f := RevokeSBTFact{BaseFact: base.NewBaseFact(RevokeSBTFactHint, t), sender: s, items: i, currency: c}
	f.SetHash(f.GenerateHash())
	return f
}

func (f RevokeSBTFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, f.BaseHinter, f.sender, f.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(f.items) < 1 {
		return common.ErrFactInvalid.Errorf("empty revoke items")
	}
	seen := map[string]struct{}{}
	for _, i := range f.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
		k := fmt.Sprintf("%s:%d", i.contract.String(), i.sbtIdx)
		if _, ok := seen[k]; ok {
			return common.ErrFactInvalid.Errorf("duplicate revoke item, %s", k)
		}
		seen[k] = struct{}{}
	}
	return common.IsValidOperationFact(f, b)
}

func (f RevokeSBTFact) Hash() util.Hash         { return f.BaseFact.Hash() }
func (f RevokeSBTFact) GenerateHash() util.Hash { return valuehash.NewSHA256(f.Bytes()) }

func (f RevokeSBTFact) Bytes() []byte {
	b := make([][]byte, len(f.items))
	for n := range f.items {
		b[n] = f.items[n].Bytes()
	}
	return util.ConcatBytesSlice(f.Token(), f.sender.Bytes(), f.currency.Bytes(), util.ConcatBytesSlice(b...))
}

func (f RevokeSBTFact) Token() base.Token                  { return f.BaseFact.Token() }
func (f RevokeSBTFact) Sender() base.Address               { return f.sender }
func (f RevokeSBTFact) Items() []RevokeSBTItem             { return f.items }
func (f RevokeSBTFact) Currency() ctypes.CurrencyID        { return f.currency }
func (f RevokeSBTFact) Addresses() ([]base.Address, error) { return []base.Address{f.sender}, nil }
func (f RevokeSBTFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return f.currency, len(f.items), len(f.Bytes()), extras.HasItem
}
func (f RevokeSBTFact) FeePayer() base.Address { return f.sender }
func (f RevokeSBTFact) FactUser() base.Address { return f.sender }
func (f RevokeSBTFact) Signer() base.Address   { return f.sender }
func (f RevokeSBTFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(f.items))
	for n := range f.items {
		a[n] = f.items[n].contract
	}
	return a
}
func (f RevokeSBTFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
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

type RevokeSBT struct{ extras.ExtendedOperation }

func NewRevokeSBT(f RevokeSBTFact) (RevokeSBT, error) {
	return RevokeSBT{ExtendedOperation: extras.NewExtendedOperation(RevokeSBTHint, f)}, nil
}

func (o RevokeSBT) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	return r, extras.AddOperationFeePayerDupKeys(r, o)
}

func (RevokeSBT) Process(context.Context, base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}
