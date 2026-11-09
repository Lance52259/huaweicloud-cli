# StopBackup

This API is used to stop a backup in case of an emergency.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/{{backup_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    **Definition**
    Backup ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    required    string    body    Operation. stop indicates the operation for stopping a backup.
```

## Examples

```bash
hcloud GaussDBforNoSQL StopBackup --cli-profile=profileName --project_id=value --backup_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the workflow for stopping a backup。
```

## Output Examples

### Successful response example (HTTP 202)

```json
"{\n  \"job_id\":\"b52cc59d-e1e2-4e63-bb00-7694e126f66a\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
