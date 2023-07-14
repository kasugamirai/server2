package api

import (
	"context"

	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/rssnote"
)

// CreatePublishPolicy create per note publish policy, entry point
func (h *AppHandler) CreatePublishPolicy(ctx context.Context) error {
	return WithTx(ctx, h.Client, func(tx *core.Tx) error {

		accountIDList, err := tx.Account.Query().
			IDs(ctx)
		if err != nil {
			return err
		}

		relayIDList, err := tx.Relay.Query().
			IDs(ctx)
		if err != nil {
			return err
		}
		publishState, err := tx.RssNotePublishPolicy.Create().
			SetPolicyName("demo").
			AddPublishWithAccountIDs(accountIDList...).
			AddPublishToRelayIDs(relayIDList...).
			Save(ctx)
		if err != nil {
			return err
		}

		err = tx.RssNote.Update().
			Where(rssnote.IDGTE(17179869614)).
			SetPublishPolicy(publishState).
			Exec(ctx)
		return err
	})
}
