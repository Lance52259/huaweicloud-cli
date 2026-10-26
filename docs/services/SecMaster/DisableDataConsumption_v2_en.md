# DisableDataConsumption

Disabling Real-Time Consumption

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/consumption`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
  --table_id
    required    string    body    Table ID.
```

## Examples

```bash
hcloud SecMaster DisableDataConsumption/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value --table_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status of the real-time data consumption, which can be enabled or disabled.
  access_point
    string    Domain name of the access point. Format: {dataspace}.{endpoint}.
  pipe_name
    string    Data pipeline name.
  subscription_name
    string    Subscription name.
  table_id
    string    Table ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "disable"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
