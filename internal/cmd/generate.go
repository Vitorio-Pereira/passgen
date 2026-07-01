package cmd

import (
	"fmt"

	"github.com/Vitorio-Pereira/passgen/internal/generator"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generater a password",
	RunE: func(cmd *cobra.Command, args []string) error {

		if !ops.Digits && !ops.Lower && !ops.Symbols && !ops.Upper {
			ops.Upper = true
			ops.Lower = true
			ops.Digits = true
			ops.Symbols = true
		}
		for i := 0; i < ops.Count; i++ {
			password, err := generator.Build(ops)
			if err != nil {
				return err
			}
			fmt.Println(password)
		}
		return nil
	},
}
var ops generator.Options

func init() {

	generateCmd.PersistentFlags().IntVarP(&ops.Length, "length", "l", 18, "set the lenght of password")
	generateCmd.PersistentFlags().IntVarP(&ops.Count, "count", "c", 1, "number of password to be generate")
	generateCmd.PersistentFlags().BoolVar(&ops.Upper, "upper", false, "Inclued letter upper")
	generateCmd.PersistentFlags().BoolVar(&ops.Lower, "lower", false, "Inclued letter lower")
	generateCmd.PersistentFlags().BoolVar(&ops.Digits, "digits", false, "Inclued letter digits")
	generateCmd.PersistentFlags().BoolVar(&ops.Symbols, "symbols", false, "Inclued letter symbols")

}
