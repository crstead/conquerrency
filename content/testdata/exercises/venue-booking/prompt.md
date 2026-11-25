A conference venue's planning tool books rooms for events through the venue's inventory service. An event usually needs several rooms (a hall for the talks, a garden for lunch), and it needs all of them or none, so a `Planner` first places a temporary hold on each room, then confirms them together. `inventory.go` stands in for the service.

## Your task
When two planners book the same rooms at about the same moment, sometimes neither booking goes through: both keep retrying until they time out, although no one else has the rooms. Fix `Book` so it meets the requirements below.

## Requirements
- `Book` returns nil once it has confirmed every room in `rooms`, which may be listed in any order (no room twice).
- If any of the rooms is already booked, it returns `ErrBooked`. If `ctx` ends first, it returns `ctx.Err()`. Either way it leaves no holds behind.
- **Bookings that want some of the same rooms, started at the same moment, all finish well within a second: each confirms its rooms or returns `ErrBooked`.**
- Don't change `inventory.go`: the service works as it does.
