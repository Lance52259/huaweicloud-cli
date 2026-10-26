# DeleteEvaluationProject

This API is used to delete an evaluation project.

- Service: UGO (UGO)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/evaluation-projects/{{evaluation_project_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_id
    required    string    path    Evaluation project ID.
```

## Examples

```bash
hcloud UGO DeleteEvaluationProject --cli-profile=profileName --project_id=value --evaluation_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  evaluation_project_id
    integer    Evaluation project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "evaluation_project_id": 230
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
