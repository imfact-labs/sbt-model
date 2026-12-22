package sbt

import (
	"context"
	"sync"

	"github.com/imfact-labs/currency-model/common"
	cstate "github.com/imfact-labs/currency-model/state"
	cestate "github.com/imfact-labs/currency-model/state/extension"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var mintItemProcessorPool = sync.Pool{
	New: func() interface{} {
		return new(MintItemProcessor)
	},
}

var mintProcessorPool = sync.Pool{
	New: func() interface{} {
		return new(MintProcessor)
	},
}

func (Mint) Process(
	_ context.Context, _ base.GetStateFunc,
) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}

type MintItemProcessor struct {
	h      util.Hash
	sender base.Address
	item   MintItem
	idx    uint64
}

func (ipp *MintItemProcessor) PreProcess(
	_ context.Context, _ base.Operation, getStateFunc base.GetStateFunc,
) error {
	e := util.StringError("preprocess MintItemProcessor")

	if err := ipp.item.IsValid(nil); err != nil {
		return e.Wrap(err)
	}

	if _, _, _, cErr := cstate.ExistsCAccount(
		ipp.item.receiver, "receiver", true, false, getStateFunc); cErr != nil {
		return e.Wrap(common.ErrCAccountNA.Wrap(
			errors.Errorf("%v: receiver %v is contract account", cErr, ipp.item.Receiver())))
	}

	if found, _ := cstate.CheckNotExistsState(
		state.StateKeySBT(ipp.item.Contract(), ipp.idx), getStateFunc); found {
		return e.Wrap(
			common.ErrStateE.Wrap(
				errors.Errorf("sbt idx %v already exists in contract account %v", ipp.idx, ipp.item.Contract())))
	}

	fpKey := state.StateKeySBTFingerprint(
		ipp.item.Contract(), ipp.item.Receiver(), ipp.item.SBTHash(), ipp.item.URI(),
	)
	if found, _ := cstate.CheckNotExistsState(fpKey, getStateFunc); found {
		return e.Wrap(
			common.ErrStateE.Wrap(
				errors.Errorf("sbt fingerprint already exists in contract account %v", ipp.item.Contract())))
	}

	return nil
}

func (ipp *MintItemProcessor) Process(
	_ context.Context, _ base.Operation, getStateFunc base.GetStateFunc,
) ([]base.StateMergeValue, error) {
	var sts []base.StateMergeValue

	smv, err := cstate.CreateNotExistAccount(ipp.item.Receiver(), getStateFunc)
	if err != nil {
		return nil, err
	} else if smv != nil {
		sts = append(sts, smv)
	}

	// Direct issuance has no acceptance phase; the minted SBT is immediately active.
	n := types.NewSBT(
		ipp.idx, types.SBTStatusActive, ipp.sender, ipp.item.Receiver(), ipp.item.SBTHash(),
		ipp.item.URI(), ipp.item.burnAuth,
	)
	if err := n.IsValid(nil); err != nil {
		return nil, errors.Errorf("invalid sbt, %v: %v", ipp.idx, err)
	}

	fpKey := state.StateKeySBTFingerprint(
		ipp.item.Contract(), ipp.item.Receiver(), ipp.item.SBTHash(), ipp.item.URI(),
	)
	sts = append(
		sts,
		cstate.NewStateMergeValue(state.StateKeySBT(ipp.item.Contract(), ipp.idx), state.NewSBTStateValue(n)),
		cstate.NewStateMergeValue(fpKey, state.NewSBTFingerprintStateValue(true)),
	)

	return sts, nil
}

func (ipp *MintItemProcessor) Close() {
	ipp.h = nil
	ipp.sender = nil
	ipp.item = MintItem{}
	ipp.idx = 0

	mintItemProcessorPool.Put(ipp)
}

type MintProcessor struct {
	*base.BaseOperationProcessor
}

func NewMintProcessor() ctypes.GetNewProcessor {
	return func(
		height base.Height,
		getStateFunc base.GetStateFunc,
		newPreProcessConstraintFunc base.NewOperationProcessorProcessFunc,
		newProcessConstraintFunc base.NewOperationProcessorProcessFunc,
	) (base.OperationProcessor, error) {
		e := util.StringError("failed to create new MintProcessor")

		nopp := mintProcessorPool.Get()
		opp, ok := nopp.(*MintProcessor)
		if !ok {
			return nil, e.Errorf("expected MintProcessor, not %T", nopp)
		}

		b, err := base.NewBaseOperationProcessor(
			height, getStateFunc, newPreProcessConstraintFunc, newProcessConstraintFunc)
		if err != nil {
			return nil, e.Wrap(err)
		}

		opp.BaseOperationProcessor = b

		return opp, nil
	}
}

func (opp *MintProcessor) PreProcess(
	ctx context.Context, op base.Operation, getStateFunc base.GetStateFunc,
) (context.Context, base.OperationProcessReasonError, error) {
	fact, ok := op.Fact().(MintFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", MintFact{}, op.Fact())), nil
	}

	if err := fact.IsValid(nil); err != nil {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Errorf("%v", err)), nil
	}

	idxes := map[string]uint64{}
	for _, item := range fact.Items() {
		if _, found := idxes[item.contract.String()]; !found {
			st, err := cstate.ExistsState(
				state.SBTStateKey(item.contract, state.CollectionKey), "design", getStateFunc)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMServiceNF).Errorf("sbt service state for contract account, %v: %v", item.Contract(), err)), nil
			}

			design, err := state.StateCollectionValue(st)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMServiceNF).Errorf("sbt service state for contract account, %v: %v", item.Contract(), err)), nil
			}

			if design.Policy().IssuanceMode() == types.IssuanceModeInvalid {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMServiceNF).Errorf("invalid issuance mode, contract %v", item.Contract())), nil
			}

			if design.Policy().IssuanceMode() == types.IssuanceModeReceiverConsent {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMServiceNF).Errorf("mint is not allowed in receiver-consent issuance mode, contract %v", item.Contract())), nil
			}

			if !design.Active() {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMServiceNF).Errorf(
						"sbt service in contract account %v has already been deactivated", item.Contract())), nil

			}

			policy, ok := design.Policy().(types.CollectionPolicy)
			if !ok {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMTypeMismatch).
						Errorf("expected %T, not %T", types.CollectionPolicy{}, design.Policy())), nil
			}
			if policy.IssuanceMode() != types.IssuanceModeDirect {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v", common.ErrMPreProcess.Wrap(common.ErrMValueInvalid).
						Errorf("collection %v requires receiver-consent issuance; use propose-mint", item.Contract())), nil
			}

			_, cSt, aErr, cErr := cstate.ExistsCAccount(
				item.Contract(), "contract", true, true, getStateFunc)
			if aErr != nil {
				return ctx, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Errorf("%v", aErr)), nil
			} else if cErr != nil {
				return ctx, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Errorf("%v", cErr)), nil
			}

			ca, err := cestate.LoadCAStateValue(cSt)
			if err != nil {
				return ctx, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Errorf("%v", err)), nil
			}
			allowed := ca.Owner().Equal(fact.Sender())

			for _, a := range policy.Whitelist() {
				allowed = allowed || a.Equal(fact.Sender())
			}

			if !allowed {
				return ctx, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMAccountNAth).
						Errorf("sender %v is neither the owner nor in the minter whitelist of contract account %v", fact.Sender(), item.Contract()),
				), nil
			}

			st, err = cstate.ExistsState(state.SBTStateKey(item.contract, state.LastIDXKey), "collection index", getStateFunc)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMStateNF).Errorf("collection last index, %v: %v", item.contract, err)), nil
			}

			sbtID, err := state.StateLastSBTIndexValue(st)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError(
					"%v",
					common.ErrMPreProcess.
						Wrap(common.ErrMStateInvalid).Errorf("collection last index, %v: %v", item.contract, err)), nil
			}

			idxes[item.contract.String()] = sbtID
		}
	}

	for _, item := range fact.Items() {
		ip := mintItemProcessorPool.Get()
		ipc, ok := ip.(*MintItemProcessor)
		if !ok {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMTypeMismatch.Errorf("expected MintItemProcessor, not %T", ip)), nil
		}

		ipc.h = op.Hash()
		ipc.sender = fact.Sender()
		ipc.item = item
		ipc.idx = idxes[item.contract.String()]

		if err := ipc.PreProcess(ctx, op, getStateFunc); err != nil {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.Errorf("%v", err),
			), nil
		}
		idxes[item.contract.String()] += 1

		ipc.Close()
	}

	return ctx, nil, nil
}

func (opp *MintProcessor) Process( // nolint:dupl
	ctx context.Context, op base.Operation, getStateFunc base.GetStateFunc) (
	[]base.StateMergeValue, base.OperationProcessReasonError, error,
) {
	e := util.StringError("failed to process Mint")

	fact, _ := op.Fact().(MintFact)
	idxes := map[string]uint64{}
	designs := map[string]types.Design{}

	for _, item := range fact.items {
		idxKey := state.SBTStateKey(item.contract, state.LastIDXKey)
		if _, found := idxes[idxKey]; !found {
			st, err := cstate.ExistsState(idxKey, "collection index", getStateFunc)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("collection last index state not found, %v: %w", item.contract, err), nil
			}

			sbtID, err := state.StateLastSBTIndexValue(st)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("collection last index value not found, %v: %w", item.contract, err), nil
			}

			idxes[idxKey] = sbtID
		}

		if d, found := designs[item.contract.String()]; !found {
			st, _ := cstate.ExistsState(state.SBTStateKey(item.contract, state.CollectionKey), "design", getStateFunc)
			design, _ := state.StateCollectionValue(st)
			de := types.NewDesign(design.Contract(), design.Creator(), design.Active(), design.Count()+1, design.Policy())
			designs[item.contract.String()] = de
		} else {
			de := types.NewDesign(d.Contract(), d.Creator(), d.Active(), d.Count()+1, d.Policy())
			designs[item.contract.String()] = de
		}
	}

	var sts []base.StateMergeValue // nolint:prealloc
	ipcs := make([]*MintItemProcessor, len(fact.Items()))
	for i, item := range fact.Items() {
		idxKey := state.SBTStateKey(item.contract, state.LastIDXKey)
		ip := mintItemProcessorPool.Get()
		ipc, ok := ip.(*MintItemProcessor)
		if !ok {
			return nil, nil, e.Errorf("expected MintItemProcessor, not %T", ip)
		}

		ipc.h = op.Hash()
		ipc.sender = fact.Sender()
		ipc.item = item
		ipc.idx = idxes[idxKey]

		s, err := ipc.Process(ctx, op, getStateFunc)
		if err != nil {
			return nil, base.NewBaseOperationProcessReasonError("failed to process MintItem; %w", err), nil
		}
		sts = append(sts, s...)

		idxes[idxKey] += 1
		ipcs[i] = ipc
	}
	for _, design := range designs {
		sts = append(
			sts,
			cstate.NewStateMergeValue(
				state.SBTStateKey(design.Contract(), state.CollectionKey),
				state.NewCollectionStateValue(design)),
		)
	}

	for key, idx := range idxes {
		iv := cstate.NewStateMergeValue(key, state.NewLastSBTIndexStateValue(idx))
		sts = append(sts, iv)
	}

	for _, ipc := range ipcs {
		ipc.Close()
	}

	idxes = nil

	return sts, nil, nil
}

func (opp *MintProcessor) Close() error {
	mintProcessorPool.Put(opp)

	return nil
}
