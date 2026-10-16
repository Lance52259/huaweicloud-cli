# ShowMigrateStatus

This API is used to query the migration result.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/migrates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --all_regions
    optional    boolean    query    Whether to query the migration results in other regions
```

## Examples

```bash
hcloud CBR ShowMigrateStatus --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Tenant migration status
  project_status.[N].status
    string    Migration status
  project_status.[N].project_id
    string    Project ID
  project_status.[N].project_name
    string    Project Name
  project_status.[N].region_id
    string    Region ID
  project_status.[N].progress
    integer    迁移进度
  project_status.[N].fail_code
    integer    失败错误码（仅当项目状态为失败时才有该参数）。
  project_status.[N].fail_reason
    string    失败原因（仅当项目状态为失败时才有该参数）。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project_status": [
    {
      "fail_code": 4002,
      "fail_reason": "An error occurred when converting models: dictionary keys changed during iteration.",
      "progress": 1,
      "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
      "project_name": "cn-north-7",
      "region_id": "cn-north-7",
      "status": "failed"
    },
    {
      "progress": 100,
      "project_id": "bccd81411c254e6890fe88d2f2ce406b",
      "project_name": "cn-north-7-virtual",
      "region_id": "cn-north-7",
      "status": "success"
    }
  ],
  "status": "failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
