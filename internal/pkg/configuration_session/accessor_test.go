package configuration_session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_generateKey(t *testing.T) {
	type args struct {
		lengthString int
	}
	tests := []struct {
		name        string
		args        args
		shouldPanic bool
	}{
		{
			name: "Normal",
			args: args{
				lengthString: 10,
			},
		},
		{
			name: "odd number - should panic",
			args: args{
				lengthString: 11,
			},
			shouldPanic: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldPanic {
				assert.Panics(t, func() {
					generateKey(tt.args.lengthString)
				})
			} else {
				got := generateKey(tt.args.lengthString)
				assert.Len(t, got, tt.args.lengthString)
			}
		})
	}
}
