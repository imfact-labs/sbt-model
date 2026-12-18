package sbt

import (
	"strconv"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	"github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/pkg/errors"
)

var (
	AcceptIssuanceFactHint = hint.MustNewHint("mitum-sbt-accept-issuance-operation-fact-v0.0.1")
	AcceptIssuanceHint     = hint.MustNewHint("mitum-sbt-accept-issuance-operation-v0.0.1")
)

// A proposal acceptance mints an SBT and advances the collection index.  Keep
// this single-item until the processor allocates per-contract indices in batch.
var MaxAcceptIssuanceItems = 100

type AcceptIssuanceFact struct {
	base.BaseFact
	sender   base.Address
	items    []AcceptIssuanceItem
	currency types.CurrencyID
}

func NewAcceptIssuanceFact(
	token []byte,
	sender base.Address,
	items []AcceptIssuanceItem,
	currency types.CurrencyID,
) AcceptIssuanceFact {
	bf := base.NewBaseFact(AcceptIssuanceFactHint, token)
	fact := AcceptIssuanceFact{
		BaseFact: bf,
		sender:   sender,
		items:    items,
		currency: currency,
	}
	fact.SetHash(fact.GenerateHash())

	return fact
}

func (fact AcceptIssuanceFact) IsValid(b []byte) error {
	if err := fact.BaseHinter.IsValid(nil); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if l := len(fact.items); l < 1 {
		return common.ErrFactInvalid.Wrap(common.ErrArrayLen.Wrap(errors.Errorf("empty items for AddSignatureFact")))
	} else if l > MaxAcceptIssuanceItems {
		return common.ErrArrayLen.Wrap(errors.Errorf("items over allowed, %d > %d", l, MaxAcceptIssuanceItems))
	}

	if err := util.CheckIsValiders(nil, false, fact.sender, fact.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	founds := map[string]struct{}{}
	for _, item := range fact.items {
		if err := item.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}

		if fact.sender.Equal(item.contract) {
			return common.ErrFactInvalid.Wrap(
				common.ErrSelfTarget.Wrap(errors.Errorf("sender %v is same with contract account", fact.sender)))
		}

		nid := strconv.FormatUint(item.MintProposal(), 10)
		if _, found := founds[item.contract.String()+"-"+nid]; found {
			return common.ErrFactInvalid.Wrap(
				common.ErrDupVal.Wrap(
					errors.Errorf("sbt idx %v in contract account %v", item.MintProposal(), item.contract)))
		}

		founds[item.contract.String()+"-"+nid] = struct{}{}
	}

	if err := common.IsValidOperationFact(fact, b); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	return nil
}

func (fact AcceptIssuanceFact) Hash() util.Hash {
	return fact.BaseFact.Hash()
}

func (fact AcceptIssuanceFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(fact.Bytes())
}

func (fact AcceptIssuanceFact) Bytes() []byte {
	is := make([][]byte, len(fact.items))
	for i := range fact.items {
		is[i] = fact.items[i].Bytes()
	}

	return util.ConcatBytesSlice(
		fact.Token(),
		fact.sender.Bytes(),
		fact.currency.Bytes(),
		util.ConcatBytesSlice(is...),
	)
}

func (fact AcceptIssuanceFact) Token() base.Token {
	return fact.BaseFact.Token()
}

func (fact AcceptIssuanceFact) Sender() base.Address {
	return fact.sender
}

func (fact AcceptIssuanceFact) Items() []AcceptIssuanceItem {
	return fact.items
}

func (fact AcceptIssuanceFact) Currency() types.CurrencyID {
	return fact.currency
}

func (fact AcceptIssuanceFact) Addresses() ([]base.Address, error) {
	as := make([]base.Address, 1)
	as[0] = fact.sender
	return as, nil
}

func (fact AcceptIssuanceFact) FeeBase() (types.CurrencyID, int, int, bool) {
	return fact.Currency(), len(fact.items), len(fact.Bytes()), extras.HasItem
}

func (fact AcceptIssuanceFact) FeePayer() base.Address {
	return fact.sender
}

func (fact AcceptIssuanceFact) FactUser() base.Address {
	return fact.sender
}

func (fact AcceptIssuanceFact) Signer() base.Address {
	return fact.sender
}

func (fact AcceptIssuanceFact) ActiveContract() []base.Address {
	var arr []base.Address
	for i := range fact.items {
		arr = append(arr, fact.items[i].contract)
	}
	return arr
}

func (fact AcceptIssuanceFact) DupKey() (map[types.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)

	dupSet := make(map[string]struct{}, len(fact.items))
	for _, item := range fact.items {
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

type AcceptIssuance struct {
	extras.ExtendedOperation
}

func (op AcceptIssuance) DupKey() (map[types.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)

	if err := extras.AddOperationFeePayerDupKeys(r, op); err != nil {
		return nil, err
	}

	return r, nil
}

func NewAcceptIssuance(fact AcceptIssuanceFact) (AcceptIssuance, error) {
	return AcceptIssuance{
		ExtendedOperation: extras.NewExtendedOperation(AcceptIssuanceHint, fact),
	}, nil
}
