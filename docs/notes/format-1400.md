# Header version 1400: open questions

`docs/format.md` describes header version 1400 (game v1.40.0) alongside 1383 and 1390. Its samples are the 13 single-player replays of the corpus folder `v1.40.0/`, each repeating the scenario of the v1.39.0 corpus replay of the same name. The open questions of `format-1390.md` apply to version 1400 too. The points below need a multiplayer game:

1. **Ranked:** one ranked 1v1, for the ranked result (type 0xbf and 77 bytes expected), the opponent's cursor, which the game records in every ranked match from this version on according to its release notes, and the ranked block after the flag at 0x350.
2. **The bytes after the type:** which 8 of the 16 are gone. All 16 are zero in single-player games.
3. **The 8 bytes before the player table,** in the file header and in snapshots: their meaning. They are 0 in single-player games.
4. **The type 0x8d and 0x8f to 0x91 records,** which hold SteamIDs in version 1390.
