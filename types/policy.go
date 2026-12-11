package types

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/pkg/errors"
)

var MaxWhitelist = 20

var (
	MinLengthCollectionName = 3
	MaxLengthCollectionName = 30
	ReValidCollectionName   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\s]+$`)
)

type CollectionName string

func (cn CollectionName) IsValid([]byte) error {
	l := len(cn)

	if l < MinLengthCollectionName {
		return util.ErrInvalid.Errorf(
			"collection name length under min, %d < %d", l, MinLengthCollectionName)
	}

	if l > MaxLengthCollectionName {
		return util.ErrInvalid.Errorf(
			"collection name length over max, %d > %d", l, MaxLengthCollectionName)
	}

	if !ReValidCollectionName.Match([]byte(cn)) {
		return util.ErrInvalid.Errorf("wrong collection name, %v", cn)
	}

	return nil
}

func (cn CollectionName) Bytes() []byte {
	return []byte(cn)
}

func (cn CollectionName) String() string {
	return string(cn)
}

type IssuanceMode uint8

const (
	IssuanceModeInvalid         IssuanceMode = iota
	IssuanceModeDirect                       // issuer가 바로 SBT 발행
	IssuanceModeReceiverConsent              // receiver 수락 후에만 SBT 발행
)

func (m IssuanceMode) IsValid([]byte) error {
	switch m {
	case IssuanceModeDirect, IssuanceModeReceiverConsent:
		return nil
	default:
		return util.ErrInvalid.Errorf("invalid issuance mode, %d", m)
	}
}

func (m IssuanceMode) Bytes() []byte {
	return []byte{byte(m)}
}

func (m IssuanceMode) String() string {
	switch m {
	case IssuanceModeDirect:
		return "Direct"
	case IssuanceModeReceiverConsent:
		return "ReceiverConsent"
	default:
		return fmt.Sprintf("IssuanceMode(%d)", m)
	}
}

var CollectionPolicyHint = hint.MustNewHint("mitum-sbt-collection-policy-v0.0.1")

type CollectionPolicy struct {
	hint.BaseHinter
	name         CollectionName
	uri          URI
	issuanceMode IssuanceMode
	whitelist    []base.Address
}

func NewCollectionPolicy(name CollectionName, uri URI, issuanceMode IssuanceMode, whitelist []base.Address) CollectionPolicy {
	return CollectionPolicy{
		BaseHinter:   hint.NewBaseHinter(CollectionPolicyHint),
		name:         name,
		uri:          uri,
		issuanceMode: issuanceMode,
		whitelist:    whitelist,
	}
}

func (policy CollectionPolicy) IsValid([]byte) error {
	if err := util.CheckIsValiders(nil, false,
		policy.BaseHinter,
		policy.name,
		policy.uri,
		policy.issuanceMode,
	); err != nil {
		return err
	}

	if l := len(policy.whitelist); l > MaxWhitelist {
		return common.ErrArrayLen.Wrap(errors.Errorf("whitelist over allowed, %d > %d", l, MaxWhitelist))
	}

	founds := map[string]struct{}{}
	for _, white := range policy.whitelist {
		if err := white.IsValid(nil); err != nil {
			return err
		}
		if _, found := founds[white.String()]; found {
			return common.ErrDupVal.Wrap(errors.Errorf("duplicate white found, %v", white))
		}
		founds[white.String()] = struct{}{}
	}

	return nil
}

func (policy CollectionPolicy) Bytes() []byte {
	as := make([][]byte, len(policy.whitelist))
	for i, white := range policy.whitelist {
		as[i] = white.Bytes()
	}

	return util.ConcatBytesSlice(
		policy.name.Bytes(),
		policy.uri.Bytes(),
		policy.issuanceMode.Bytes(),
		util.ConcatBytesSlice(as...),
	)
}

func (policy CollectionPolicy) Name() CollectionName {
	return policy.name
}

func (policy CollectionPolicy) URI() URI {
	return policy.uri
}

func (policy CollectionPolicy) Whitelist() []base.Address {
	return policy.whitelist
}

func (policy CollectionPolicy) IssuanceMode() IssuanceMode {
	return policy.issuanceMode
}

func (policy CollectionPolicy) Addresses() ([]base.Address, error) {
	return policy.whitelist, nil
}

func (policy CollectionPolicy) Equal(c BasePolicy) bool {
	cPolicy, ok := c.(CollectionPolicy)
	if !ok {
		return false
	}

	if policy.name != cPolicy.name {
		return false
	}

	if policy.uri != cPolicy.uri {
		return false
	}

	if len(policy.whitelist) != len(cPolicy.whitelist) {
		return false
	}

	whitelist := policy.Whitelist()
	cWhitelist := cPolicy.Whitelist()
	sort.Slice(whitelist, func(i, j int) bool {
		return bytes.Compare(whitelist[j].Bytes(), whitelist[i].Bytes()) < 0
	})
	sort.Slice(cWhitelist, func(i, j int) bool {
		return bytes.Compare(cWhitelist[j].Bytes(), cWhitelist[i].Bytes()) < 0
	})

	for i := range whitelist {
		if !whitelist[i].Equal(cWhitelist[i]) {
			return false
		}
	}

	if policy.issuanceMode != cPolicy.issuanceMode {
		return false
	}

	return true
}
