# Suwayomi source modes

Global Search requests authorized source catalogs. Library Only searches existing Suwayomi library entries without requesting that source's remote search. Library Only wins if an ID appears in both lists. Existing library reading remains unchanged.

PowerShell:

```powershell
.\start.ps1 -AuthorizedSuwayomiLibrary -AuthorizedSearchSources "3411809758861089969" -LibraryOnlySources "6053881646324024096" -PrivateMobile
```

The settings page shows configured installed sources and their modes; it does not modify server permissions. The advanced search dropdown supports both modes. Add authorized titles to Suwayomi library for Library Only; cached discovery can take up to 20 seconds to update. No Cloudflare bypass or network security changes.
