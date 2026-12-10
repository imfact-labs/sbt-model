package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/sbt-model/types"
)

type RegisterModelFactJSONMarshaler struct {
	base.BaseFactJSONMarshaler
	Sender       base.Address         `json:"sender"`
	Contract     base.Address         `json:"contract"`
	Name         types.CollectionName `json:"name"`
	URI          types.URI            `json:"uri"`
	IssuanceMode types.IssuanceMode   `json:"issuance_mode"`
	Whitelist    []base.Address       `json:"minter_whitelist"`
	Currency     ctypes.CurrencyID    `json:"currency"`
}

func (fact RegisterModelFact) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(RegisterModelFactJSONMarshaler{
		BaseFactJSONMarshaler: fact.BaseFact.JSONMarshaler(),
		Sender:                fact.sender,
		Contract:              fact.contract,
		Name:                  fact.name,
		URI:                   fact.uri,
		IssuanceMode:          fact.issuanceMode,
		Whitelist:             fact.minterWhitelist,
		Currency:              fact.currency,
	})
}

type RegisterModelFactJSONUnmarshaler struct {
	base.BaseFactJSONUnmarshaler
	Sender       string             `json:"sender"`
	Contract     string             `json:"contract"`
	Name         string             `json:"name"`
	URI          string             `json:"uri"`
	IssuanceMode types.IssuanceMode `json:"issuance_mode"`
	Whitelist    []string           `json:"minter_whitelist"`
	Currency     string             `json:"currency"`
}

func (fact *RegisterModelFact) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u RegisterModelFactJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *fact)
	}

	fact.BaseFact.SetJSONUnmarshaler(u.BaseFactJSONUnmarshaler)
	if err := fact.unmarshal(enc, u.Sender, u.Contract, u.Name, u.URI, u.IssuanceMode, u.Whitelist, u.Currency); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *fact)
	}

	return nil
}

func (op RegisterModel) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(OperationMarshaler{
		BaseOperationJSONMarshaler:           op.BaseOperation.JSONMarshaler(),
		BaseOperationExtensionsJSONMarshaler: op.BaseOperationExtensions.JSONMarshaler(),
	})
}

func (op *RegisterModel) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var ubo common.BaseOperation
	if err := ubo.DecodeJSON(b, enc); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *op)
	}

	op.BaseOperation = ubo

	var ueo extras.BaseOperationExtensions
	if err := ueo.DecodeJSON(b, enc); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *op)
	}

	op.BaseOperationExtensions = &ueo

	return nil
}
