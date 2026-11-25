## The program
A scooter hire company shows each scooter's position on a map in its app. The scooter's GPS feed updates a `Tracker` while the map reads it. The program follows one ride along a straight road and counts the positions the map showed that aren't on the road.

## Questions
1. What does it print? What does `go run -race` report?
2. `Read` reads again whenever an update overlapped it, so it never returns a position an update was halfway through writing. Why is that still a data race, and what does that mean for the position it returns?
3. A colleague drops `seq` and keeps `Lat` and `Lon` in two `atomic.Uint64` fields (converted with `math.Float64bits`), stored one after the other by `Update` and loaded one after the other by `Read`. Is that race-free? Can the map then show the scooter somewhere off the road?
4. How would you fix `Tracker`?
