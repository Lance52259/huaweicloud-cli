# CreateRecordSet

This API is used to create a record set.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/traffic/recordsets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Zone-ID
    required    string    header    DNS zone ID
  --X-Zone-Project-ID
    required    string    header    Project ID
  --[N].line
    optional    string    body    Resolution line ID
  --[N].name
    optional    string    body    Fully qualified domain name (FQDN) suffixed with a zone name. It is a complete host name ended with a period (.)
  --[N].records.[N]
    optional    array<string>    body    Record set value, which varies depending on the record set type
  --[N].ttl
    optional    integer    body    Record set TTL. It is the cache duration (in seconds) of the record set on a local DNS server. The longer the cache is, the slower the update is applied.
  --[N].type
    optional    string    body    Record set type. The value can be **A** or **CNAME**.
  --[N].weight
    optional    integer    body    Weight of a record set
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS CreateRecordSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateRecordSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "line": "value",
    "name": "value",
    "records": [
      {}
    ],
    "ttl": 1,
    "type": "value",
    "weight": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS CreateRecordSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].id
    string    Record set ID
  [N].description
    string    Description
  [N].zone_id
    string    Zone ID
  [N].zone_name
    string    Zone name
  [N].type
    string    Record set type
  [N].project_id
    string    Project ID
  [N].name
    string    Record set name
  [N].ttl
    integer    Time to live (TTL)
  [N].records.[N]
    array<string>    Record information
  [N].weight
    integer    Weight
  [N].line
    string    Resolution line ID
  [N].create_at
    string    Creation time
  [N].update_at
    string    Update time
  [N].default
    boolean    Whether the record set is default
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "create_at": "",
    "default": false,
    "description": "",
    "id": "ff80808299859ea0019a6da52d3e7bb3",
    "line": "default_view",
    "name": "xxx.test1110.com.",
    "project_id": "05495693df80d3c92fa1c01795c2be02",
    "records": [
      "172.18.0.200"
    ],
    "ttl": 300,
    "type": "A",
    "update_at": "",
    "weight": 1,
    "zone_id": "ff80808299859ea0019a6d1206716694",
    "zone_name": "test1110.com."
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
