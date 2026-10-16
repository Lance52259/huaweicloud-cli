# ListResourceSharesByTags

This API is used to query resource shares by tag.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/resource-instances/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --limit
    optional    integer    query    Maximum number of entries that can be displayed on a page.
  --offset
    optional    string    query    Pagination marker.
  --matches.[N].key
    optional    string    body    Key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 characters.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of values for the tag key.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried.
```

## Examples

1. Run `hcloud RAM ListResourceSharesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM ListResourceSharesByTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": 1,
    "offset": "value"
  }
}
```

```bash
hcloud RAM ListResourceSharesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
