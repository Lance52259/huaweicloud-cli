# DeleteMultiTaskMapping

Delete the specified task mapping by ID.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}/mappings/{{mapping_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --mapping_id
    required    string    path    Unique ID of a composite task mapping.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
```

## Examples

```bash
hcloud ROMA DeleteMultiTaskMapping --cli-profile=profileName --project_id=value --instance_id=value --mapping_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  mapping_id
    string    Unique ID of a mapping.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
