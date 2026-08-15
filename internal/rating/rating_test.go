package rating

import "testing"

func TestParseRating(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{"valid_1", "1", 1, false},
		{"valid_2", "2", 2, false},
		{"valid_3", "3", 3, false},
		{"valid_4", "4", 4, false},
		{"valid_5", "5", 5, false},
		{"invalid_6", "6", 0, true},
		{"invalid_7", "7", 0, true},
		{"invalid_8", "8", 0, true},
		{"invalid_9", "9", 0, true},
		{"invalid_x", "x", 0, true},
		{"invalid_empty", "", 0, true},
		{"invalid_multiple_digits", "12", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRating(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if got.value != tt.want {
					t.Errorf("expected %d, got %d", tt.want, got.value)
				}
			}
		})
	}
}
