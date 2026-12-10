package types

import (
	"net/url"
	"strings"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/pkg/errors"
)

var MaxPaymentParameter uint = 99
var MaxCount uint64 = 100000

type PaymentParameter uint

func (pp PaymentParameter) IsValid([]byte) error {
	if uint(pp) > MaxPaymentParameter {
		return util.ErrInvalid.Errorf("payment parameter over max, %d > %d", pp, MaxPaymentParameter)
	}

	return nil
}

func (pp PaymentParameter) Bytes() []byte {
	return util.UintToBytes(uint(pp))
}

func (pp PaymentParameter) Uint() uint {
	return uint(pp)
}

var MaxURILength = 1000

type URI string

func (uri URI) IsValid([]byte) error {
	if _, err := url.Parse(string(uri)); err != nil {
		return err
	}

	if l := len(uri); l > MaxURILength {
		return util.ErrInvalid.Errorf("uri length over max, %d > %d", l, MaxURILength)
	}

	if uri != "" && strings.TrimSpace(string(uri)) == "" {
		return util.ErrInvalid.Errorf("empty uri")
	}

	return nil
}

func (uri URI) Bytes() []byte {
	return []byte(uri)
}

func (uri URI) String() string {
	return string(uri)
}

var DesignHint = hint.MustNewHint("mitum-sbt-design-v0.0.1")

type Design struct {
	hint.BaseHinter
	contract base.Address
	creator  base.Address
	active   bool
	count    uint64
	policy   BasePolicy
}

func NewDesign(contract base.Address, creator base.Address, active bool, count uint64, policy BasePolicy) Design {
	return Design{
		BaseHinter: hint.NewBaseHinter(DesignHint),
		contract:   contract,
		creator:    creator,
		active:     active,
		count:      count,
		policy:     policy,
	}
}

func (de Design) IsValid([]byte) error {
	if err := util.CheckIsValiders(nil, false,
		de.BaseHinter,
		de.contract,
		de.creator,
		de.policy,
	); err != nil {
		return err
	}

	if de.count > MaxCount {
		return common.ErrValueInvalid.Wrap(errors.Errorf("count %d > Max Collection sbt %d", de.count, MaxCount))
	}

	if de.contract.Equal(de.creator) {
		return util.ErrInvalid.Errorf("contract account %v is same with creator", de.contract)
	}

	return nil
}

func (de Design) Bytes() []byte {
	ab := make([]byte, 1)
	if de.active {
		ab[0] = 1
	} else {
		ab[0] = 0
	}

	return util.ConcatBytesSlice(
		de.contract.Bytes(),
		de.creator.Bytes(),
		ab,
		util.Uint64ToBytes(de.count),
		de.policy.Bytes(),
	)
}

func (de Design) Hash() util.Hash {
	return de.GenerateHash()
}

func (de Design) GenerateHash() util.Hash {
	return valuehash.NewSHA256(de.Bytes())
}

func (de Design) Contract() base.Address {
	return de.contract
}

func (de Design) Creator() base.Address {
	return de.creator
}

func (de Design) Active() bool {
	return de.active
}

func (de Design) Count() uint64 {
	return de.count
}

func (de Design) Policy() BasePolicy {
	return de.policy
}

func (de Design) Addresses() ([]base.Address, error) {
	as := make([]base.Address, 2)

	as[0] = de.contract
	as[1] = de.creator

	if ads, err := de.Policy().Addresses(); err != nil {
		return as, err
	} else {
		as = append(as, ads...)
	}

	return as, nil
}

func (de Design) Equal(cd Design) bool {
	if !de.contract.Equal(cd.contract) {
		return false
	}

	if !de.creator.Equal(cd.creator) {
		return false
	}

	if de.active != cd.active {
		return false
	}

	if de.count != cd.count {
		return false
	}

	if !de.policy.Equal(cd.policy) {
		return false
	}

	if de.Hash() != cd.Hash() {
		return false
	}

	return true
}

type BasePolicy interface {
	util.IsValider
	Bytes() []byte
	Addresses() ([]base.Address, error)
	Equal(c BasePolicy) bool
	IssuanceMode() IssuanceMode
}
