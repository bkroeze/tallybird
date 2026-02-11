# Tallybird

A cli tool to quickly tally things and query those tallies.

## Usage

```bash
tallybird <command> <...switches> target [optional value]
```

## Commands

- **add** - increment counter by optional value defaulting to 1, may be negative. always integer
  - "--json" switch takes optional json text data to save with event
  - "--eventdate" acceps an event date formatted as "YY-MM-DD HH:MM:SS"
- **list** - show tallies with entries in selected period (same period options as the view command)
- **show** - show a detailed entry for an id or ids
- **view** - view the current tally, optionally filtered (on eventdate)
  - startdate/enddate - formatted YYMMDD-YYMMDD
  - lastdays - last n days
  - lasthours - last n hours
- **serve** - serve at [optional value required if no TALLYBIRD_NATS_SERVER in env and no global --nats switch given]

## Global switches

- "--nats" - indicates the nats server to use instead of local firebird access,
  - defaults to TALLYBIRD_NATS_SERVER env if given, else off
- "--db" - the db url, including the password to use for firebird
  - defaults to TALLYBIRD_NATS_DB env value if present, else off

## Sanity check

Only one option of nats or db must be true, if both are present in env, then use DB.  Else use the one specified on the cli.  If neither are true, exit with a helpful description.

## Topics

Topics are dotted notation, such as:

- service.servicename.success
- service.servicename.failure
- personal.bruce.meditation

## DB

Provide a setup script for the DB schema.

Make a table for tallybird, named `tally`, with these fields:

- id - no uuid needed, just an auto-increment is fine
- createdate - timestamp
- eventdate - timestamp / defaults to createdate if not given
- change - integer change value
- jsondata - json/null
