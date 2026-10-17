package db

import "database/sql"

// FloatPtr macht aus einer nullbaren REAL-Spalte einen JSON-tauglichen Zeiger
// (nil → null bzw. mit omitempty weggelassen).
func FloatPtr(n sql.NullFloat64) *float64 {
	if !n.Valid {
		return nil
	}
	v := n.Float64
	return &v
}
