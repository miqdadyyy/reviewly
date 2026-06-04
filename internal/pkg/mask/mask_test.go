package mask

import "testing"

func TestApply(t *testing.T) {
	type sample struct {
		Name   string `mask:"start=4"`
		APIKey string `mask:"end=4"`
		Email  string `mask:"end=8"`
		Plain  string
	}

	tests := []struct {
		name string
		in   sample
		want sample
	}{
		{
			name: "start keeps prefix, end keeps suffix, plain untouched",
			in:   sample{Name: "testname", APIKey: "sk-secret1234", Email: "john@abc.com", Plain: "visible"},
			want: sample{Name: "test******", APIKey: "******1234", Email: "******@abc.com", Plain: "visible"},
		},
		{
			name: "short values are fully masked",
			in:   sample{Name: "ab", APIKey: "xy", Email: "a@b", Plain: "p"},
			want: sample{Name: "******", APIKey: "******", Email: "******", Plain: "p"},
		},
		{
			name: "empty values stay empty",
			in:   sample{},
			want: sample{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Apply(tt.in)
			if got.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", got.Name, tt.want.Name)
			}
			if got.APIKey != tt.want.APIKey {
				t.Errorf("APIKey = %q, want %q", got.APIKey, tt.want.APIKey)
			}
			if got.Email != tt.want.Email {
				t.Errorf("Email = %q, want %q", got.Email, tt.want.Email)
			}
			if got.Plain != tt.want.Plain {
				t.Errorf("Plain = %q, want %q", got.Plain, tt.want.Plain)
			}
		})
	}
}

func TestApplyNestedStruct(t *testing.T) {
	type inner struct {
		Token string `mask:"end=2"`
	}
	type outer struct {
		Inner    inner
		InnerPtr *inner
	}

	got := Apply(outer{
		Inner:    inner{Token: "abcdef"},
		InnerPtr: &inner{Token: "uvwxyz"},
	})

	if got.Inner.Token != "******ef" {
		t.Errorf("Inner.Token = %q, want %q", got.Inner.Token, "******ef")
	}
	if got.InnerPtr.Token != "******yz" {
		t.Errorf("InnerPtr.Token = %q, want %q", got.InnerPtr.Token, "******yz")
	}
}

func TestApplyNilPointerIsSafe(t *testing.T) {
	type inner struct {
		Token string `mask:"end=2"`
	}
	type outer struct {
		InnerPtr *inner
	}

	got := Apply(outer{})
	if got.InnerPtr != nil {
		t.Errorf("expected nil pointer to remain nil")
	}
}
