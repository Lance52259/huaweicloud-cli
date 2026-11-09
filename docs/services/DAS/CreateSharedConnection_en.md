# CreateSharedConnection

create shared link

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/connections/share`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --shared_conn_id
    required    string    body    shared connection ID
  --users.[N].user_id
    required    string    body    User ID
  --users.[N].user_name
    required    string    body    Username
  --expired_time
    optional    string    body    expiration time. Format: yyyy-MM-ddTHH:mm:ss.SSSZ
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateSharedConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateSharedConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "expired_time": 1641081599000,
    "shared_conn_id": "shared-123",
    "users": [
      {
        "user_id": "string",
        "user_name": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CreateSharedConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    status. Value range: true (success), false (failure)
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
