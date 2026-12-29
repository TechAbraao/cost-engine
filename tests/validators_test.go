package tests

import (
	"testing"

	"github.com/TechAbraao/cost-engine/internal/validators"
)

func TestValidateCurrentResourceSettingsRejectsUnsupportedService(t *testing.T) {
	err := validators.ValidateCurrentResourceSettings("Glue", []byte(`{}`))
	if err == nil || err.Error() != `serviço não suportado: "Glue"` {
		t.Fatalf("erro = %v, esperado serviço não suportado", err)
	}
}
