# ShowRouteTable

This API is used to query details about a route table.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --route_table_id
    required    string    path    Route table ID
```

## Examples

```bash
hcloud ER ShowRouteTable --cli-profile=profileName --project_id=value --er_id=value --route_table_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  route_table.id
    string    Route table ID
  route_table.name
    string    Route table name
  route_table.description
    string    Supplementary information
  route_table.is_default_association
    boolean    Whether the route table is the default association route table.
  route_table.is_default_propagation
    boolean    Whether the route table is the default propagation route table.
  route_table.state
    string    Route table status. The value can be pending, available, deleting, deleted, or failed.
  route_table.tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  route_table.tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  route_table.created_at
    string    Creation time
  route_table.updated_at
    string    Update time
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_table": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "rtb-for-a",
    "id": "4ab54142-7c92-48ad-8288-77727a231052",
    "is_default_association": false,
    "is_default_propagation": false,
    "name": "my-route-table",
    "state": "available",
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
