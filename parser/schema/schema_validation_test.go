package schema

import (
	"encoding/json"
	"testing"

	. "github.com/parvez3019/go-swagger3/openApi3Schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func marshalProperty(t *testing.T, schema *SchemaObject, name string) map[string]interface{} {
	t.Helper()
	prop, ok := schema.Properties.Get(name)
	require.True(t, ok, "missing property %q", name)

	b, err := json.Marshal(prop.(*SchemaObject))
	require.NoError(t, err)

	var out map[string]interface{}
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}

func TestZeroValueBoundsAndMultipleOf(t *testing.T) {
	pkgDir := t.TempDir()
	src := `package model

type Bounds struct {
	Price    float64  ` + "`json:\"price\" minimum:\"0\" maximum:\"0\" multipleOf:\"0.01\"`" + `
	Code     string   ` + "`json:\"code\" minLength:\"0\" maxLength:\"0\"`" + `
	Items    []string ` + "`json:\"items\" minItems:\"0\" maxItems:\"0\"`" + `
	Obj      any      ` + "`json:\"obj\" minProperties:\"0\" maxProperties:\"0\"`" + `
	Plain    int      ` + "`json:\"plain\"`" + `
	BadBound int      ` + "`json:\"bad_bound\" minimum:\"abc\" minLength:\"-1\" multipleOf:\"0\"`" + `
	NegMult  int      ` + "`json:\"neg_mult\" multipleOf:\"-5\"`" + `
}
`
	p := newPhase2TestParser(t, pkgDir, "model", src)
	schema, err := p.ParseSchemaObject(pkgDir, "model", "Bounds")
	require.NoError(t, err)

	price := marshalProperty(t, schema, "price")
	assert.Equal(t, float64(0), price["minimum"])
	assert.Equal(t, float64(0), price["maximum"])
	assert.Equal(t, 0.01, price["multipleOf"])

	code := marshalProperty(t, schema, "code")
	assert.Equal(t, float64(0), code["minLength"])
	assert.Equal(t, float64(0), code["maxLength"])

	items := marshalProperty(t, schema, "items")
	assert.Equal(t, float64(0), items["minItems"])
	assert.Equal(t, float64(0), items["maxItems"])

	obj := marshalProperty(t, schema, "obj")
	assert.Equal(t, float64(0), obj["minProperties"])
	assert.Equal(t, float64(0), obj["maxProperties"])

	// Unset bounds must remain omitted.
	plain := marshalProperty(t, schema, "plain")
	for _, k := range []string{"minimum", "maximum", "multipleOf", "minLength", "maxLength", "minItems", "maxItems", "minProperties", "maxProperties"} {
		_, exists := plain[k]
		assert.False(t, exists, "plain should omit %s", k)
	}

	// Invalid / non-positive multipleOf and malformed bounds must be omitted.
	bad := marshalProperty(t, schema, "bad_bound")
	assert.NotContains(t, bad, "minimum")
	assert.NotContains(t, bad, "minLength")
	assert.NotContains(t, bad, "multipleOf")

	negMult := marshalProperty(t, schema, "neg_mult")
	assert.NotContains(t, negMult, "multipleOf")
}

func TestAdditionalPropertiesTrueFalseAndOmitted(t *testing.T) {
	pkgDir := t.TempDir()
	src := `package model

type MetaContainer struct {
	Strict  any ` + "`json:\"strict\" additionalProperties:\"false\"`" + `
	Open    any ` + "`json:\"open\" additionalProperties:\"true\"`" + `
	Default any ` + "`json:\"default\"`" + `
}
`
	p := newPhase2TestParser(t, pkgDir, "model", src)
	schema, err := p.ParseSchemaObject(pkgDir, "model", "MetaContainer")
	require.NoError(t, err)

	strict := marshalProperty(t, schema, "strict")
	val, exists := strict["additionalProperties"]
	require.True(t, exists, "additionalProperties:false must be serialized")
	assert.Equal(t, false, val)

	open := marshalProperty(t, schema, "open")
	assert.Equal(t, true, open["additionalProperties"])

	def := marshalProperty(t, schema, "default")
	assert.NotContains(t, def, "additionalProperties")
}

func TestTypedEnumCoercion(t *testing.T) {
	pkgDir := t.TempDir()
	src := `package model

type Config struct {
	Priority int     ` + "`json:\"priority\" enum:\"1, 2, 3\"`" + `
	Rate     float64 ` + "`json:\"rate\" enum:\"0.5,1.5,2\"`" + `
	Enabled  bool    ` + "`json:\"enabled\" enum:\"true,false\"`" + `
	Mode     string  ` + "`json:\"mode\" enum:\"fast,slow\"`" + `
	Mixed    int     ` + "`json:\"mixed\" enum:\"1,auto\"`" + `
}
`
	p := newPhase2TestParser(t, pkgDir, "model", src)
	schema, err := p.ParseSchemaObject(pkgDir, "model", "Config")
	require.NoError(t, err)

	priority := marshalProperty(t, schema, "priority")
	assert.Equal(t, []interface{}{float64(1), float64(2), float64(3)}, priority["enum"])

	rate := marshalProperty(t, schema, "rate")
	assert.Equal(t, []interface{}{0.5, 1.5, float64(2)}, rate["enum"])

	enabled := marshalProperty(t, schema, "enabled")
	assert.Equal(t, []interface{}{true, false}, enabled["enum"])

	mode := marshalProperty(t, schema, "mode")
	assert.Equal(t, []interface{}{"fast", "slow"}, mode["enum"])

	mixed := marshalProperty(t, schema, "mixed")
	assert.Equal(t, []interface{}{float64(1), "auto"}, mixed["enum"])
}

func TestGoAnyTypeSupport(t *testing.T) {
	pkgDir := t.TempDir()
	src := `package model

type Any struct {
	Kind string ` + "`json:\"kind\"`" + `
}

type Holder struct {
	Raw      any            ` + "`json:\"raw\"`" + `
	Nullable *any           ` + "`json:\"nullable\"`" + `
	List     []any          ` + "`json:\"list\"`" + `
	Dict     map[string]any ` + "`json:\"dict\"`" + `
	Custom   Any            ` + "`json:\"custom\"`" + `
}
`
	p := newPhase2TestParser(t, pkgDir, "model", src)
	schema, err := p.ParseSchemaObject(pkgDir, "model", "Holder")
	require.NoError(t, err)

	raw := marshalProperty(t, schema, "raw")
	assert.Equal(t, "object", raw["type"])
	assert.NotContains(t, raw, "$ref")

	nullable := marshalProperty(t, schema, "nullable")
	assert.Equal(t, "object", nullable["type"])
	assert.Equal(t, true, nullable["nullable"])

	list := marshalProperty(t, schema, "list")
	assert.Equal(t, "array", list["type"])
	assert.Equal(t, map[string]interface{}{"type": "object"}, list["items"])

	dict := marshalProperty(t, schema, "dict")
	assert.Equal(t, "object", dict["type"])
	assert.Equal(t, map[string]interface{}{"type": "object"}, dict["additionalProperties"])

	// Custom struct named Any (capitalized) must still resolve as a $ref, not interface{}.
	custom := marshalProperty(t, schema, "custom")
	assert.Equal(t, "#/components/schemas/Any", custom["$ref"])
}
