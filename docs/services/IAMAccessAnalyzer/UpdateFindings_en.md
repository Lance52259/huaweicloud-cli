# UpdateFindings

update the status of the specified findings.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `PUT /v5/analyzers/{{analyzer_id}}/findings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --status
    required    string    body    Status of the findings to be updated.
    - **active**
    - **archived**
  --ids.[N]
    optional    array<string>    body    Unique identifier array of findings to be updated
  --resource_urn
    optional    string    body    Unique identifier of a resource
```

## Examples

1. Run `hcloud IAMAccessAnalyzer UpdateFindings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer UpdateFindings --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ],
    "resource_urn": "value",
    "status": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer UpdateFindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
