# GoGAG – Grow a Garden API (Go Rewrite)

**GoGAG** is a Go-based rewrite of [Liriosha/GAGAPI](https://github.com/Liriosha/GAGAPI) –  
an API that provides live in-game stock and weather data from [Grow a Garden](https://growagarden.pro/) via WebSocket.

It listens to the official live WebSocket feed, stores the latest data in memory,  
and exposes it through a set of HTTP endpoints.
