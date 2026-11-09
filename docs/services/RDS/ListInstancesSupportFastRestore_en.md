# ListInstancesSupportFastRestore

This API is used to check whether fast restoration can be used for restoring databases or tables of a DB instance.

- Before calling an API, you need to understand the API in Authentication.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/fast-restore`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInstancesSupportFastRestore --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesSupportFastRestore --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "restore_time": "2023-06-25T11:35:40+0800"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInstancesSupportFastRestore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
