package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrUnauthorized      = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound          = errorsmod.Register(ModuleName, 2, "validator not found")
	ErrDuplicate         = errorsmod.Register(ModuleName, 3, "duplicate validator")
	ErrInvalidValidator  = errorsmod.Register(ModuleName, 4, "invalid validator")
	ErrInvalidParams     = errorsmod.Register(ModuleName, 5, "invalid params")
	ErrValidatorSetEmpty = errorsmod.Register(ModuleName, 6, "validator set must not be empty")
	ErrInvalidEvidence   = errorsmod.Register(ModuleName, 7, "invalid equivocation evidence")
)
