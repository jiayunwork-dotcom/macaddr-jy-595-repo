# macaddr

CLI engine for parsing, normalizing, and formatting MAC-48 addresses. It
accepts colon (`aa:bb:cc:dd:ee:ff`), hyphen (`aa-bb-cc-dd-ee-ff`), plain
(`aabbccddeeff`), and Cisco dotted (`aabb.ccdd.eeff`) notations, looks up the
OUI (first three octets) in a small embedded vendor table, and reports the
multicast and locally-administered bits. Offline, pure standard library.

## Build

```text
go build ./...
```

## Test

```text
go test ./...
```
