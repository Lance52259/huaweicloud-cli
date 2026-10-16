# ListScreenRecordsTrafficLimitConfig

Queries the screen recording traffic limit configuration of a site.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/screen-records/traffic-limit/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of recording records to return per page. Default value: **100**. Value range: 0 to 1000.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --site_id
    optional    string    query    Site ID.
```

## Examples

```bash
hcloud Workspace ListScreenRecordsTrafficLimitConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  configs.[N].site_id
    string    Site ID.
  configs.[N].traffic_limit
    integer    Screen recording traffic limit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "site_id": "8ac225c2781f230a01781f29b2e7xxxx",
      "traffic_limit": 100
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
