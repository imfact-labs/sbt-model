package digest

import (
	cdigest "github.com/imfact-labs/currency-model/digest"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var sbtCollectionIndexModels = []mongo.IndexModel{
	{
		Keys: bson.D{
			bson.E{Key: "contract", Value: 1},
			bson.E{Key: "height", Value: -1}},
		Options: options.Index().
			SetName(cdigest.IndexPrefix + "sbt_collection_contract_height"),
	},
}

var sbtIndexModels = []mongo.IndexModel{
	{
		Keys: bson.D{
			bson.E{Key: "contract", Value: 1},
			bson.E{Key: "sbt_idx", Value: 1},
			bson.E{Key: "height", Value: -1},
			bson.E{Key: "istoken", Value: 1},
		},
		Options: options.Index().
			SetName(cdigest.IndexPrefix + "sbt_idx_contract_height_istoken"),
	},
	{
		Keys: bson.D{bson.E{Key: "facthash", Value: 1}},
		Options: options.Index().
			SetName(cdigest.IndexPrefix + "sbt_facthash"),
	},
}

var sbtFingerprintIndexModels = []mongo.IndexModel{
	{
		Keys: bson.D{
			bson.E{Key: "contract", Value: 1},
			bson.E{Key: "fingerprint", Value: 1},
			bson.E{Key: "height", Value: -1},
		},
		Options: options.Index().
			SetName(cdigest.IndexPrefix + "sbt_fingerprint_contract_fingerprint_height"),
	},
}

var DefaultIndexes = cdigest.DefaultIndexes

func init() {
	DefaultIndexes[DefaultColNameSBTCollection] = sbtCollectionIndexModels
	DefaultIndexes[DefaultColNameSBT] = sbtIndexModels
	DefaultIndexes[DefaultColNameMintProposal] = []mongo.IndexModel{{Keys: bson.D{{Key: "contract", Value: 1}, {Key: "mint_proposal_idx", Value: 1}, {Key: "height", Value: -1}}, Options: options.Index().SetName(cdigest.IndexPrefix + "mint_proposal_contract_idx_height")}}
	DefaultIndexes[DefaultColNameSBTFingerprint] = sbtFingerprintIndexModels
}
