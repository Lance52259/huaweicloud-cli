# ShowStaticRoute

This API is used to query details about a static route.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/static-routes/{{route_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --route_id
    required    string    path    Route ID
  --route_table_id
    required    string    path    Route table ID
```

## Examples

```bash
hcloud ER ShowStaticRoute --cli-profile=profileName --project_id=value --route_id=value --route_table_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  route.id
    string    Route ID
  route.type
    string    Route type
  route.state
    string    Route status
  route.is_blackhole
    boolean    Whether the route is a blackhole route
  route.destination
    string    Destination address of the route
  route.attachments.[N].resource_id
    string    Attached resource ID
  route.attachments.[N].resource_type
    string    Attachment type:
    - **vpc**: VPC attachment
    - **vpn**: VPN gateway attachment
    - **vgw**: virtual gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect two enterprise routers from different regions.
  route.attachments.[N].attachment_id
    string    Attachment ID
  route.route_table_id
    string    Route table ID
  route.created_at
    string    Creation time
  route.updated_at
    string    Update time
  route.description
    string    Route description
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route": {
    "attachments": [
      {
        "attachment_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
        "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
        "resource_type": "VPC"
      }
    ],
    "created_at": "2020-03-11T15:13:31",
    "destination": "192.168.0.0/16",
    "id": "19d334b7-78c1-4e0e-ba29-b797e641e23c",
    "is_blackhole": false,
    "route_table_id": "19d334b7-78c1-4e0e-ba29-b797e641e23c",
    "state": "pending",
    "type": "static",
    "updated_at": "2020-03-11T15:13:31"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
