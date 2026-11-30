A wholesaler's order service allocates stock to orders through a `Stock`. When an order line asks for more units of a product than are on the shelves, the order is backordered: `Reserve` waits for deliveries until there are enough. Customers choose how long they'll wait, so each order comes with a context that has a deadline, and it's cancelled if the customer cancels the order. Deliveries are booked in with `Receive`.

## Your task
There is a bug in `Stock`. Fix it so it meets the requirements below.

## Requirements
- `Reserve` takes the units at once if there are enough in stock. Otherwise it waits, without using CPU, and takes them as soon as deliveries make enough available.
- **`Reserve` returns `ctx.Err()` as soon as its context is done, having reserved nothing, whether or not any deliveries arrive meanwhile.**
- A delivery goes to every waiting order it can now satisfy, whichever products and quantities the orders want.
- Contexts often live much longer than one call (a batch job reserves every line of an order under one context), so nothing `Reserve` starts may outlive the call.
- `Reserve` of a product the wholesaler doesn't stock returns `ErrUnknownSKU` at once.
