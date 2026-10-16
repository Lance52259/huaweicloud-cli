# ListInstancesSupportFastRestore

This API is used to check whether fast restoration can be used for restoring databases or tables of a DB instance.

- Before calling an API, you need to understand the API in Authentication.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/fast-restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_ids.[N]
    required    array<string>    body    Instance IDs.
  --restore_time
    required    string    body    Time point to which data is to be restored. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
```

## Examples

1. Run `hcloud RDS ListInstancesSupportFastRestore --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesSupportFastRestore --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "restore_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListInstancesSupportFastRestore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "support_fast_restore_list": [
    {
      "instance_id": "14fc6c06d7e842829ee91d11c6b88b3ain01",
      "is_support_fast_database_restore": true,
      "is_support_fast_table_restore": true
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
