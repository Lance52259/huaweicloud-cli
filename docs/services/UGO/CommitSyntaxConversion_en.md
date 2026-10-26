# CommitSyntaxConversion

This API is used to submit syntax conversion of objects. It can be called only when the value of migration_project_status is READY.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration-projects/{{migration_project_id}}/syntax-conversion`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_project_id
    required    string    path    Migration project ID.
```

## Examples

```bash
hcloud UGO CommitSyntaxConversion --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
