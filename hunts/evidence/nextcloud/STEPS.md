# Nextcloud desktop client 35.0.6: not reproduced live (on hold)

Status: on hold. nextcloud/desktop#11715 is closed and stays closed.

Every string in the report shows only in a client that is signed in to a server and syncing, among them the Irish "In %1" location tooltip in the activity list. The rest appear only when old settings are migrated. A local test server and the official 35.0.6 AppImage in Irish were set up, and the client reached its sign-in page in Irish ("Athraigh chuig do bhrabhsálaí"). The sign-in was not completed, so nothing past that page was run live. The server, client and test account have been deleted.

What is verified: the shipped 35.0.6 `.ts` files compiled with lrelease and looked up through QTranslator. Each reported string has a placeholder `QString::arg` can't fill (`% 1`, `1%`); `live.py` (lupdate over the 35.0.6 source) shows the client still uses all 338; and each was unchanged on master when checked.
