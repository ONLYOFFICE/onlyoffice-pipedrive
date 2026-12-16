/**
 *
 * (c) Copyright Ascensio System SIA 2026
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package request

import (
	"errors"
	"testing"
)

func TestDocSettingsValidate(t *testing.T) {
	tests := []struct {
		name     string
		settings DocSettings
		err      error
	}{
		{"empty header", DocSettings{CompanyID: 1, DocAddress: "https://docs.example.com", DocSecret: "secret"}, nil},
		{"no address", DocSettings{CompanyID: 1, DocSecret: "secret"}, ErrInvalidDocAddress},
		{"no secret", DocSettings{CompanyID: 1, DocAddress: "https://docs.example.com"}, ErrInvalidDocSecret},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.settings.Validate(); !errors.Is(err, tt.err) {
				t.Fatalf("expected %v, got %v", tt.err, err)
			}
		})
	}
}
