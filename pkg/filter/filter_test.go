package filter

import (
	"testing"

	"github.com/kentik/ktranslate/pkg/eggs/logger"
	lt "github.com/kentik/ktranslate/pkg/eggs/logger/testing"
	"github.com/kentik/ktranslate/pkg/kt"

	"github.com/stretchr/testify/assert"
)

func TestFilter(t *testing.T) {
	l := lt.NewTestContextL(logger.NilContext, t).GetLogger().GetUnderlyingLogger()
	assert := assert.New(t)
	// filters are type,dimension,operator,value
	filters := []string{
		"string,src_addr,==,10.2.2.1",
		"int,custom_bigint.fooII,==,12",
		"addr,src_addr,%,10.2.2.0/24",
		"addr,src_addr,%,10.2.3.0/24",
		"int,custom_bigint.foo,!=,13",
		"string,src_addr,%,10.2",
		"int,fooII,==,12",
		"string,foo,==,bar",
		"string,fooAAAA,==,",
		"foo,==,bar",
		"string,custom_str.foo,=~,",
		"string,custom_str.fooAA,!~,",
		"string,foo,=~,",
		"fooII,==,12",
		"src_addr,==,10.2.2.0/24",
		"foo,==,no or fooII,==,12",
		"foo,==,bar and fooII,==,12",
		"foo,==,no OR fooII,==,12",
		"foo,==,bar AND fooII,==,12",
	}
	fs, err := GetFilters(l, filters)
	assert.NoError(err)
	assert.Equal(len(filters)+2, len(fs)) // There's an extra and in here.

	results := []bool{true, true, true, false, true, true, true, true, false, true, true, true, true, true, true, true, true, true, true, true, true}
	for i, fs := range fs {
		assert.Equal(results[i], fs.Filter(kt.InputTesting[0]), "%d", i)
	}
}

func TestFilterMultipleBooleanClauses(t *testing.T) {
	l := lt.NewTestContextL(logger.NilContext, t).GetLogger().GetUnderlyingLogger()

	filters := []string{
		"foo,==,no OR custom_str.foo,==,nope OR fooII,==,12",
		"foo,==,bar AND fooII,==,12 AND addr,src_addr,%,10.2.2.0/24",
		"string, foo, ==, bar, my_filter",
	}

	fs, err := GetFilters(l, filters)
	if !assert.NoError(t, err) {
		return
	}
	if !assert.Len(t, fs, 5) {
		return
	}

	assert.True(t, fs[0].Filter(kt.InputTesting[0]))
	assert.True(t, fs[1].Filter(kt.InputTesting[0]))
	assert.True(t, fs[2].Filter(kt.InputTesting[0]))
	assert.True(t, fs[3].Filter(kt.InputTesting[0]))
	assert.True(t, fs[4].Filter(kt.InputTesting[0]))
	assert.Equal(t, "my_filter", fs[4].GetName())
}
