package types

import (
	"fmt"
	"strings"

	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

var MaxSBTHashLength = 1024
var MaxSBTIndex uint64 = 10000

type BurnAuth uint8

const (
	IssuerOnly = iota
	OwnerOnly
	Both
	Neither
)

func (ba BurnAuth) IsValid([]byte) error {
	switch ba {
	case IssuerOnly, OwnerOnly, Both, Neither:
		return nil
	default:
		return util.ErrInvalid.Errorf("invalid burn auth, %d", ba)
	}
}

func (ba BurnAuth) Bytes() []byte {
	return []byte{byte(ba)}
}

func (ba BurnAuth) String() string {
	switch ba {
	case IssuerOnly:
		return "IssuerOnly"
	case OwnerOnly:
		return "OwnerOnly"
	case Both:
		return "Both"
	case Neither:
		return "Neither"
	default:
		return fmt.Sprintf("BurnAuth(%d)", ba)
	}
}

func ParseBurnAuth(s string) (BurnAuth, error) {
	switch s {
	case "IssuerOnly":
		return IssuerOnly, nil
	case "OwnerOnly":
		return OwnerOnly, nil
	case "Both":
		return Both, nil
	case "Neither":
		return Neither, nil
	default:
		return 0, util.ErrInvalid.Errorf("invalid burn auth, %q", s)
	}
}

type SBTHash string

func (hs SBTHash) IsValid([]byte) error {
	if l := len(hs); l > MaxSBTHashLength {
		return util.ErrInvalid.Errorf("sbt hash length over max, %d > %d", l, MaxSBTHashLength)
	}

	if hs != "" && strings.TrimSpace(string(hs)) == "" {
		return util.ErrInvalid.Errorf("empty sbt hash")
	}

	return nil
}

func (hs SBTHash) Bytes() []byte {
	return []byte(hs)
}

func (hs SBTHash) String() string {
	return string(hs)
}

type SBTStatus uint8

const (
	SBTStatusInvalid SBTStatus = iota
	SBTStatusActive
	SBTStatusSuspended
	SBTStatusRevoked
	SBTStatusBurned
)

func (s SBTStatus) IsValid([]byte) error {
	switch s {
	case SBTStatusActive, SBTStatusSuspended, SBTStatusRevoked, SBTStatusBurned:
		return nil
	default:
		return util.ErrInvalid.Errorf("invalid sbt status, %d", s)
	}
}

func (s SBTStatus) Bytes() []byte {
	return []byte{byte(s)}
}

func (s SBTStatus) String() string {
	switch s {
	case SBTStatusActive:
		return "Active"
	case SBTStatusSuspended:
		return "Suspended"
	case SBTStatusRevoked:
		return "Revoked"
	case SBTStatusBurned:
		return "Burned"
	default:
		return fmt.Sprintf("SBTStatus(%d)", s)
	}
}

var SBTHint = hint.MustNewHint("mitum-sbt-sbt-v0.0.1")

type SBT struct {
	hint.BaseHinter
	id       uint64
	status   SBTStatus
	issuer   base.Address
	owner    base.Address
	hash     SBTHash
	uri      URI
	burnAuth BurnAuth
}

func NewSBT(
	id uint64,
	status SBTStatus,
	issuer base.Address,
	owner base.Address,
	hash SBTHash,
	uri URI,
	burnAuth BurnAuth,
) SBT {
	return SBT{
		BaseHinter: hint.NewBaseHinter(SBTHint),
		id:         id,
		status:     status,
		issuer:     issuer,
		owner:      owner,
		hash:       hash,
		uri:        uri,
		burnAuth:   burnAuth,
	}
}

func (s SBT) IsValid([]byte) error {
	if err := util.CheckIsValiders(nil, false,
		s.issuer,
		s.status,
		s.owner,
		s.hash,
		s.uri,
		s.burnAuth,
	); err != nil {
		return err
	}

	if s.uri == "" {
		return util.ErrInvalid.Errorf("empty uri")
	}

	return nil
}

func (s SBT) Bytes() []byte {
	return util.ConcatBytesSlice(
		util.Uint64ToBytes(s.id),
		s.status.Bytes(),
		s.issuer.Bytes(),
		s.owner.Bytes(),
		s.hash.Bytes(),
		[]byte(s.uri.String()),
		s.burnAuth.Bytes(),
	)
}

func (s SBT) ID() uint64 {
	return s.id
}

func (s SBT) Status() SBTStatus {
	return s.status
}

func (s SBT) Issuer() base.Address {
	return s.issuer
}

func (s SBT) Owner() base.Address {
	return s.owner
}

func (s SBT) SBTHash() SBTHash {
	return s.hash
}

func (s SBT) URI() URI {
	return s.uri
}

func (s SBT) BurnAuth() BurnAuth {
	return s.burnAuth
}

func (s SBT) Addresses() []base.Address {
	return []base.Address{s.owner}
}

func (s SBT) Equal(cn SBT) bool {
	if !(s.ID() == cn.ID()) {
		return false
	}

	if s.Status() != cn.Status() {
		return false
	}

	if !s.Issuer().Equal(cn.Issuer()) {
		return false
	}

	if !s.Owner().Equal(cn.Owner()) {
		return false
	}

	if s.SBTHash() != cn.SBTHash() {
		return false
	}

	if s.URI() != cn.URI() {
		return false
	}

	if s.BurnAuth() != cn.BurnAuth() {
		return false
	}

	return true
}
