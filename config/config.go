package config

type GlyphType string

const (
	GlyphTypeXbox   GlyphType = "xbox"
	GlyphTypePS4    GlyphType = "ps4"
	GlyphTypePS5    GlyphType = "ps5"
	GlyphTypeSwitch GlyphType = "switch"
	GlyphTypeStadia GlyphType = "stadia"
)

type Global struct {
	MixedInput bool `name:"mixed_input" default:"true" help:"Mouse input keeps the gamepad active"`

	Glyphs GlyphType `name:"glyphs" default:"" enum:",xbox,ps4,ps5,switch,stadia" help:"Controller button icons: xbox, ps4, ps5, switch, stadia; unset: autodetect"`
}
