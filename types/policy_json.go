package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type CollectionPolicyJSONMarshaler struct {
	hint.BaseHinter
	Name         CollectionName `json:"name"`
	URI          URI            `json:"uri"`
	Whitelist    []base.Address `json:"minter_whitelist"`
	IssuanceMode IssuanceMode   `json:"issuance_mode"`
}

func (policy CollectionPolicy) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(CollectionPolicyJSONMarshaler{
		BaseHinter:   policy.BaseHinter,
		Name:         policy.name,
		URI:          policy.uri,
		Whitelist:    policy.whitelist,
		IssuanceMode: policy.issuanceMode,
	})
}

type CollectionPolicyJSONUnmarshaler struct {
	Hint         hint.Hint    `json:"_hint"`
	Name         string       `json:"name"`
	URI          string       `json:"uri"`
	Whitelist    []string     `json:"minter_whitelist"`
	IssuanceMode IssuanceMode `json:"issuance_mode"`
}

func (policy *CollectionPolicy) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of CollectionPolicy")

	var u CollectionPolicyJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	return policy.unpack(enc, u.Hint, u.Name, u.URI, u.Whitelist, u.IssuanceMode)
}
