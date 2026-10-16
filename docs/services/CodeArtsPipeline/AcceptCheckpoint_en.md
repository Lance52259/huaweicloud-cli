# AcceptCheckpoint

Accept Checkpoint

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/steps/{{step_run_id}}/manual/pass`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    required    string    path    Pipeline running instance ID
  --step_run_id
    required    string    path    Step Run ID
```

## Examples

```bash
hcloud CodeArtsPipeline AcceptCheckpoint --cli-profile=profileName --project_id=value --pipeline_id=value --pipeline_run_id=value --step_run_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
