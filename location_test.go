package cwa

import (
	"errors"
	"reflect"
	"testing"
)

func TestFindLocationByName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want Location
		err  error
	}{
		{
			name: "宜蘭縣",
			want: locations[0],
			err:  nil,
		},
		{
			name: "",
			want: Location{},
			err:  ErrLocationNotFound,
		},
		{
			name: "Not found",
			want: Location{},
			err:  ErrLocationNotFound,
		},
	}

	for _, tc := range tests {
		got, err := FindLocationByName(tc.name)
		if !errors.Is(err, tc.err) {
			t.Errorf("FindLocationByName(%q) error = %v, want %v", tc.name, err, tc.err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("FindLocationByName(%q) = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
