A courier's quoting service prices each parcel by the delivery zone of its postcode. The zone table comes from a large file that `Zones` reads the first time a zone is needed, so the service starts quickly.

## Your task
When the service gets its first burst of quote requests, the zone file is read many times over, and the example test fails under the race detector. Fix `Zones` so it meets the requirements below.

## Requirements
- `Zone` is called from many request handlers at once, from the very first request.
- `New` doesn't read the zone file; the first call to `Zone` does.
- **The zone file is read at most once per `Zones`**, however many calls arrive at once, and even if it turns out to have no zones in it.
- A call that arrives while the file is being read waits for it, and gets the zone from that table.
- `Zone` returns the zone of the postcode's area, or 0 if the area isn't in the file.
