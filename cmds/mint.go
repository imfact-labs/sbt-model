package cmds

import (
	"context"

	ccmds "github.com/imfact-labs/currency-model/app/cmds"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/operation/sbt"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

type MintCommand struct {
	BaseCommand
	ccmds.OperationFlags
	Sender   ccmds.AddressFlag    `arg:"" name:"sender" help:"sender address" required:"true"`
	Contract ccmds.AddressFlag    `arg:"" name:"contract" help:"contract address" required:"true"`
	Receiver ccmds.AddressFlag    `arg:"" name:"receiver" help:"receiver address" required:"true"`
	Hash     string               `arg:"" name:"hash" help:"sbt hash" required:"true"`
	Uri      string               `arg:"" name:"uri" help:"sbt uri" required:"true"`
	BurnAuth string               `arg:"" name:"burn-auth" enum:"IssuerOnly,OwnerOnly,Both,Neither" help:"sbt burn auth (${enum})" required:"true"`
	Currency ccmds.CurrencyIDFlag `arg:"" name:"currency" help:"currency id" required:"true"`
	sender   base.Address
	contract base.Address
	receiver base.Address
	hash     types.SBTHash
	uri      types.URI
	burnAuth types.BurnAuth
}

func (cmd *MintCommand) Run(pctx context.Context) error { // nolint:dupl
	if _, err := cmd.prepare(pctx); err != nil {
		return err
	}

	if err := cmd.parseFlags(); err != nil {
		return err
	}

	op, err := cmd.createOperation()
	if err != nil {
		return err
	}

	ccmds.PrettyPrint(cmd.Out, op)

	return nil
}

func (cmd *MintCommand) parseFlags() error {
	if err := cmd.OperationFlags.IsValid(nil); err != nil {
		return err
	}

	a, err := cmd.Sender.Encode(cmd.Encoders.JSON())
	if err != nil {
		return errors.Wrapf(err, "invalid sender address format, %v", cmd.Sender)
	} else {
		cmd.sender = a
	}

	a, err = cmd.Contract.Encode(cmd.Encoders.JSON())
	if err != nil {
		return errors.Wrapf(err, "invalid contract address format, %v", cmd.Contract)
	} else {
		cmd.contract = a
	}

	a, err = cmd.Receiver.Encode(cmd.Encoders.JSON())
	if err != nil {
		return errors.Wrapf(err, "invalid receiver address format, %v", cmd.Receiver)
	} else {
		cmd.receiver = a
	}

	hash := types.SBTHash(cmd.Hash)
	if err := hash.IsValid(nil); err != nil {
		return err
	} else {
		cmd.hash = hash
	}

	uri := types.URI(cmd.Uri)
	if err := uri.IsValid(nil); err != nil {
		return err
	} else {
		cmd.uri = uri
	}

	switch cmd.BurnAuth {
	case "IssuerOnly":
		cmd.burnAuth = types.IssuerOnly
	case "OwnerOnly":
		cmd.burnAuth = types.OwnerOnly
	case "Both":
		cmd.burnAuth = types.Both
	case "Neither":
		cmd.burnAuth = types.Neither
	default:
		return errors.Errorf("invalid burn auth, %v", cmd.BurnAuth)
	}

	return nil

}

func (cmd *MintCommand) createOperation() (base.Operation, error) { // nolint:dupl
	e := util.StringError("failed to create mint operation")

	item := sbt.NewMintItem(cmd.contract, cmd.receiver, cmd.hash, cmd.uri, cmd.burnAuth)
	fact := sbt.NewMintFact([]byte(cmd.Token), cmd.sender, []sbt.MintItem{item}, cmd.Currency.CID)

	op, err := sbt.NewMint(fact)
	if err != nil {
		return nil, e.Wrap(err)
	}
	err = op.Sign(cmd.Privatekey, cmd.NetworkID.NetworkID())
	if err != nil {
		return nil, e.Wrap(err)
	}

	return op, nil
}
