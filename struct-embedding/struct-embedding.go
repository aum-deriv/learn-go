package main

import "fmt"

type base struct {
	common_field string
	field_base   string
}

func (b base) PrintBaseField() {
	fmt.Println("Base field accessed using exclusive function of base struct:", b.field_base)
}

func (b base) PrintCommonBaseField() {
	fmt.Println("Base Common field base.common_field:", b.common_field)
}

func (b base) Print() {
	fmt.Println("Base field accessed using base.Print() function:", b.field_base)
}

type extended struct {
	base
	common_field   string
	field_extended string
}

func (e extended) PrintEmbeddedField() {
	fmt.Println("Extended field accessed using exclusive function of extended struct:", e.field_extended)
}

func (e extended) PrintCommonExtendedField() {
	fmt.Println("Extended Common field e.common_field:", e.common_field, "(overrides common_field of base)")
}

func (e extended) PrintBaseFieldFromExtendedDirectly() {
	fmt.Println("e.field_base:", e.field_base)
}

func (e extended) PrintBaseFieldFromExtendedExplicitly() {
	fmt.Println("e.base.field_base:", e.base.field_base)
}

func (e extended) Print() {
	fmt.Println("Extended field using extended.Print() function:", e.field_extended, "(overidding Print() method of base)")
}

func main() {
	e := extended{
		base: base{
			common_field: "base_common_val",
			field_base:   "base_val",
		},
		common_field:   "ext_common_val",
		field_extended: "ext_val",
	}
	e.base.PrintBaseField()
	e.PrintEmbeddedField()

	e.base.Print()
	e.Print()

	e.PrintBaseFieldFromExtendedDirectly()
	e.PrintBaseFieldFromExtendedExplicitly()

	e.base.PrintCommonBaseField()
	e.PrintCommonExtendedField()
}
