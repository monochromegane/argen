package gen

import "testing"

func TestPrimaryKeyField(t *testing.T) {
	id := field{Name: "Id", Type: "int64", Tag: `db:"users"`}
	upper := field{Name: "ID", Type: "int"}
	explicit := field{Name: "Key", Type: "int", Tag: `db:"pk"`}
	for _, tc := range []struct {
		fields []field
		want   field
	}{
		{[]field{id}, id},
		{[]field{upper}, upper},
		{[]field{id, upper}, upper},
		{[]field{id, explicit}, explicit},
	} {
		s := structType{Fields: tc.fields}
		name, column, typ := s.primaryKey()
		if name != tc.want.Name || column != tc.want.ColumnName() || typ != tc.want.Type {
			t.Errorf("primaryKey(%v) = %s, %s, %s, want %v", tc.fields, name, column, typ, tc.want)
		}
	}
}
