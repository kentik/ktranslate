package nrm

import (
	"testing"

	"github.com/kentik/ktranslate/pkg/eggs/logger"
	lt "github.com/kentik/ktranslate/pkg/eggs/logger/testing"
	"github.com/kentik/ktranslate/pkg/kt"
	"github.com/kentik/ktranslate/pkg/rollup"

	"github.com/stretchr/testify/assert"
)

func TestRollupSummaryMinMax(t *testing.T) {
	assert := assert.New(t)
	l := lt.NewTestContextL(logger.NilContext, t).GetLogger().GetUnderlyingLogger()

	f, err := NewFormat(l, kt.CompressionNone)
	assert.NoError(err)

	rolls := []rollup.Rollup{
		{Name: "sum_bytes_in", Metric: 300, Count: 3, Min: 10, Max: 200, Provider: kt.ProviderRouter},
	}
	res, err := f.Rollup(rolls)
	assert.NoError(err)
	assert.NotNil(res)

	var sets []struct {
		Metrics []struct {
			Name  string            `json:"name"`
			Type  string            `json:"type"`
			Value map[string]uint64 `json:"value"`
		} `json:"metrics"`
	}
	assert.NoError(json.Unmarshal(res.Body, &sets))
	assert.Equal(1, len(sets))
	assert.Equal(1, len(sets[0].Metrics))

	m := sets[0].Metrics[0]
	assert.Equal("kentik.rollup.sum_bytes_in", m.Name)
	assert.Equal(NR_SUMMARY_TYPE, m.Type)
	assert.Equal(map[string]uint64{"count": 3, "sum": 300, "min": 10, "max": 200}, m.Value)
}
