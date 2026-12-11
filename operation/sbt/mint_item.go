package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

type CollectionItem interface {
	util.Byter
	util.IsValider
}

var MintItemHint = hint.MustNewHint("mitum-sbt-mint-item-v0.0.1")

type MintItem struct {
	hint.BaseHinter
	contract base.Address
	receiver base.Address
	hash     types.SBTHash
	uri      types.URI
	burnAuth types.BurnAuth
}

func NewMintItem(
	contract base.Address,
	receiver base.Address,
	hash types.SBTHash,
	uri types.URI,
	burnAuth types.BurnAuth,
) MintItem {
	return MintItem{
		BaseHinter: hint.NewBaseHinter(MintItemHint),
		contract:   contract,
		receiver:   receiver,
		hash:       hash,
		uri:        uri,
		burnAuth:   burnAuth,
	}
}

func (it MintItem) Bytes() []byte {
	return util.ConcatBytesSlice(
		it.contract.Bytes(),
		it.receiver.Bytes(),
		it.hash.Bytes(),
		it.uri.Bytes(),
		it.burnAuth.Bytes(),
	)
}

func (it MintItem) IsValid([]byte) error {
	if it.receiver.Equal(it.contract) {
		return common.ErrSelfTarget.Wrap(errors.Errorf("receiver %v is same with contract account", it.receiver))
	}

	if it.uri == "" {
		return util.ErrInvalid.Errorf("empty uri")
	}

	return util.CheckIsValiders(
		nil,
		false,
		it.BaseHinter,
		it.contract,
		it.receiver,
		it.hash,
		it.uri,
		it.burnAuth,
	)
}

func (it MintItem) Contract() base.Address {
	return it.contract
}

func (it MintItem) Receiver() base.Address {
	return it.receiver
}

func (it MintItem) SBTHash() types.SBTHash {
	return it.hash
}

func (it MintItem) URI() types.URI {
	return it.uri
}

func (it MintItem) BurnAuth() types.BurnAuth {
	return it.burnAuth
}

func (it MintItem) Addresses() ([]base.Address, error) {
	as := []base.Address{}
	as = append(as, it.receiver)

	return as, nil
}
