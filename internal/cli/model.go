package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/Sao-Ali/vetch/internal/modelcatalog"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/resource"
)

func modelCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "model", Short: "Inspect model profiles and guest availability"}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List model profiles", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintln(w, "MODEL\tCPU\tMEMORY\tGUEST"); err != nil {
				return err
			}
			for _, model := range modelcatalog.List() {
				guest := "custom image required"
				if model.Packaged {
					guest = "built-in"
				}
				if _, err := fmt.Fprintf(w, "%s\t%dm\t%s\t%s\n", model.ID, model.CPUMillis, resource.NewQuantity(model.MemoryBytes, resource.BinarySI), guest); err != nil {
					return err
				}
			}
			return w.Flush()
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use: "show ID", Short: "Show a packaged model", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			model, found := modelcatalog.Find(args[0])
			if !found {
				return fmt.Errorf("model %q is not in the model catalog", args[0])
			}
			guest := "custom guest image required"
			if model.Packaged {
				guest = "built into the Vetch guest"
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Model: %s\nGuest: %s\nFile: %s\nSHA256: %s\nWorker CPU: %dm\nWorker memory: %d bytes\nContext tokens: %d\n", model.ID, guest, model.File, model.SHA256, model.CPUMillis, model.MemoryBytes, model.ContextTokens)
			return err
		},
	})
	return cmd
}
