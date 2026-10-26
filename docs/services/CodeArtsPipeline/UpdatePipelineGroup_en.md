# UpdatePipelineGroup

Update Pipeline Group

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline-group/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    body    **Definition:**
    Pipeline group ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    required    string    body    **Definition:**
    Pipeline group name.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 1 to 128 characters and cannot be all whitespace.
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsPipeline UpdatePipelineGroup --cli-profile=profileName --project_id=value --id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
