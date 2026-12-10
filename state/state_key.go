package state

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/imfact-labs/mitum2/base"
	"github.com/pkg/errors"
)

type StateKey int

const (
	NilKey = iota
	CollectionKey
	OperatorsKey
	LastIDXKey
	SBTKey
	LastMintProposalIDXKey
	MintProposalKey
)

var (
	SBTPrefix                         = "sbt"
	StateKeyCollectionSuffix          = "collection"
	StateKeyLastSBTIDXSuffix          = "lastsbtidx"
	StateKeySBTSuffix                 = "sbt"
	StateKeyLastMintProposalIDXSuffix = "lastmintproposalidx"
	StateKeyMintProposalSuffix        = "mintproposal"
)

func StateKeySBTPrefix(addr base.Address) string {
	return fmt.Sprintf("%s:%s", SBTPrefix, addr.String())
}

func SBTStateKey(
	contract base.Address,
	keyType StateKey,
) string {
	prefix := StateKeySBTPrefix(contract)
	var stateKey string
	switch keyType {
	case CollectionKey:
		stateKey = fmt.Sprintf("%s:%s", prefix, StateKeyCollectionSuffix)
	case LastIDXKey:
		stateKey = fmt.Sprintf("%s:%s", prefix, StateKeyLastSBTIDXSuffix)
	case LastMintProposalIDXKey:
		stateKey = fmt.Sprintf("%s:%s", prefix, StateKeyLastMintProposalIDXSuffix)
	}

	return stateKey
}

func StateKeyMintProposal(contract base.Address, id uint64) string {
	return fmt.Sprintf("%s:%s:%s", StateKeySBTPrefix(contract), strconv.FormatUint(id, 10), StateKeyMintProposalSuffix)
}

func StateKeySBT(contract base.Address, id uint64) string {
	return fmt.Sprintf("%s:%s:%s", StateKeySBTPrefix(contract), strconv.FormatUint(id, 10), StateKeySBTSuffix)
}

func ParseSBTStateKey(key string) (StateKey, error) {
	if !strings.HasPrefix(key, SBTPrefix) {
		return NilKey, errors.Errorf("invalid SBT State Key, %s", key)
	}
	switch {
	case strings.HasSuffix(key, StateKeyCollectionSuffix):
		return CollectionKey, nil
	case strings.HasSuffix(key, StateKeySBTSuffix):
		return SBTKey, nil
	case strings.HasSuffix(key, StateKeyMintProposalSuffix):
		return MintProposalKey, nil
	case strings.HasSuffix(key, StateKeyLastSBTIDXSuffix):
		return LastIDXKey, nil
	case strings.HasSuffix(key, StateKeyLastMintProposalIDXSuffix):
		return LastMintProposalIDXKey, nil
	default:
		return NilKey, errors.Errorf("invalid SBT State Key, %s", key)
	}
}
