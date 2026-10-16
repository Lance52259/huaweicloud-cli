# ListGcbResourceByTag

This API is used to query the list of global connection bandwidths in an account.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcb/resource-instances/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Number of records to be queried.
  --offset
    optional    integer    query    Index offset.
  --matches.[N].key
    optional    string    body    Tag key, Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Tag value.
  --not_tags.[N].key
    optional    string    body    Tag key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --request_id
    optional    string    body    Request ID.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --tags_any.[N].key
    optional    string    body    Tag key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are not required.
```

## Examples

1. Run `hcloud CC ListGcbResourceByTag/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGcbResourceByTag/v3 --skeleton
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
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "request_id": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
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
    "offset": 1
  }
}
```

```bash
hcloud CC ListGcbResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
  "resources": [
    {
      "resource_id": "cb9d7ead-834a-4275-93e1-217f79df9dc1",
      "resource_name": "test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
