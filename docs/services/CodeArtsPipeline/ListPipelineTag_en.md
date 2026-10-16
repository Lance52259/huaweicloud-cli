# ListPipelineTag

List Pipeline Tags

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipeline-tag/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --proj_id
    optional    string    query    Project ID.
```

## Examples

```bash
hcloud CodeArtsPipeline ListPipelineTag --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "color": "#0b81f6",
    "name": "test-tag",
    "project_id": "db8d07265e24426598b3eb03a7818972",
    "project_name": "cjrTest",
    "tag_id": "707b6711d3484578a1d848d889a7fa60"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
