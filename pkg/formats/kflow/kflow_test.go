package kflow

import (
	"testing"

	"github.com/kentik/ktranslate/pkg/eggs/logger"
	lt "github.com/kentik/ktranslate/pkg/eggs/logger/testing"
	"github.com/kentik/ktranslate/pkg/kt"

	"github.com/stretchr/testify/assert"
)

func TestSeriToJflow(t *testing.T) {
	serBuf := make([]byte, 0)
	assert := assert.New(t)
	l := lt.NewTestContextL(logger.NilContext, t).GetLogger().GetUnderlyingLogger()

	f, err := NewFormat(l, kt.CompressionNone)
	assert.Error(err)

	f, err = NewFormat(l, kt.CompressionGzip)
	assert.NoError(err)

	res, err := f.To(kt.InputTesting, serBuf)
	assert.NoError(err)
	assert.NotNil(res)
	assert.True(len(res.Body) > 0)

	out, err := f.From(res)
	assert.NoError(err)
	assert.Equal(len(kt.InputTesting), len(out))
	for i, _ := range out {
		assert.Equal(kt.InputTesting[i].Timestamp, out[i]["timestamp"])
		assert.Equal(kt.InputTesting[i].SrcAddr, out[i]["src_addr"])
		assert.Equal(kt.InputTesting[i].SrcGeo, out[i]["src_geo"])
		assert.Equal(kt.InputTesting[i].Protocol, out[i]["protocol"])
		for k, v := range kt.InputTesting[i].CustomStr {
			assert.Equal(v, out[i][k])
		}
	}
}

func TestCustomBigIntKeeps64Bits(t *testing.T) {
	serBuf := make([]byte, 0)
	assert := assert.New(t)
	l := lt.NewTestContextL(logger.NilContext, t).GetLogger().GetUnderlyingLogger()

	f, err := NewFormat(l, kt.CompressionGzip)
	assert.NoError(err)

	// Custom bigint values are 64-bit: a byte counter or a millisecond
	// timestamp above 2^32 must come back unchanged.
	flow := kt.NewJCHF()
	flow.CompanyId = 10
	flow.SrcAddr = "10.2.2.1"
	flow.DstAddr = "10.2.2.2"
	flow.Protocol = "TCP"
	flow.CustomBigInt = map[string]int64{
		"total_bytes": 5000000000,
		"last_seen":   1765400000000,
	}

	res, err := f.To([]*kt.JCHF{flow}, serBuf)
	assert.NoError(err)
	assert.NotNil(res)

	out, err := f.From(res)
	assert.NoError(err)
	assert.Equal(1, len(out))
	assert.Equal(uint64(5000000000), out[0]["total_bytes"])
	assert.Equal(uint64(1765400000000), out[0]["last_seen"])
}
