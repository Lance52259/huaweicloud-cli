# ListRecordSets

This API is used to query the record set list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/traffic/recordsets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud UCS ListRecordSets --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Object information
  links.next
    string    Next information
  recordsets.[N].id
    string    Record set ID
  recordsets.[N].description
    string    Description
  recordsets.[N].zone_id
    string    Zone ID
  recordsets.[N].zone_name
    string    Zone name
  recordsets.[N].type
    string    Record set type
  recordsets.[N].project_id
    string    Project ID
  recordsets.[N].name
    string    Record set name
  recordsets.[N].ttl
    integer    Time to live (TTL)
  recordsets.[N].records.[N]
    array<string>    Record information
  recordsets.[N].weight
    integer    Weight
  recordsets.[N].line
    string    Resolution line ID
  recordsets.[N].create_at
    string    Creation time
  recordsets.[N].update_at
    string    Update time
  recordsets.[N].default
    boolean    Whether the record set is default
  metadata.total_count
    integer    The number of record sets
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": "",
    "self": "https://dns.cn-north-5.myhuaweicloud.com/v2.1/recordsets"
  },
  "metadata": {
    "total_count": 5
  },
  "recordsets": [
    {
      "create_at": "",
      "default": false,
      "description": "",
      "id": "ff80808293ee8d6b01940ceb75492ddc",
      "name": "wokao.abcdef.com.",
      "project_id": "05495693df80d3c92fa1c01795c2be02",
      "records": [
        "100.85.216.156"
      ],
      "ttl": 300,
      "type": "A",
      "update_at": "",
      "weight": 1,
      "zone_id": "ff8080828f71b6ee018f93f9dbb818cf",
      "zone_name": "abcdef.com."
    },
    {
      "create_at": "",
      "default": false,
      "description": "",
      "id": "8abf68938cd86d00018d1d2acb184c23",
      "line": "default_view",
      "name": "gfsdf.xxx42352353442.xxx434234234.com.",
      "project_id": "05495693df80d3c92fa1c01795c2be02",
      "records": [
        "100.85.115.242"
      ],
      "ttl": 300,
      "type": "A",
      "update_at": "",
      "weight": 1,
      "zone_id": "8abf68938c33f127018c37c25cc71f08",
      "zone_name": "xxx42352353442.xxx434234234.com."
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
