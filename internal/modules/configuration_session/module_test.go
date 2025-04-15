package configuration_session

import (
	"testing"

	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"github.com/stretchr/testify/assert"
)

func Test_buildSessionLink(t *testing.T) {
	type args struct {
		sessionKey string
	}
	tests := []struct {
		name string
		args args
		want string
		env  map[string]string
	}{
		{
			name: "normal",
			args: args{
				sessionKey: "abcdef",
			},
			want: "http://localhost:5173?session_key=abcdef",
			env: map[string]string{
				"CONFIGURATOR_URL": "http://localhost:5173",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			got := util.BuildSessionLink(tt.args.sessionKey)
			assert.Equal(t, tt.want, got)
		})
	}
}
