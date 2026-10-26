# ShowPipeConsumption

Querying Real-Time Consumption Configurations

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/consumption`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipe_id
    required    string    path    Pipeline ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowPipeConsumption/v1 --cli-profile=profileName --project_id=value --pipe_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_point
    string    Domain name of the access point. Format: {dataspace}.{endpoint}.
  pipe_name
    string    Data pipeline name.
  status
    string    Status of the real-time data consumption, which can be enabled or disabled.
  subscription_name
    string    Subscription name.
  table_id
    string    Table ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_point": "dataspace01.isap.af-south-1.cloudsa.com",
  "pipe_name": "pipe-01",
  "status": "enable",
  "subscription_name": "test subscription"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
