# DeleteCIInstance

Bulk delete instance data

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/tenant-resource/v1/instances/batch/{{class-name}}/{{path-id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --class-name
    required    string    path    resource type
  --path-id.[N]
    required    array<string>    path    URL ID
  --deleteRelation
    optional    boolean    query    Delete relationship or not
```

## Examples

1. Run `hcloud ManageOneOCHCS DeleteCIInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS DeleteCIInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "class-name": "value",
    "path-id.[N]": [
      "value1"
    ]
  },
  "query": {
    "deleteRelation": true
  }
}
```

```bash
hcloud ManageOneOCHCS DeleteCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

No built-in error code data for this service.
