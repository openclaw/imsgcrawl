package cli

import (
	"errors"
	"fmt"

	"github.com/openclaw/crawlkit/control"
	"github.com/openclaw/imsgcrawl/internal/messages"
)

func (r *runtime) runContacts(args []string) error {
	if len(args) == 0 {
		return usageErr(errors.New("usage: imsgcrawl contacts export"))
	}
	if args[0] != "export" {
		return usageErr(fmt.Errorf("unknown contacts command %q", args[0]))
	}
	fs := newFlagSet("imsgcrawl contacts export")
	if err := fs.Parse(args[1:]); err != nil {
		return usageErr(err)
	}
	if fs.NArg() != 0 {
		return usageErr(errors.New("contacts export takes no arguments"))
	}
	contacts, err := messages.ExportContacts(r.ctx, r.dbPath)
	if err != nil {
		return err
	}
	export := control.ContactExport{Contacts: contacts}
	if err := control.ValidateContactExport(export); err != nil {
		return err
	}
	return r.print(export)
}
