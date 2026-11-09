# CreateRouteTable

This API is used to create a route table. A route table is the basis for an enterprise router to send and receive packets. It contains attachment associations, propagations, and routes.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Idempotence identifier
  --er_id
    required    string    path    Enterprise router ID
  --route_table.description
    optional    string    body    Supplementary information about the route table
  --route_table.name
    optional    string    body    Route table name
  --route_table.tags.[N].key
    optional    string    body    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  --route_table.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER CreateRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER CreateRouteTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "route_table": {
      "description": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER CreateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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

### Successful response example (HTTP 202)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_table": {
    "created_at": "2020-03-11T15:13:31Z",
    "id": "4ab54142-7c92-48ad-8288-77727a231052",
    "is_default_association": false,
    "is_default_propagation": false,
    "name": "my-route-table",
    "state": "pending",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
