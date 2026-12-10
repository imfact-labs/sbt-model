package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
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
func (f ProposeMintFact) IsValid(b []byte) error {
	if err := util.CheckIsValiders(nil, false, f.BaseHinter, f.sender, f.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	if len(f.items) < 1 || len(f.items) > MaxMintItems {
		return common.ErrFactInvalid.Errorf("invalid propose-mint item count, %d", len(f.items))
	}
	for _, i := range f.items {
		if err := i.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}
	}
	return common.IsValidOperationFact(f, b)
}

func (f ProposeMintFact) Hash() util.Hash {
	return f.BaseFact.Hash()
}

func (f ProposeMintFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(f.Bytes())
}

func (f ProposeMintFact) Bytes() []byte {
	bs := make([][]byte, len(f.items))
	for i := range f.items {
		bs[i] = f.items[i].Bytes()
	}
	return util.ConcatBytesSlice(f.Token(), f.sender.Bytes(), f.currency.Bytes(), util.ConcatBytesSlice(bs...))
}
func (f ProposeMintFact) Token() base.Token {
	return f.BaseFact.Token()
}

func (f ProposeMintFact) Sender() base.Address {
	return f.sender
}

func (f ProposeMintFact) Items() []ProposeMintItem {
	return f.items
}

func (f ProposeMintFact) Currency() ctypes.CurrencyID {
	return f.currency
}

func (f ProposeMintFact) Addresses() ([]base.Address, error) {
	return []base.Address{f.sender}, nil
}

func (f ProposeMintFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return f.currency, len(f.items), len(f.Bytes()), extras.HasItem
}

func (f ProposeMintFact) FeePayer() base.Address {
	return f.sender
}

func (f ProposeMintFact) FactUser() base.Address {
	return f.sender
}

func (f ProposeMintFact) Signer() base.Address {
	return f.sender
}

func (f ProposeMintFact) ActiveContract() []base.Address {
	a := make([]base.Address, len(f.items))
	for i := range f.items {
		a[i] = f.items[i].Contract()
	}
	return a
}

func (f ProposeMintFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := map[ctypes.DuplicationKeyType][]string{}
	for _, i := range f.items {
		r[extras.DuplicationKeyTypeContractStatus] = append(r[extras.DuplicationKeyTypeContractStatus], i.Contract().String())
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
