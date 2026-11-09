# EnablePropagation

This API is used to create a route propagation. A propagation can be created for each attachment to propagate routes to one or more route tables on an enterprise router.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/enable-propagations`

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
  --route_policy.import_policy_id
    optional    string    body    ID of the route policy that controls inbound traffic
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER EnablePropagation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER EnablePropagation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attachment_id": "string",
    "route_policy": {
      "import_policy_id": "string"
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
hcloud ER EnablePropagation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  propagation.id
    string    Unique association ID
  propagation.project_id
    string    Project ID
  propagation.er_id
    string    Enterprise router ID
  propagation.route_table_id
    string    Unique ID of the route table
  propagation.attachment_id
    string    Unique ID of the attachment
  propagation.resource_type
    string    Attachment type
  propagation.resource_id
    string    Unique ID of the attachment
  propagation.route_policy.import_policy_id
    string    ID of the route policy that controls inbound traffic
  propagation.state
    string    Status
  propagation.created_at
    string    Time when the resource was created
    UTC time
    Format: YYYY-MM-DDTHH:MM:SS
  propagation.updated_at
    string    Time when the resource was updated
    UTC time
    Format: YYYY-MM-DDTHH:MM:SS
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "propagation": {
    "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
    "created_at": "2020-03-11T15:13:31Z",
    "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
    "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
    "resource_type": "vpc",
    "route_policy": {
      "import_policy_id": ""
    },
    "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
