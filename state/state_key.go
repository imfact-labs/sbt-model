package state

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/imfact-labs/sbt-model/types"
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
	SBTFingerprintKey
)

var (
	SBTPrefix                         = "sbt"
	StateKeyCollectionSuffix          = "collection"
	StateKeyLastSBTIDXSuffix          = "lastsbtidx"
	StateKeySBTSuffix                 = "sbt"
	StateKeyLastMintProposalIDXSuffix = "lastmintproposalidx"
	StateKeyMintProposalSuffix        = "mintproposal"
	StateKeySBTFingerprintSuffix      = "fingerprint"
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

func SBTFingerprintDigest(receiver base.Address, hash types.SBTHash, uri types.URI) string {
	return valuehash.NewSHA256(util.ConcatBytesSlice(
		lengthPrefixed(receiver.Bytes()),
		lengthPrefixed(hash.Bytes()),
		lengthPrefixed(uri.Bytes()),
	)).String()
}

func StateKeySBTFingerprint(contract, receiver base.Address, hash types.SBTHash, uri types.URI) string {
	digest := SBTFingerprintDigest(receiver, hash, uri)
	return fmt.Sprintf("%s:%s:%s", StateKeySBTPrefix(contract), digest, StateKeySBTFingerprintSuffix)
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
	case strings.HasSuffix(key, StateKeySBTFingerprintSuffix):
		return SBTFingerprintKey, nil
	default:
		return NilKey, errors.Errorf("invalid SBT State Key, %s", key)
	}
}

func lengthPrefixed(b []byte) []byte {
	return append(util.Uint64ToBytes(uint64(len(b))), b...)
}
