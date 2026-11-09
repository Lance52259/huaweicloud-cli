# AssociateRouteTable

This API is used to create a route association. Each attachment only can be associated with one route table of its enterprise router for packet forwarding.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/associate`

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
  --route_table_id
    required    string    path    Route table ID
  --attachment_id
    optional    string    body    Unique ID of the attachment
  --route_policy.export_policy_id
    optional    string    body    ID of the route policy that controls outbound traffic
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER AssociateRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER AssociateRouteTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attachment_id": "string",
    "route_policy": {
      "export_policy_id": "string"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER AssociateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  association.id
    string    Unique association ID
  association.route_table_id
    string    Unique ID of the route table
  association.attachment_id
    string    Unique ID of the attachment
  association.resource_type
    string    Attachment type
  association.resource_id
    string    Unique ID of the attachment
  association.state
    string    Status
  association.created_at
    string    Time when the resource was created
    UTC time
    Format: YYYY-MM-DDTHH:MM:SS
  association.updated_at
    string    Time when the resource was updated
    UTC time
    Format: YYYY-MM-DDTHH:MM:SS
  association.route_policy.export_policy_id
    string    ID of the route policy that controls outbound traffic
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "association": {
    "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
    "created_at": "2020-03-11T15:13:31",
    "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
    "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
    "resource_type": "vpc",
    "route_policy": {
      "export_policy_id": ""
    },
    "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
