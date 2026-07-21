# Sportus

Sportus is a Sneat extension for sports spots and wind-sports equipment.

The Go implementation is the [`backend`](backend) module:
`github.com/sneat-co/sportus/backend`.

It owns Sportus models, HTTP route registration, and application facades. It
does not import other extension implementation modules; cross-extension
capabilities must be expressed through contracts or host-owned ports.

