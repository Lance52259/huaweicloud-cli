# ListTemplates

This API is used to query the batch creation template list.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

```bash
hcloud DRS ListTemplates/v5 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  export_report_obs_files.[N].file_name
    string    File name.
  export_report_obs_files.[N].last_modified
    string    Last modification time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "export_report_obs_files": [
    {
      "file_name": "2e69ebb1-f06d-4eb2-a789-2883629jb204_postgresql_20250703094510.xlsx",
      "last_modified": "2025-07-03T09:44:12Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
