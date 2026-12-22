package sbt

import (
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
	ProposeMintFactHint = hint.MustNewHint("mitum-sbt-propose-mint-operation-fact-v0.0.1")
	ProposeMintHint     = hint.MustNewHint("mitum-sbt-propose-mint-operation-v0.0.1")
)

type ProposeMintFact struct {
	base.BaseFact
	sender   base.Address
	items    []ProposeMintItem
	currency ctypes.CurrencyID
}

func NewProposeMintFact(token []byte, sender base.Address, items []ProposeMintItem, currency ctypes.CurrencyID) ProposeMintFact {
	f := ProposeMintFact{BaseFact: base.NewBaseFact(ProposeMintFactHint, token), sender: sender, items: items, currency: currency}
	f.SetHash(f.GenerateHash())
	return f
}
func (fact ProposeMintFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, fact.BaseHinter, fact.sender, fact.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(fact.items) < 1 || len(fact.items) > MaxMintItems {
		return common.ErrFactInvalid.Errorf("invalid propose-mint item count, %d", len(fact.items))
	}

	type Key struct{ contract, receiver, hash, uri string }
	founds := map[Key]struct{}{}
	for _, i := range fact.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
		k := Key{i.contract.String(), i.receiver.String(), i.hash.String(), i.uri.String()}
		if _, ok := founds[k]; ok {
			return common.ErrFactInvalid.Errorf("duplicate propose-mint item, %s", k)
		}
		founds[k] = struct{}{}
	}

	return common.IsValidOperationFact(fact, b)
}

func (fact ProposeMintFact) Hash() util.Hash {
	return fact.BaseFact.Hash()
}

func (fact ProposeMintFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(fact.Bytes())
}

func (fact ProposeMintFact) Bytes() []byte {
	bs := make([][]byte, len(fact.items))
	for i := range fact.items {
		bs[i] = fact.items[i].Bytes()
	}
	return util.ConcatBytesSlice(fact.Token(), fact.sender.Bytes(), fact.currency.Bytes(), util.ConcatBytesSlice(bs...))
}
func (fact ProposeMintFact) Token() base.Token {
	return fact.BaseFact.Token()
}

func (fact ProposeMintFact) Sender() base.Address {
	return fact.sender
}

func (fact ProposeMintFact) Items() []ProposeMintItem {
	return fact.items
}

func (fact ProposeMintFact) Currency() ctypes.CurrencyID {
	return fact.currency
}

func (fact ProposeMintFact) Addresses() ([]base.Address, error) {
	return []base.Address{fact.sender}, nil
}

func (fact ProposeMintFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return fact.currency, len(fact.items), len(fact.Bytes()), extras.HasItem
}

func (fact ProposeMintFact) FeePayer() base.Address {
	return fact.sender
}

func (fact ProposeMintFact) FactUser() base.Address {
	return fact.sender
}

func (fact ProposeMintFact) Signer() base.Address {
	return fact.sender
}

func (fact ProposeMintFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(fact.items))
	for i := range fact.items {
		a[i] = fact.items[i].Contract()
	}
	return a
}

func (fact ProposeMintFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)

	dupSet := make(map[string]struct{}, len(fact.items))
	dupSetB := make(map[string]struct{}, len(fact.items))
	for _, item := range fact.items {
		_, found := dupSet[item.contract.String()]
		if !found {
			r[extras.DuplicationKeyTypeContractStatus] = append(
				r[extras.DuplicationKeyTypeContractStatus],
				item.contract.String(),
			)
			dupSet[item.contract.String()] = struct{}{}
		}
		key := item.receiver.String()
		_, found = dupSetB[key]
		if !found {
			r[extras.DuplicationKeyTypeNewAddress] = append(
				r[extras.DuplicationKeyTypeNewAddress],
				key,
			)
			dupSetB[key] = struct{}{}
		}
	}
	return r, nil
}

type ProposeMint struct {
	extras.ExtendedOperation
}

func NewProposeMint(f ProposeMintFact) (ProposeMint, error) {
	return ProposeMint{ExtendedOperation: extras.NewExtendedOperation(ProposeMintHint, f)}, nil
}
func (op ProposeMint) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	return r, extras.AddOperationFeePayerDupKeys(r, op)
}
