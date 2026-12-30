package parts

import "github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"

// Section is the kind of table a value has to stand in.
type Section int

// The sections of a datasheet that must not be mixed up.
const (
	Anywhere  Section = iota
	Damage            // absolute maximum ratings
	Operating         // recommended operating conditions
	Drawing           // dimensions of the package
)

// Column is the one of the columns Min, Typ and Max a value has to stand in.
type Column string

// The columns; the empty one is any.
const (
	Min Column = "min"
	Typ Column = "typ"
	Max Column = "max"
)

// Quantity is something a record can say about a pin or a part. The list is closed,
// so that every check knows what a fact means.
type Quantity struct {
	Of      units.Dimension
	Section Section
	Column  Column
	Meaning string
}

// Quantities by the name facts use.
var Quantities = map[string]Quantity{
	"v_min":         {units.Volt, Operating, Min, "lowest recommended operating voltage"},
	"v_max":         {units.Volt, Operating, Max, "highest recommended operating voltage"},
	"v_abs_max":     {units.Volt, Damage, Max, "highest voltage before damage"},
	"v_abs_min":     {units.Volt, Damage, Min, "lowest voltage before damage"},
	"i_supply_max":  {units.Ampere, Anywhere, "", "highest current the part draws from this supply"},
	"i_supply_need": {units.Ampere, Anywhere, "", "current the supply must be able to deliver"},
	"i_out_max":     {units.Ampere, Anywhere, "", "highest continuous output current"},
	"v_out_nom":     {units.Volt, Anywhere, "", "nominal output voltage of a fixed regulator"},
	"v_out_min":     {units.Volt, Anywhere, Min, "lowest output voltage"},
	"v_out_max":     {units.Volt, Anywhere, Max, "highest output voltage"},
	"v_out_tol":     {units.Percent, Anywhere, "", "tolerance of the output voltage"},
	"v_dropout_max": {units.Volt, Anywhere, Max, "dropout voltage at full load"},
	"i_q":           {units.Ampere, Anywhere, "", "own consumption of a regulator"},
	"vih_min":       {units.Volt, Anywhere, "", "lowest input level read as high (V or xVDD)"},
	"vil_max":       {units.Volt, Anywhere, "", "highest input level read as low (V or xVDD)"},
	"voh_min":       {units.Volt, Anywhere, "", "lowest high output level (V or xVDD)"},
	"vol_max":       {units.Volt, Anywhere, "", "highest low output level (V or xVDD)"},
	"i_ol":          {units.Ampere, Anywhere, "", "sink current at vol_max"},
	"i_pin_abs_max": {units.Ampere, Damage, "", "highest current of a pin before damage"},
	"v_f_min":       {units.Volt, Anywhere, Min, "lowest forward voltage"},
	"v_f_typ":       {units.Volt, Anywhere, Typ, "typical forward voltage"},
	"v_f_max":       {units.Volt, Anywhere, Max, "highest forward voltage"},
	"i_f_max":       {units.Ampere, Anywhere, "", "highest continuous forward current"},
	"v_r_max":       {units.Volt, Anywhere, "", "highest reverse working voltage"},
	"i_contact_max": {units.Ampere, Anywhere, "", "current rating of a contact"},
	"theta_ja":      {units.PerWatt, Anywhere, "", "thermal resistance from junction to ambient"},
	"t_j_max":       {units.Celsius, Anywhere, "", "highest junction temperature"},
	"t_a_min":       {units.Celsius, Anywhere, "", "lowest ambient temperature"},
	"t_a_max":       {units.Celsius, Anywhere, "", "highest ambient temperature"},
	"f_i2c_max":     {units.Hertz, Anywhere, "", "highest I2C clock"},
	"c_pin":         {units.Farad, Anywhere, "", "capacitance of a pin"},
}
