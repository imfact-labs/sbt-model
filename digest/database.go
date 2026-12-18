package digest

import (
	"context"
	"strconv"

	"github.com/imfact-labs/currency-model/common"
	cdigest "github.com/imfact-labs/currency-model/digest"
	cutil "github.com/imfact-labs/currency-model/digest/util"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	DefaultColNameSBTCollection  = "digest_sbtcollection"
	DefaultColNameSBT            = "digest_sbt"
	DefaultColNameSBTOperator    = "digest_sbtoperator"
	DefaultColNameMintProposal   = "digest_sbt_mint_proposal"
	DefaultColNameSBTFingerprint = "digest_sbt_fingerprint"
)

const maxLimit int64 = 10

func MintProposal(st *cdigest.Database, contract, idx string) (*types.MintProposal, error) {
	i, err := strconv.ParseUint(idx, 10, 64)
	if err != nil {
		return nil, err
	}
	filter := cutil.NewBSONFilter("contract", contract).Add("mint_proposal_idx", i)
	var proposal *types.MintProposal
	var sta base.State
	err = st.MongoClient().GetByFilter(DefaultColNameMintProposal, filter.D(), func(res *mongo.SingleResult) error {
		var e error
		sta, e = cdigest.LoadState(res.Decode, st.Encoders())
		if e != nil {
			return e
		}
		proposal, e = state.StateMintProposalValue(sta)
		return e
	}, options.FindOne().SetSort(cutil.NewBSONFilter("height", -1).D()))
	if err != nil {
		return nil, util.ErrNotFound.Errorf("mint proposal for contract account %v, idx %v", contract, idx)
	}
	return proposal, nil
}

func SBTFingerprint(st *cdigest.Database, contract, fingerprint string) (bool, error) {
	filter := cutil.NewBSONFilter("contract", contract).Add("fingerprint", fingerprint)

	var exists bool
	var sta base.State
	err := st.MongoClient().GetByFilter(
		DefaultColNameSBTFingerprint,
		filter.D(),
		func(res *mongo.SingleResult) error {
			var e error
			sta, e = cdigest.LoadState(res.Decode, st.Encoders())
			if e != nil {
				return e
			}
			exists, e = state.StateSBTFingerprintValue(sta)
			return e
		},
		options.FindOne().SetSort(cutil.NewBSONFilter("height", -1).D()),
	)
	if err != nil {
		return false, util.ErrNotFound.Errorf("sbt fingerprint for contract account %v, fingerprint %v", contract, fingerprint)
	}
	if !exists {
		return false, util.ErrNotFound.Errorf("sbt fingerprint for contract account %v, fingerprint %v", contract, fingerprint)
	}

	return true, nil
}

func SBTCollection(st *cdigest.Database, contract string) (*types.Design, error) {
	filter := cutil.NewBSONFilter("contract", contract)

	var design *types.Design
	var sta base.State
	var err error
	if err := st.MongoClient().GetByFilter(
		DefaultColNameSBTCollection,
		filter.D(),
		func(res *mongo.SingleResult) error {
			sta, err = cdigest.LoadState(res.Decode, st.Encoders())
			if err != nil {
				return err
			}

			design, err = state.StateCollectionValue(sta)
			if err != nil {
				return err
			}

			return nil
		},
		options.FindOne().SetSort(cutil.NewBSONFilter("height", -1).D()),
	); err != nil {
		return nil, util.ErrNotFound.WithMessage(err, "sbt collection for contract account %v", contract)
	}

	return design, nil
}

func SBT(st *cdigest.Database, contract, idx string) (*types.SBT, error) {
	i, err := strconv.ParseUint(idx, 10, 64)
	if err != nil {
		return nil, err
	}

	filter := cutil.NewBSONFilter("contract", contract)
	filter = filter.Add("sbt_idx", i)

	var sbt *types.SBT
	var sta base.State
	if err = st.MongoClient().GetByFilter(
		DefaultColNameSBT,
		filter.D(),
		func(res *mongo.SingleResult) error {
			sta, err = cdigest.LoadState(res.Decode, st.Encoders())
			if err != nil {
				return err
			}
			sbt, err = state.StateSBTValue(sta)
			if err != nil {
				return err
			}

			return nil
		},
		options.FindOne().SetSort(cutil.NewBSONFilter("height", -1).D()),
	); err != nil {
		return nil, util.ErrNotFound.Errorf("sbt token for contract account %v, sbt idx %v", contract, idx)
	}

	return sbt, nil
}

func SBTsByCollection(
	st *cdigest.Database,
	contract, factHash, offset string,
	reverse bool,
	limit int64,
	callback func(sbt types.SBT, st base.State) (bool, error),
) error {
	sortDir := 1
	cmpOp := "$gt"
	if reverse {
		sortDir = -1
		cmpOp = "$lt"
	}

	match := bson.D{
		{Key: "contract", Value: contract},
	}

	if factHash != "" {
		match = append(match, bson.E{
			Key: "d.operations",
			Value: bson.M{
				"$in": []string{factHash},
			},
		})
	}

	if offset != "" {
		offsetInt, err := strconv.ParseUint(offset, 10, 64)
		if err != nil {
			return common.ErrValueInvalid.Errorf("invalid offset value, %v: %v", offset, err)
		}
		match = append(match, bson.E{
			Key:   "sbt_idx",
			Value: bson.D{{Key: cmpOp, Value: offsetInt}},
		})
	}

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "sbt_idx", Value: sortDir},
			{Key: "height", Value: -1},
			{Key: "_id", Value: -1},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$sbt_idx"},
			{Key: "doc", Value: bson.D{{Key: "$first", Value: "$$ROOT"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "_id", Value: sortDir},
		}}},
		bson.D{{Key: "$replaceRoot", Value: bson.D{
			{Key: "newRoot", Value: "$doc"},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "sbt_idx", Value: sortDir},
		}}},
	}

	if limit > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$limit", Value: limit}})
	}

	return st.MongoClient().Aggregate(
		context.Background(),
		DefaultColNameSBT,
		pipeline,
		func(cursor *mongo.Cursor) (bool, error) {
			st, err := cdigest.LoadState(cursor.Decode, st.Encoders())
			if err != nil {
				return false, err
			}
			sbt, err := state.StateSBTValue(st)
			if err != nil {
				return false, err
			}
			return callback(*sbt, st)
		},
	)
}

func SBTHistoryBySBTIdx(
	st *cdigest.Database,
	contract,
	sbtIdx string,
	reverse bool,
	offset string,
	limit int64,
	callback func(*types.SBT, int64) (bool, error),
) error {
	i, err := strconv.ParseUint(sbtIdx, 10, 64)
	if err != nil {
		return err
	}

	filter, err := buildSBTHistoryFilterBySBTIdx(contract, i, offset, reverse)
	if err != nil {
		return err
	}

	sr := 1
	if reverse {
		sr = -1
	}

	opt := options.Find().SetSort(
		cutil.NewBSONFilter("height", sr).D(),
	)

	switch {
	case limit <= 0:
	case limit > maxLimit:
		opt = opt.SetLimit(maxLimit)
	default:
		opt = opt.SetLimit(limit)
	}

	return st.MongoClient().Find(
		context.Background(),
		DefaultColNameSBT,
		filter,
		func(cursor *mongo.Cursor) (bool, error) {
			sta, err := cdigest.LoadState(cursor.Decode, st.Encoders())
			if err != nil {
				return false, err
			}
			sbt, err := state.StateSBTValue(sta)
			if err != nil {
				return false, err
			}
			return callback(sbt, sta.Height().Int64())
		},
		opt,
	)
}

func buildSBTHistoryFilterBySBTIdx(contract string, sbtIdx uint64, offset string, reverse bool) (bson.D, error) {
	filterA := bson.A{
		bson.D{{Key: "contract", Value: contract}},
		bson.D{{Key: "sbt_idx", Value: sbtIdx}},
	}

	if len(offset) > 0 {
		index, err := strconv.ParseUint(offset, 10, 64)
		if err != nil {
			return nil, errors.Wrap(err, "invalid index of offset")
		}
		if !reverse {
			filterA = append(filterA, bson.D{
				{Key: "height", Value: bson.D{{Key: "$gt", Value: index}}},
			})
		} else {
			filterA = append(filterA, bson.D{
				{Key: "height", Value: bson.D{{Key: "$lt", Value: index}}},
			})
		}
	}

	return bson.D{
		{Key: "$and", Value: filterA},
	}, nil
}

func SBTsByOwner(
	st *cdigest.Database,
	contract, owner, offset string,
	reverse bool,
	limit int64,
	callback func(sbt types.SBT, st base.State) (bool, error),
) error {
	sortDir := 1
	cmpOp := "$gt"
	if reverse {
		sortDir = -1
		cmpOp = "$lt"
	}

	match := bson.D{
		{Key: "contract", Value: contract},
		{Key: "owner", Value: owner},
	}

	if offset != "" {
		offsetInt, err := strconv.ParseUint(offset, 10, 64)
		if err != nil {
			return common.ErrValueInvalid.Errorf("invalid offset value, %v: %v", offset, err)
		}
		match = append(match, bson.E{
			Key:   "sbt_idx",
			Value: bson.D{{Key: cmpOp, Value: offsetInt}},
		})
	}

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "sbt_idx", Value: sortDir},
			{Key: "height", Value: -1},
			{Key: "_id", Value: -1},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$sbt_idx"},
			{Key: "doc", Value: bson.D{{Key: "$first", Value: "$$ROOT"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "_id", Value: sortDir},
		}}},
		bson.D{{Key: "$replaceRoot", Value: bson.D{
			{Key: "newRoot", Value: "$doc"},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "sbt_idx", Value: sortDir},
		}}},
	}

	if limit > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$limit", Value: limit}})
	}

	return st.MongoClient().Aggregate(
		context.Background(),
		DefaultColNameSBT,
		pipeline,
		func(cursor *mongo.Cursor) (bool, error) {
			sta, err := cdigest.LoadState(cursor.Decode, st.Encoders())
			if err != nil {
				return false, err
			}
			sbt, err := state.StateSBTValue(sta)
			if err != nil {
				return false, err
			}
			return callback(*sbt, sta)
		},
	)
}
