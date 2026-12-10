# writ ledger

This branch is managed by writ. It holds the owner's acts of authority over the
corpus on this repository's other branches: one signed JSON file per act,
under acts/<year>/<id>.json, where the id is the SHA-256 of the signed act.

Nothing here is edited by hand. Acts are only ever added, each by the writer
clone configured for its signer, and every act is signed by writ under the
namespace writ-act@v1. pins/ names the binder that computes binding hashes,
signed the same way; the latest pin is in force. ledger.json gives this ledger
its id, which every act, pin and set-aside here names, so a record copied from
another ledger counts for nothing here. Read standing with: writ status
