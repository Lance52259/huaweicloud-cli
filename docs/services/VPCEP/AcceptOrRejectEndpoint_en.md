# AcceptOrRejectEndpoint

This API is used to accept or reject a VPC endpoint for a VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --action
    required    string    body    Specifies whether to accept or reject a VPC endpoint for a VPC endpoint service.
    ● receive: The connection is allowed.
    ● reject: The connection is rejected.
  --endpoints.[N]
    required    array<string>    body    The property is of the string type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP AcceptOrRejectEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP AcceptOrRejectEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "receive",
    "endpoints": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP AcceptOrRejectEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].id
    string    Specifies the unique ID of the VPC endpoint.
  connections.[N].marker_id
    integer    Specifies the packet ID of the VPC endpoint.
  connections.[N].created_at
    string    Specifies the creation time of the VPC endpoint.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  connections.[N].updated_at
    string    Specifies the update time of the VPC endpoint.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  connections.[N].domain_id
    string    Domain ID of a user.
  connections.[N].error.[N].error_code
    string    Error code.
  connections.[N].error.[N].error_message
    string    Error message.
  connections.[N].status
    string    Specifies the connection status of the VPC endpoint.
    ● pendingAcceptance: The VPC endpoint connection is to be accepted.
    ● creating: The VPC endpoint connection is being created.
    ● accepted: The VPC endpoint connection has been accepted.
    ● rejected: The VPC endpoint connection has been rejected.
    ● failed: The VPC endpoint connection failed.
    ● deleting: The VPC endpoint connection is being deleted.
  connections.[N].description
    string    Specifies the description of a VPC endpoint connection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\"connections\":[{\"id\":\"4189d3c2-8882-4871-a3c2-d380272eed83\",\"status\":\"accepted\",\"marker_id\":422321321312321321,\"domain_id\":\"6e9dfd51d1124e8d8498dce894923a0d\",\"created_at\":\"2022-04-14T09:35:47Z\",\"updated_at\":\"2022-04-14T09:36:47Z\"}]}or{\"error_code\": \"Endpoint.2013\"\"error_msg\": \"The endpoint does not belong to the endpoint service.\"}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
