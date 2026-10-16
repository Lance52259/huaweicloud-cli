# CountResourcesByTag

This API is used to query the number of resources by tag.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/{{resource_type}}/resource-instances/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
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

1. Run `hcloud GA CountResourcesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CountResourcesByTag --skeleton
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
  }
}
```

```bash
hcloud GA CountResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  total_count
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
