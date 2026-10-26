# ListInternalEndpointConnections

This API is used to list private network access connections.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of an SWR Enterprise Edition instance
  --id
    optional    string    query    Unique ID of the VPC endpoint
  --limit
    optional    integer    query    Number of returned records. The default value is **10**, and the maximum value is **1000**. Note: The **offset** and **limit** parameters must be used together.
  --offset
    optional    integer    query    Start index. The default value is **0**. Note: The **offset** and **limit** parameters must be used together.
  --status
    optional    string    query    Connection status of a VPC endpoint.
    - **pendingAcceptance**: The VPC endpoint is to be accepted.
    - **accepted**: The VPC endpoint has been accepted.
    - **rejected**: The VPC endpoint has been rejected.
    - **failed**: The VPC endpoint failed to be created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInternalEndpointConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInternalEndpointConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInternalEndpointConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].id
    string    VPC endpoint ID
  connections.[N].domain_id
    string    ID of the tenant that the VPC endpoint belongs to
  connections.[N].project_id
    string    ID of the project that the VPC endpoint belongs to
  connections.[N].status
    string    Connection status of a VPC endpoint.
    Options:
    - **pendingAcceptance**: The VPC endpoint is to be accepted.
    - **creating**: The VPC endpoint is being created.
    - **accepted**: The VPC endpoint has been accepted.
    - **rejected**: The VPC endpoint has been rejected.
    - **failed**: The VPC endpoint failed to be created.
    - **deleting**: The VPC endpoint is being deleted.
  connections.[N].created_at
    string    Time when a VPC endpoint was created. The UTC time format YYYY-MM-DDTHH:MM:SSZ is used.
  connections.[N].updated_at
    string    Time when a VPC endpoint was updated. The UTC time format YYYY-MM-DDTHH:MM:SSZ is used.
  connections.[N].protected
    boolean    Whether the private network access connection is protected. If the value is **true**, the connection cannot be added or deleted.
  total_count
    integer    Total number of connections that meet the search criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2025-08-15T07:10:08Z",
      "domain_id": "08d353ac5800d23a0f49c019fd113760",
      "id": "ad06c122-3567-4db2-84ed-f89e946998dc",
      "project_id": "08d353ac6700d23a2f4cc019546cb084",
      "protected": false,
      "status": "accepted",
      "updated_at": "2025-08-21T03:59:56Z"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
