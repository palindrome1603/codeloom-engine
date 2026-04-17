package permission

// PermissionID represents a unique identifier for a permission request
type PermissionID string

// MakePermissionID creates a new permission ID
func MakePermissionID(id string) PermissionID {
	return PermissionID(id)
}

// TODO: Implement Ascending ID generation when we have the Identifier utility
// func AscendingPermissionID(id string) PermissionID {
//     return PermissionID(Identifier.Ascending("permission", id))
// }
