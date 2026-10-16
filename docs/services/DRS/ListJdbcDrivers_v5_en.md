# ListJdbcDrivers

This API is used to query the driver file list.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jdbc-drivers`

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
    optional    integer    query    Number of items displayed on each page. Default value: **10**
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
```

## Examples

```bash
hcloud DRS ListJdbcDrivers/v5 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of driver files.
  items.[N].driver_name
    string    File name.
  items.[N].last_modified
    string    Last modification time.
  items.[N].size
    integer    File size, in bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "items": [
    {
      "driver_name": "db2jcc_xxxxx.jar",
      "last_modified": "2020-09-01T18:50:20Z",
      "size": 102400000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
