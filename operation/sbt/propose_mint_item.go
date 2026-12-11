package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var ProposeMintItemHint = hint.MustNewHint("mitum-sbt-propose-mint-item-v0.0.1")

type ProposeMintItem struct {
	hint.BaseHinter
	contract, receiver base.Address
	hash               types.SBTHash
	uri                types.URI
	burnAuth           types.BurnAuth
}

func NewProposeMintItem(c, r base.Address, h types.SBTHash, u types.URI, b types.BurnAuth) ProposeMintItem {
	return ProposeMintItem{BaseHinter: hint.NewBaseHinter(ProposeMintItemHint), contract: c, receiver: r, hash: h, uri: u, burnAuth: b}
}
func (it ProposeMintItem) Bytes() []byte {
	return util.ConcatBytesSlice(it.contract.Bytes(), it.receiver.Bytes(), it.hash.Bytes(), it.uri.Bytes(), it.burnAuth.Bytes())
}
func (it ProposeMintItem) IsValid([]byte) error {
	if it.receiver.Equal(it.contract) {
		return common.ErrSelfTarget.Wrap(errors.Errorf("receiver is contract account"))
	}

	if it.uri == "" {
		return util.ErrInvalid.Errorf("empty uri")
	}

	return util.CheckIsValiders(nil, false, it.BaseHinter, it.contract, it.receiver, it.hash, it.uri, it.burnAuth)
}
func (it ProposeMintItem) Contract() base.Address   { return it.contract }
func (it ProposeMintItem) Receiver() base.Address   { return it.receiver }
func (it ProposeMintItem) SBTHash() types.SBTHash   { return it.hash }
func (it ProposeMintItem) URI() types.URI           { return it.uri }
func (it ProposeMintItem) BurnAuth() types.BurnAuth { return it.burnAuth }
func (it ProposeMintItem) Addresses() ([]base.Address, error) {
	return []base.Address{it.receiver}, nil
}
