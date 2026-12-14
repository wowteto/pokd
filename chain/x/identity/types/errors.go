package types

import errorsmod "cosmossdk.io/errors"

// Module errors for identity.
var (
	ErrUnauthorized      = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound          = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate         = errorsmod.Register(ModuleName, 3, "duplicate did")
	ErrInvalidDefinition = errorsmod.Register(ModuleName, 4, "invalid definition")
)
