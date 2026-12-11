package types

import (
	"fmt"

	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var MintProposalHint = hint.MustNewHint("mitum-sbt-mint-proposal-v0.0.1")

type ProposalStatus uint8

const (
	ProposalStatusPending ProposalStatus = iota
	ProposalStatusAccepted
)

func (s ProposalStatus) IsValid([]byte) error {
	if s != ProposalStatusPending && s != ProposalStatusAccepted {
		return util.ErrInvalid.Errorf("invalid proposal status, %d", s)
	}

	return nil
}

func (s ProposalStatus) Bytes() []byte {
	return []byte{byte(s)}
}

func (s ProposalStatus) String() string {
	switch s {
	case ProposalStatusPending:
		return "Pending"
	case ProposalStatusAccepted:
		return "Accepted"
	default:
		return fmt.Sprintf("ProposalStatus(%d)", s)
	}
}

// MintProposal is immutable issuance data awaiting the receiver's acceptance.
type MintProposal struct {
	hint.BaseHinter
	id       uint64
	issuer   base.Address
	receiver base.Address
	hash     SBTHash
	uri      URI
	burnAuth BurnAuth
	status   ProposalStatus
}

func NewMintProposal(
	id uint64,
	issuer, receiver base.Address,
	hash SBTHash,
	uri URI,
	burnAuth BurnAuth,
	status ProposalStatus,
) MintProposal {
	return MintProposal{
		BaseHinter: hint.NewBaseHinter(MintProposalHint),
		id:         id,
		issuer:     issuer,
		receiver:   receiver,
		hash:       hash,
		uri:        uri,
		burnAuth:   burnAuth,
		status:     status,
	}
}

func (p MintProposal) IsValid([]byte) error {
	if p.uri == "" {
		return util.ErrInvalid.Errorf("empty uri")
	}

	return util.CheckIsValiders(
		nil,
		false,
		p.BaseHinter,
		p.issuer,
		p.receiver,
		p.hash,
		p.uri,
		p.burnAuth,
		p.status,
	)
}

func (p MintProposal) Bytes() []byte {
	return util.ConcatBytesSlice(
		util.Uint64ToBytes(p.id),
		p.issuer.Bytes(),
		p.receiver.Bytes(),
		p.hash.Bytes(),
		p.uri.Bytes(),
		p.burnAuth.Bytes(),
		p.status.Bytes(),
	)
}

func (p MintProposal) ID() uint64 { return p.id }

func (p MintProposal) Issuer() base.Address { return p.issuer }

func (p MintProposal) Receiver() base.Address { return p.receiver }

func (p MintProposal) SBTHash() SBTHash { return p.hash }

func (p MintProposal) URI() URI { return p.uri }

func (p MintProposal) BurnAuth() BurnAuth { return p.burnAuth }

func (p MintProposal) Status() ProposalStatus { return p.status }
