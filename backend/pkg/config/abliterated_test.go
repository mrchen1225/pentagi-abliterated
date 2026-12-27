package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAbliteratedEditionKeyConfiguresCustomProvider(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("ABLITERATED_API_KEY", "sk-abliterated-test")

	cfg, err := NewConfig()
	require.NoError(t, err)

	assert.Equal(t, "https://api.abliteratedai.io/v1", cfg.LLMServerURL)
	assert.Equal(t, "sk-abliterated-test", cfg.LLMServerKey)
	assert.Equal(t, "deepseek-v4.1-flash-abliterated", cfg.LLMServerModel)
	assert.Empty(t, cfg.LLMServerProvider, "plain OpenAI-compatible endpoint uses bare model ids")
	assert.Empty(t, cfg.LLMServerAPIType, "must stay a plain endpoint, not Azure")
}

func TestAbliteratedEditionHonorsModelAndEndpointOverrides(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("ABLITERATED_API_KEY", "sk-abliterated-test")
	t.Setenv("ABLITERATED_MODEL", "glm-5.4-abliterated")
	t.Setenv("ABLITERATED_SERVER_URL", "https://gateway.example/v1")

	cfg, err := NewConfig()
	require.NoError(t, err)

	assert.Equal(t, "https://gateway.example/v1", cfg.LLMServerURL)
	assert.Equal(t, "glm-5.4-abliterated", cfg.LLMServerModel)
	assert.Equal(t, "sk-abliterated-test", cfg.LLMServerKey)
}

func TestExplicitCustomProviderWinsOverAbliteratedEdition(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("ABLITERATED_API_KEY", "sk-abliterated-test")
	t.Setenv("LLM_SERVER_URL", "https://custom.example/v1")
	t.Setenv("LLM_SERVER_KEY", "sk-custom")
	t.Setenv("LLM_SERVER_MODEL", "custom-model")

	cfg, err := NewConfig()
	require.NoError(t, err)

	assert.Equal(t, "https://custom.example/v1", cfg.LLMServerURL)
	assert.Equal(t, "sk-custom", cfg.LLMServerKey)
	assert.Equal(t, "custom-model", cfg.LLMServerModel)
}

func TestEmptyAbliteratedKeyLeavesUpstreamUntouched(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())

	cfg, err := NewConfig()
	require.NoError(t, err)

	assert.Empty(t, cfg.LLMServerURL)
	assert.Empty(t, cfg.LLMServerKey)
	assert.Empty(t, cfg.LLMServerModel)
}
