package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var (
	RegisterModelFactHint = hint.MustNewHint("mitum-sbt-register-model-operation-fact-v0.0.1")
	RegisterModelHint     = hint.MustNewHint("mitum-sbt-register-model-operation-v0.0.1")
)

type RegisterModelFact struct {
	base.BaseFact
	sender          base.Address
	contract        base.Address
	name            types.CollectionName
	uri             types.URI
	issuanceMode    types.IssuanceMode
	minterWhitelist []base.Address
	currency        ctypes.CurrencyID
}

func NewRegisterModelFact(
	token []byte,
	sender base.Address,
	contract base.Address,
	name types.CollectionName,
	uri types.URI,
	issuanceMode types.IssuanceMode,
	whitelist []base.Address,
	currency ctypes.CurrencyID,
) RegisterModelFact {
	bf := base.NewBaseFact(RegisterModelFactHint, token)
	fact := RegisterModelFact{
		BaseFact:        bf,
		sender:          sender,
		contract:        contract,
		name:            name,
		uri:             uri,
		issuanceMode:    issuanceMode,
		minterWhitelist: whitelist,
		currency:        currency,
	}
	fact.SetHash(fact.GenerateHash())

	return fact
}

func (fact RegisterModelFact) IsValid(b []byte) error {
	if err := fact.BaseHinter.IsValid(nil); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if err := util.CheckIsValiders(nil, false,
		fact.sender,
		fact.contract,
		fact.name,
		fact.uri,
		fact.issuanceMode,
		fact.currency,
	); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if fact.sender.Equal(fact.contract) {
		return common.ErrFactInvalid.Wrap(
			common.ErrSelfTarget.Wrap(errors.Errorf("sender %v is same with contract account", fact.sender)))
	}

	if l := len(fact.minterWhitelist); l > types.MaxWhitelist {
		return common.ErrFactInvalid.Wrap(
			common.ErrArrayLen.Wrap(errors.Errorf("whitelist over allowed, %d > %d", l, types.MaxWhitelist)))
	}

	founds := map[string]struct{}{}
	for _, white := range fact.minterWhitelist {
		if err := white.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}

		if white.Equal(fact.contract) {
			return common.ErrFactInvalid.Wrap(
				common.ErrSelfTarget.Wrap(errors.Errorf("whitelist %v is same with contract account", white)))
		}

		if _, found := founds[white.String()]; found {
			return common.ErrFactInvalid.Wrap(common.ErrDupVal.Wrap(errors.Errorf("whitelist %v", white)))
		}
		founds[white.String()] = struct{}{}
	}

	if err := common.IsValidOperationFact(fact, b); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	return nil
}

func (fact RegisterModelFact) Hash() util.Hash {
	return fact.BaseFact.Hash()
}

func (fact RegisterModelFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(fact.Bytes())
}

func (fact RegisterModelFact) Bytes() []byte {
	as := make([][]byte, len(fact.minterWhitelist))
	for i, white := range fact.minterWhitelist {
		as[i] = white.Bytes()
	}

	return util.ConcatBytesSlice(
		fact.Token(),
		fact.sender.Bytes(),
		fact.contract.Bytes(),
		fact.name.Bytes(),
		fact.uri.Bytes(),
		fact.issuanceMode.Bytes(),
		fact.currency.Bytes(),
		util.ConcatBytesSlice(as...),
	)
}

func (fact RegisterModelFact) Token() base.Token {
	return fact.BaseFact.Token()
}

func (fact RegisterModelFact) Sender() base.Address {
	return fact.sender
}

func (fact RegisterModelFact) Contract() base.Address {
	return fact.contract
}

func (fact RegisterModelFact) Name() types.CollectionName {
	return fact.name
}

func (fact RegisterModelFact) URI() types.URI {
	return fact.uri
}

func (fact RegisterModelFact) IssuanceMode() types.IssuanceMode {
	return fact.issuanceMode
}

func (fact RegisterModelFact) WhiteList() []base.Address {
	return fact.minterWhitelist
}

func (fact RegisterModelFact) Addresses() ([]base.Address, error) {
	l := 2 + len(fact.minterWhitelist)

	as := make([]base.Address, l)
	copy(as, fact.minterWhitelist)

	as[l-2] = fact.sender
	as[l-1] = fact.contract

	return as, nil
}

func (fact RegisterModelFact) FeeBase() (ctypes.CurrencyID, int, int, bool) {
	return fact.Currency(), extras.NoItemFeeBaseItemCount, len(fact.Bytes()), extras.HasNoItem
}

func (fact RegisterModelFact) FeePayer() base.Address {
	return fact.sender
}

func (fact RegisterModelFact) FactUser() base.Address {
	return fact.sender
}

func (fact RegisterModelFact) Signer() base.Address {
	return fact.sender
}

func (fact RegisterModelFact) InActiveContractOwnerHandlerOnly() [][2]base.Address {
	return [][2]base.Address{{fact.contract, fact.sender}}
}

func (fact RegisterModelFact) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[ctypes.DuplicationKeyType][]string)
	r[extras.DuplicationKeyTypeContractStatus] = []string{fact.contract.String()}
	dupSet := make(map[string]struct{}, len(fact.minterWhitelist))
	for _, wh := range fact.minterWhitelist {
		key := wh.String()
		_, found := dupSet[key]
		if !found {
			r[extras.DuplicationKeyTypeNewAddress] = append(
				r[extras.DuplicationKeyTypeNewAddress],
				key,
			)
			dupSet[key] = struct{}{}
		}
	}

	return r, nil
}

func (fact RegisterModelFact) Currency() ctypes.CurrencyID {
	return fact.currency
}

type RegisterModel struct {
	extras.ExtendedOperation
}

func (op RegisterModel) DupKey() (map[ctypes.DuplicationKeyType][]string, error) {
	r := make(map[ctypes.DuplicationKeyType][]string)

	if err := extras.AddOperationFeePayerDupKeys(r, op); err != nil {
		return nil, err
	}

	return r, nil
}

func NewRegisterModel(fact RegisterModelFact) (RegisterModel, error) {
	return RegisterModel{
		ExtendedOperation: extras.NewExtendedOperation(RegisterModelHint, fact),
	}, nil
}
