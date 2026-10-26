# ListUserEvents

Queries user events. You can query data of a maximum of 30 days at a time, and data of the past 30 days.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/user-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    End time of the query. The value is in UTC format, for example, 1970-01-01T00:00:00Z.
  --start_time
    required    string    query    Start time of the query. The value is in UTC format, for example, 1970-01-01T00:00:00Z.
  --domain
    optional    string    query    Domain name.
  --event_type
    optional    string    query    Event type. Use commas (,) to separate multiple event types.
  --limit
    optional    integer    query    Number of returned user events for pagination query. The value ranges from 0 to 1,000. If this parameter is not specified, the default value **100** is used.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --resource_id
    optional    string    query    ID of the resource to be operated.
  --resource_name
    optional    string    query    Name of the resource to be operated.
  --username
    optional    string    query    Username (exact search).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUserEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUserEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_name": "value",
    "start_time": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUserEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of events.
  items.[N].project_id
    string    Project ID.
  items.[N].username
    string    Username.
  items.[N].workspace_id
    string    Enterprise ID.
  items.[N].event_trace_id
    string    ID of the association between events.
  items.[N].event_type
    string    Event type.
  items.[N].event_time
    string    Event time. The value is in UTC format, for example, 1970-01-01T00:00:00Z.
  items.[N].resource_type
    string    Operation object type.
  items.[N].resource_id
    string    Operation object ID.
  items.[N].resource_name
    string    Operation object name.
  items.[N].client_type
    string    Client type.
  items.[N].client_ip
    string    Client IP address.
  items.[N].client_mac
    string    Client MAC address.
  items.[N].client_version
    string    Client version.
  items.[N].source_ip
    string    Source IP address of the operation user.
  items.[N].is_success
    boolean    Whether the request is successful.
  items.[N].error_code
    string    Error code.
  items.[N].error_msg
    string    Error message.
  items.[N].action_type
    string    Trigger type. The value can be **USER** (triggered by a user) or **SYSTEM** (triggered by the system).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "client_ip": "127.0.0.1",
      "client_mac": "xx.xx.xx.xx",
      "client_type": "WINDOWS",
      "error_code": "WKS.00000000",
      "error_msg": "OK",
      "event_time": "1970-01-01T00:00:00Z",
      "event_trace_id": "407481bd-65b4-4de4-a553-67d858cbe29b",
      "event_type": "loginByPassword",
      "is_success": true,
      "project_id": "xxx",
      "resource_id": "407481bd-65b4-4de4-a553-67d858cbe29b",
      "resource_name": "DESKTOP-01",
      "resource_type": "USER",
      "source_ip": "127.0.0.1",
      "username": "xxx",
      "workspace_id": "xxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
