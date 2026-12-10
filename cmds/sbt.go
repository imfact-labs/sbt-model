package cmds

type SBTCommand struct {
	RegisterModel     RegisterModelCommand     `cmd:"" name:"register-model" help:"register new sbt service"`
	UpdateModelConfig UpdateModelConfigCommand `cmd:"" name:"update-model-config" help:"update model config"`
	Mint              MintCommand              `cmd:"" name:"mint" help:"mint new sbt to collection"`
	ProposeMint       ProposeMintCommand       `cmd:"" name:"propose-mint" help:"propose an SBT issuance requiring receiver consent"`
	AcceptIssuance    AcceptIssuanceCommand    `cmd:"" name:"accept-issuance" help:"accept sbt issuance"`
	BurnSBT           BurnSBTCommand           `cmd:"" name:"burn-sbt" help:"burn an SBT"`
}
