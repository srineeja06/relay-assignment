# Campaign Events Service

A small Go service that receives provider events and serves per-campaign stats.
Standard library only, with in-memory storage.

## Requirements

- Go 1.22 or newer (check with `go version`)

## Run

```bash
go run .
```

The server listens on :8080.

## Run the tests

``` bash
go test ./...
go test -race ./...
```

-race needs a 64-bit C compiler (gcc). It is optional, and the normal
tests do not need it.

## Endpoints

### POST /events

Accepts a JSON array of events.

``` bash
curl.exe -s -X POST localhost:8080/events -H "Content-Type: application/json" --data-binary @seed/events.json
```

Or one event:

``` bash
curl.exe -s -X POST localhost:8080/events -H "Content-Type: application/json" -d "[{\"event_id\":\"evt_1\",\"campaign_id\":\"cmp_summer_sale\",\"contact_id\":\"ct_001\",\"type\":\"opened\",\"timestamp\":\"2026-08-10T09:15:04Z\"}]"
```

Reply (status 200):

``` bash
{"received":235,"accepted":0,"duplicates":226,"conflicts":3,"rejected":6,"errors":[{"index":27,"event_id":"evt_00212","reason":"invalid timestamp: must be RFC3339"},{"index":59,"event_id":"evt_00211","reason":"invalid timestamp: must be RFC3339"},{"index":81,"reason":"missing event_id"},{"index":127,"event_id":"evt_00213","reason":"missing contact_id"},{"index":169,"event_id":"evt_00214","reason":"missing contact_id"},{"index":175,"event_id":"evt_00215","reason":"invalid type \"spam_report\""}]}
```

| Field | Meaning |
|---|---|
| received | events in the batch |
| accepted | new events stored and counted |
| duplicates | same event_id and same content, ignored |
| conflicts | same event_id but different content, first one kept |
| rejected | invalid events, with index and reason |


### GET /campaigns/{campaign_id}/stats

```bash 
curl.exe -s localhost:8080/campaigns/cmp_summer_sale/stats
```

`{"campaign_id":"cmp_summer_sale","as_of":"2026-12-09T13:24:41.449443Z","totals":{"clicked":12,"delivered":35,"opened":28,"sent":40},"unique_contacts":{"clicked":12,"delivered":35,"opened":20,"sent":40},"rates":{"click_rate":0.34285714285714286,"delivery_rate":0.875,"open_rate":0.5714285714285714},"last_event_at":"2026-08-10T18:28:00Z"}`

- **totals** counts events. **unique_contacts** counts different people.
- **delivery_rate** = delivered / sent. **open_rate** = opened \ deliverd and **click_rate** = clicked / delivered. A rate is `null` if its denominator is 0.
- An unknown campaign returns `404`.

## Key decisions

- **Same event** = same `event_id`. The first one stored wins.
- **Duplicates** get a `200`, so the provider stops retrying.
- **Out-of-order events** are accepted (for example opened before delivered).
- **Concurrency:** a single lock makes "check, store and count" one step, so identical events arriving at the same time are counted only once.

## Limitations

- Data is in memory, so it is lost when the service restarts.
- The optional `GET /campaigns/{id}/events` endpoint is not implemented.

## Other parts

- `NOTES.md`: thinking, scale memo, and the angry marketer.
- `BUGS.md` and `debugging/`: the four bugs and their fixes.
- `AI_USAGE.md`: how I used AI.