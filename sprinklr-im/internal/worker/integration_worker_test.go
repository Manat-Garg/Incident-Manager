package worker

import (
	"testing"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
)

func TestIncidentHasBridgeURL(t *testing.T) {
	cases := []struct {
		name    string
		bridges []models.Bridge
		want    bool
	}{
		{"no bridges", nil, false},
		{"bridge with empty URL", []models.Bridge{{ID: uuid.New(), URL: ""}}, false},
		{"bridge with URL", []models.Bridge{{ID: uuid.New(), URL: "https://teams.microsoft.com/x"}}, true},
		{
			"first empty, second populated",
			[]models.Bridge{{ID: uuid.New(), URL: ""}, {ID: uuid.New(), URL: "https://teams.microsoft.com/y"}},
			true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			incident := &models.Incident{ID: uuid.New(), Bridges: tc.bridges}
			if got := incidentHasBridgeURL(incident); got != tc.want {
				t.Errorf("incidentHasBridgeURL = %v, want %v", got, tc.want)
			}
		})
	}
}
