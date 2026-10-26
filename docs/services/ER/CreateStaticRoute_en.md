# CreateStaticRoute

This API is used to create a static route.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/static-routes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Idempotence identifier
  --route_table_id
    required    string    path    Route table ID
  --route.destination
    required    string    body    Destination address of the route
  --route.attachment_id
    optional    string    body    ID of the attachment that the next hop of the route points to
  --route.description
    optional    string    body    Route description
  --route.is_blackhole
    optional    boolean    body    Whether the route is a blackhole route. The default value is false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER CreateStaticRoute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER CreateStaticRoute --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "route": {
      "attachment_id": "value",
      "description": "value",
      "destination": "value",
      "is_blackhole": true
    }
  },
  "path": {
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER CreateStaticRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route": {
    "attachments": [
      {
        "attachment_id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
        "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
        "resource_type": "vpc"
      }
    ],
    "created_at": "2020-03-11T15:13:31Z",
    "destination": "192.168.0.0/16",
    "id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
    "is_blackhole": false,
    "route_table_id": "0d1748a0-5188-11e5-b86f-a51b5f125b84",
    "state": "pending",
    "type": "static",
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
