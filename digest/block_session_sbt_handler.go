package digest

import (
	cdigest "github.com/imfact-labs/currency-model/digest"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/sbt-model/state"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func PrepareSBTs(bs *cdigest.BlockSession, st base.State) (string, []mongo.WriteModel, error) {
	stateKey, err := state.ParseSBTStateKey(st.Key())
	if err != nil {
		return "", nil, nil
	}
	switch stateKey {
	case state.CollectionKey:
		j, err := handleSBTCollectionState(bs, st)
		if err != nil {
			return "", nil, err
		}

		return DefaultColNameSBTCollection, j, nil
	case state.SBTKey:
		j, err := handleSBTState(bs, st)
		if err != nil {
			return "", nil, err
		}

		return DefaultColNameSBT, j, nil
	case state.MintProposalKey:
		j, err := handleMintProposalState(bs, st)
		if err != nil {
			return "", nil, err
		}
		return DefaultColNameMintProposal, j, nil
	case state.SBTFingerprintKey:
		j, err := handleSBTFingerprintState(bs, st)
		if err != nil {
			return "", nil, err
		}
		return DefaultColNameSBTFingerprint, j, nil
	}

	return "", nil, nil
}

func handleMintProposalState(bs *cdigest.BlockSession, st base.State) ([]mongo.WriteModel, error) {
	doc, err := NewMintProposalDoc(st, bs.Database().Encoder())
	if err != nil {
		return nil, err
	}
	return []mongo.WriteModel{mongo.NewInsertOneModel().SetDocument(doc)}, nil
}

func handleSBTCollectionState(bs *cdigest.BlockSession, st base.State) ([]mongo.WriteModel, error) {
	if sbtCollectionDoc, err := NewSBTCollectionDoc(st, bs.Database().Encoder()); err != nil {
		return nil, err
	} else {
		return []mongo.WriteModel{
			mongo.NewInsertOneModel().SetDocument(sbtCollectionDoc),
		}, nil
	}
}

func handleSBTState(bs *cdigest.BlockSession, st base.State) ([]mongo.WriteModel, error) {
	if sbtDoc, err := NewSBTDoc(st, bs.Database().Encoder()); err != nil {
		return nil, err
	} else {
		return []mongo.WriteModel{
			mongo.NewInsertOneModel().SetDocument(sbtDoc),
		}, nil
	}
}

func handleSBTFingerprintState(bs *cdigest.BlockSession, st base.State) ([]mongo.WriteModel, error) {
	doc, err := NewSBTFingerprintDoc(st, bs.Database().Encoder())
	if err != nil {
		return nil, err
	}
	return []mongo.WriteModel{mongo.NewInsertOneModel().SetDocument(doc)}, nil
}
