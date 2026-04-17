package collab

import (
	"fmt"
)

// OperationType represents the type of operation
type OperationType int

const (
	OpRetain OperationType = iota
	OpInsert
	OpDelete
)

// Operation represents a single OT operation
type Operation struct {
	Type   OperationType
	Text   string // For Insert operations
	Length int    // For Retain and Delete operations
}

// Transform transforms two concurrent operations
func Transform(op1, op2 Operation) (Operation, Operation) {
	// Operational Transformation algorithm
	// Transform op1 against op2, and op2 against op1
	
	if op1.Type == OpRetain && op2.Type == OpRetain {
		// Both retain - no conflict
		minLen := min(op1.Length, op2.Length)
		return Operation{Type: OpRetain, Length: minLen},
		       Operation{Type: OpRetain, Length: minLen}
	}

	if op1.Type == OpInsert && op2.Type == OpInsert {
		// Both insert at same position - op1 goes first
		return op1, Operation{Type: OpRetain, Length: len(op1.Text)}
	}

	if op1.Type == OpInsert && op2.Type == OpDelete {
		// op1 inserts, op2 deletes - insert wins
		return op1, Operation{Type: OpRetain, Length: len(op1.Text)}
	}

	if op1.Type == OpDelete && op2.Type == OpInsert {
		// op1 deletes, op2 inserts - insert wins
		return Operation{Type: OpRetain, Length: len(op2.Text)}, op2
	}

	if op1.Type == OpDelete && op2.Type == OpDelete {
		// Both delete - delete same content once
		minLen := min(op1.Length, op2.Length)
		return Operation{Type: OpDelete, Length: 0},
		       Operation{Type: OpDelete, Length: minLen}
	}

	return op1, op2
}

// Apply applies an operation to a document
func Apply(doc string, op Operation) (string, error) {
	switch op.Type {
	case OpRetain:
		if op.Length > len(doc) {
			return "", fmt.Errorf("retain length exceeds document length")
		}
		return doc, nil
		
	case OpInsert:
		return op.Text + doc, nil
		
	case OpDelete:
		if op.Length > len(doc) {
			return "", fmt.Errorf("delete length exceeds document length")
		}
		return doc[op.Length:], nil
		
	default:
		return "", fmt.Errorf("unknown operation type")
	}
}

// Compose composes two sequential operations
func Compose(op1, op2 Operation) Operation {
	if op1.Type == OpRetain && op2.Type == OpRetain {
		return Operation{Type: OpRetain, Length: op1.Length + op2.Length}
	}
	
	if op1.Type == OpInsert && op2.Type == OpInsert {
		return Operation{Type: OpInsert, Text: op1.Text + op2.Text}
	}
	
	if op1.Type == OpDelete && op2.Type == OpDelete {
		return Operation{Type: OpDelete, Length: op1.Length + op2.Length}
	}
	
	// Can't compose different types
	return op1
}

// Invert inverts an operation
func Invert(op Operation, doc string) Operation {
	switch op.Type {
	case OpRetain:
		return op
		
	case OpInsert:
		return Operation{Type: OpDelete, Length: len(op.Text)}
		
	case OpDelete:
		if op.Length <= len(doc) {
			return Operation{Type: OpInsert, Text: doc[:op.Length]}
		}
		return Operation{Type: OpInsert, Text: doc}
		
	default:
		return op
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
