# TagResource

Add tags to the specified resource.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/{{resource_type}}/{{resource_id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Unique identifier of a resource
  --resource_type
    required    string    path    Resource type. Enumerated value:analyzers
  --tags.[N].key
    required    string    body    Tag key
  --tags.[N].value
    required    string    body    String value associated with the tag key
```

## Examples

1. Run `hcloud IAMAccessAnalyzer TagResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer TagResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer TagResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
