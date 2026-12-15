package otel

import (
	"bytes"
	stdjson "encoding/json"
	"math"
	"testing"

	"github.com/kentik/ktranslate/pkg/kt"

	"github.com/stretchr/testify/assert"
)

func newTrap() *kt.JCHF {
	j := kt.NewJCHF()
	j.EventType = kt.KENTIK_EVENT_SNMP_TRAP
	j.DeviceName = "dev1"
	j.SrcAddr = "192.0.2.1"
	j.CustomStr = map[string]string{"TrapName": "linkDown", "TrapOID": ".1.3.6.1.6.3.1.1.5.3"}
	j.CustomInt = map[string]int32{}
	j.CustomBigInt = map[string]int64{}
	return j
}

// legacy is what the event branch produced before values were preserved.
func legacy(j *kt.JCHF) map[string]interface{} {
	flat := j.Flatten()
	strip(flat)
	return flat
}

func TestEventAttrsKeepsExplicitZeros(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomBigInt["ifOperStatus"] = 0
	j.CustomInt["small"] = 0

	out := eventAttrs(j)
	v, ok := out["ifOperStatus"]
	assert.True(ok)
	assert.Equal(int64(0), v)
	v, ok = out["small"]
	assert.True(ok)
	assert.Equal(int32(0), v)
}

func TestEventAttrsAbsentStaysAbsent(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomBigInt["supplied"] = 0

	out := eventAttrs(j)
	_, ok := out["supplied"]
	assert.True(ok)
	_, ok = out["notSupplied"]
	assert.False(ok)
}

func TestEventAttrsNonzeroUnchanged(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomBigInt["big"] = 42
	j.CustomInt["small"] = -7

	out := eventAttrs(j)
	assert.Equal(int64(42), out["big"])
	assert.Equal(int32(-7), out["small"])
}

func TestEventAttrsStripsDefaultFlowFields(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomBigInt["supplied"] = 0

	out := eventAttrs(j)
	for _, k := range []string{"in_bytes", "out_bytes", "in_pkts", "dst_as", "src_as", "l4_dst_port", "vlan_in", "sample_rate", "device_id", "company_id", "dst_geo"} {
		_, ok := out[k]
		assert.False(ok, k)
	}
	assert.Equal("dev1", out["device_name"])
	assert.Equal("192.0.2.1", out["src_addr"])
	assert.Equal(kt.InstProvider, out["instrumentation.provider"])
	assert.Equal(InstNameSnmpTrapEvent, out["instrumentation.name"])
	assert.Equal(kt.CollectorName, out["collector.name"])
}

// Without an explicit zero the output is exactly what it was before.
func TestEventAttrsMatchesLegacyWithoutExplicitZeros(t *testing.T) {
	build := func() *kt.JCHF {
		j := newTrap()
		j.CustomBigInt["n"] = 9
		j.CustomInt["m"] = 3
		j.CustomStr["empty"] = ""
		j.CustomStr["dash"] = "-"
		j.CustomStr["dashes"] = "--"
		j.InBytes = 5
		return j
	}
	assert.Equal(t, legacy(build()), eventAttrs(build()))
}

func TestEventAttrsCollisionPrecedence(t *testing.T) {
	assert := assert.New(t)

	// Flatten lets a custom key replace a default flow field of the same name.
	j := newTrap()
	j.InBytes = 7
	j.CustomBigInt["in_bytes"] = 0
	out := eventAttrs(j)
	assert.Equal(int64(0), out["in_bytes"])

	j = newTrap()
	j.CustomBigInt["in_bytes"] = 5
	out = eventAttrs(j)
	assert.Equal(int64(5), out["in_bytes"])

	// A default flow field is still stripped when the trap did not supply the key.
	j = newTrap()
	j.CustomBigInt["other"] = 0
	out = eventAttrs(j)
	_, ok := out["in_bytes"]
	assert.False(ok)

	// Flatten does not order custom maps against each other. Whichever value
	// it picks, the correction must neither add a key nor change the winner.
	for i := 0; i < 50; i++ {
		j = newTrap()
		j.CustomStr["dup"] = "text"
		j.CustomBigInt["dup"] = 0
		out = eventAttrs(j)
		v, ok := out["dup"]
		assert.True(ok)
		assert.Contains([]interface{}{"text", int64(0)}, v)

		j = newTrap()
		j.CustomStr["dup"] = ""
		j.CustomBigInt["dup"] = 0
		out = eventAttrs(j)
		if v, ok := out["dup"]; ok {
			assert.Equal(int64(0), v)
		}
	}
}

func TestEventAttrsSnmpV1Metadata(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomStr["GenericTrap"] = "enterpriseSpecific (6)"
	j.CustomStr["Enterprise"] = ".1.3.6.1.4.1.99"
	j.CustomInt["SpecificTrap"] = 0
	j.CustomBigInt["Timestamp"] = 0

	out := eventAttrs(j)
	assert.Equal(int32(0), out["SpecificTrap"])
	assert.Equal(int64(0), out["Timestamp"])
	assert.Equal("enterpriseSpecific (6)", out["GenericTrap"])
	assert.Equal(".1.3.6.1.4.1.99", out["Enterprise"])

	j = newTrap()
	j.CustomInt["SpecificTrap"] = 12
	j.CustomBigInt["Timestamp"] = 345
	out = eventAttrs(j)
	assert.Equal(int32(12), out["SpecificTrap"])
	assert.Equal(int64(345), out["Timestamp"])
}

func TestEventAttrsStringsStillStripped(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomStr["empty"] = ""
	j.CustomStr["dash"] = "-"
	j.CustomStr["dashes"] = "--"
	j.CustomStr["kept"] = "x"

	out := eventAttrs(j)
	for _, k := range []string{"empty", "dash", "dashes"} {
		_, ok := out[k]
		assert.False(ok, k)
	}
	assert.Equal("x", out["kept"])
}

func TestEventAttrsUnrelatedEventsUnchanged(t *testing.T) {
	assert := assert.New(t)

	// Other external events keep the previous behavior.
	build := func(et string) *kt.JCHF {
		j := newTrap()
		j.EventType = et
		j.CustomBigInt["zero"] = 0
		j.CustomInt["zeroSmall"] = 0
		j.CustomBigInt["nonzero"] = 3
		return j
	}
	out := eventAttrs(build(kt.KENTIK_EVENT_EXT))
	_, ok := out["zero"]
	assert.False(ok)
	_, ok = out["zeroSmall"]
	assert.False(ok)
	assert.Equal(int64(3), out["nonzero"])
	assert.Equal(legacy(build(kt.KENTIK_EVENT_EXT)), out)

	// strip, used by the log and flow path, is unchanged.
	flat := build(kt.KENTIK_EVENT_TYPE).Flatten()
	strip(flat)
	_, ok = flat["zero"]
	assert.False(ok)
	assert.Equal(int64(3), flat["nonzero"])
}

func TestEventAttrsDoesNotChangeTheEvent(t *testing.T) {
	j := newTrap()
	j.CustomBigInt["zero"] = 0
	j.CustomInt["zeroSmall"] = 0
	eventAttrs(j)
	assert.Equal(t, map[string]int64{"zero": 0}, j.CustomBigInt)
	assert.Equal(t, map[string]int32{"zeroSmall": 0}, j.CustomInt)
}

func TestEventAttrsJSONIntegers(t *testing.T) {
	assert := assert.New(t)
	j := newTrap()
	j.CustomBigInt["zero"] = 0
	j.CustomBigInt["above53"] = 9007199254740993 // 2^53 + 1, not a float64
	j.CustomBigInt["max"] = math.MaxInt64
	j.CustomBigInt["min"] = math.MinInt64

	// json is the package encoder (jsoniter), the one the exporter uses.
	b, err := json.Marshal(eventAttrs(j))
	assert.NoError(err)

	dec := stdjson.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	got := map[string]interface{}{}
	assert.NoError(dec.Decode(&got))
	assert.Equal(stdjson.Number("0"), got["zero"])
	assert.Equal(stdjson.Number("9007199254740993"), got["above53"])
	assert.Equal(stdjson.Number("9223372036854775807"), got["max"])
	assert.Equal(stdjson.Number("-9223372036854775808"), got["min"])
}

// The branch the exporter calls: the log channel gets the preserved zero and
// still omits the default flow fields.
func TestToOtelMetricTrapEvent(t *testing.T) {
	assert := assert.New(t)
	f := &OtelFormat{logTee: make(chan string, 2)}

	j := newTrap()
	j.CustomBigInt["statusCode"] = 0
	j.CustomBigInt["nonzero"] = 3
	assert.Nil(f.toOtelMetric(j))

	got := map[string]interface{}{}
	assert.NoError(stdjson.Unmarshal([]byte(<-f.logTee), &got))
	assert.Equal(float64(0), got["statusCode"])
	assert.Equal(float64(3), got["nonzero"])
	assert.Equal("linkDown", got["TrapName"])
	_, ok := got["in_bytes"]
	assert.False(ok)

	e := newTrap()
	e.EventType = kt.KENTIK_EVENT_EXT
	e.CustomBigInt["zero"] = 0
	assert.Nil(f.toOtelMetric(e))
	got = map[string]interface{}{}
	assert.NoError(stdjson.Unmarshal([]byte(<-f.logTee), &got))
	_, ok = got["zero"]
	assert.False(ok)
}
