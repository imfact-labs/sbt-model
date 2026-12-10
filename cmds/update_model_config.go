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

type UpdateModelConfigCommand struct {
	BaseCommand
	ccmds.OperationFlags
	Sender   ccmds.AddressFlag    `arg:"" name:"sender" help:"sender address" required:"true"`
	Contract ccmds.AddressFlag    `arg:"" name:"contract" help:"contract address" required:"true"`
	Name     string               `arg:"" name:"name" help:"collection name" required:"true"`
	Currency ccmds.CurrencyIDFlag `arg:"" name:"currency" help:"currency id" required:"true"`
	URI      string               `name:"uri" help:"collection uri" optional:""`
	White    ccmds.AddressFlag    `name:"white" help:"whitelisted address" optional:""`
	sender   base.Address
	contract base.Address
	name     types.CollectionName
	uri      types.URI
	white    []base.Address
}

func (cmd *UpdateModelConfigCommand) Run(pctx context.Context) error {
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

func (cmd *UpdateModelConfigCommand) parseFlags() error {
	if err := cmd.OperationFlags.IsValid(nil); err != nil {
		return err
	}

	if a, err := cmd.Sender.Encode(cmd.Encoders.JSON()); err != nil {
		return errors.Wrapf(err, "invalid sender address format, %v", cmd.Sender)
	} else {
		cmd.sender = a
	}

	if cmd.White.String() != "" {
		if a, err := cmd.White.Encode(cmd.Encoders.JSON()); err != nil {
			return errors.Wrapf(err, "invalid whitelist address format, %v", cmd.White)
		} else {
			cmd.white = []base.Address{a}
		}
	}

	if a, err := cmd.Contract.Encode(cmd.Encoders.JSON()); err != nil {
		return errors.Wrapf(err, "invalid contract address format, %v", cmd.Contract)
	} else {
		cmd.contract = a
	}

	name := types.CollectionName(cmd.Name)
	if err := name.IsValid(nil); err != nil {
		return err
	} else {
		cmd.name = name
	}

	uri := types.URI(cmd.URI)
	if err := uri.IsValid(nil); err != nil {
		return err
	} else {
		cmd.uri = uri
	}

	return nil
}

func (cmd *UpdateModelConfigCommand) createOperation() (base.Operation, error) {
	e := util.StringError("failed to create update-model-config operation")

	fact := sbt.NewUpdateModelConfigFact(
		[]byte(cmd.Token),
		cmd.sender,
		cmd.contract,
		cmd.name,
		cmd.uri,
		cmd.white,
		cmd.Currency.CID,
	)

	op, err := sbt.NewUpdateModelConfig(fact)
	if err != nil {
		return nil, e.Wrap(err)
	}
	err = op.Sign(cmd.Privatekey, cmd.NetworkID.NetworkID())
	if err != nil {
		return nil, e.Wrap(err)
	}

	return op, nil
}
