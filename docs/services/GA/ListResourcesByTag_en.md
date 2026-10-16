# ListResourcesByTag

This API is used to query resources by tag.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/{{resource_type}}/resource-instances/filter`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
  --limit
    optional    integer    query    Specifies the number of results on each page.
  --offset
    optional    integer    query    Specifies the number of bytes to skip before starting to read data.
  --matches.[N].key
    optional    string    body    The key for matching a resource instance.
    Range:
    **resource_name**: Resource name
  --matches.[N].value
    optional    string    body    The value for matching a resource instance.
  --tags.[N].key
    optional    string    body    The tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    The list of tag values.
```

## Examples

1. Run `hcloud GA ListResourcesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListResourcesByTag --skeleton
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
    ]
  },
  "path": {
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GA ListResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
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
      "resource_id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7443",
      "resource_name": "resourceName",
      "tags": [
        {
          "key": "tagKey",
          "value": "tagValue"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
