package spec

import (
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/sbt-model/operation/sbt"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
)

var AddedHinters = []encoder.DecodeDetail{
	// revive:disable-next-line:line-length-limit
	{Hint: types.SBTHint, Instance: types.SBT{}},
	{Hint: types.MintProposalHint, Instance: types.MintProposal{}},
	{Hint: types.DesignHint, Instance: types.Design{}},
	{Hint: types.CollectionPolicyHint, Instance: types.CollectionPolicy{}},

	{Hint: sbt.RegisterModelHint, Instance: sbt.RegisterModel{}},
	{Hint: sbt.UpdateModelConfigHint, Instance: sbt.UpdateModelConfig{}},
	{Hint: sbt.MintItemHint, Instance: sbt.MintItem{}},
	{Hint: sbt.ProposeMintItemHint, Instance: sbt.ProposeMintItem{}},
	{Hint: sbt.MintHint, Instance: sbt.Mint{}},
	{Hint: sbt.ProposeMintHint, Instance: sbt.ProposeMint{}},
	{Hint: sbt.AcceptIssuanceItemHint, Instance: sbt.AcceptIssuanceItem{}},
	{Hint: sbt.AcceptIssuanceHint, Instance: sbt.AcceptIssuance{}},
	{Hint: sbt.BurnSBTItemHint, Instance: sbt.BurnSBTItem{}},
	{Hint: sbt.BurnSBTHint, Instance: sbt.BurnSBT{}},
	{Hint: sbt.RevokeSBTItemHint, Instance: sbt.RevokeSBTItem{}},
	{Hint: sbt.RevokeSBTHint, Instance: sbt.RevokeSBT{}},
	{Hint: sbt.SuspendSBTItemHint, Instance: sbt.SuspendSBTItem{}},
	{Hint: sbt.SuspendSBTHint, Instance: sbt.SuspendSBT{}},
	{Hint: sbt.RestoreSBTItemHint, Instance: sbt.RestoreSBTItem{}},
	{Hint: sbt.RestoreSBTHint, Instance: sbt.RestoreSBT{}},

	{Hint: state.LastSBTIndexStateValueHint, Instance: state.LastSBTIndexStateValue{}},
	{Hint: state.LastMintProposalIndexStateValueHint, Instance: state.LastMintProposalIndexStateValue{}},
	{Hint: state.MintProposalStateValueHint, Instance: state.MintProposalStateValue{}},
	{Hint: state.SBTStateValueHint, Instance: state.SBTStateValue{}},
	{Hint: state.CollectionStateValueHint, Instance: state.CollectionStateValue{}},
	{Hint: state.SBTFingerprintStateValueHint, Instance: state.SBTFingerprintStateValue{}},
}

var AddedSupportedHinters = []encoder.DecodeDetail{
	{Hint: sbt.RegisterModelFactHint, Instance: sbt.RegisterModelFact{}},
	{Hint: sbt.UpdateModelConfigFactHint, Instance: sbt.UpdateModelConfigFact{}},
	{Hint: sbt.MintFactHint, Instance: sbt.MintFact{}},
	{Hint: sbt.ProposeMintFactHint, Instance: sbt.ProposeMintFact{}},
	{Hint: sbt.AcceptIssuanceFactHint, Instance: sbt.AcceptIssuanceFact{}},
	{Hint: sbt.BurnSBTFactHint, Instance: sbt.BurnSBTFact{}},
	{Hint: sbt.RevokeSBTFactHint, Instance: sbt.RevokeSBTFact{}},
	{Hint: sbt.SuspendSBTFactHint, Instance: sbt.SuspendSBTFact{}},
	{Hint: sbt.RestoreSBTFactHint, Instance: sbt.RestoreSBTFact{}},
}
