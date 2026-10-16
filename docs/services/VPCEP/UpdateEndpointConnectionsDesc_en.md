# UpdateEndpointConnectionsDesc

This API is used to update descriptions of VPC endpoint connections.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections/description`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --connections.[N].description
    required    string    body    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) and great than signs (>).
  --connections.[N].id
    required    string    body    Specifies the VPC endpoint ID in UUID format.
```

## Examples

```bash
hcloud VPCEP UpdateEndpointConnectionsDesc --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value --connections.[N].description=value --connections.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
{
  "connections": [
    {
      "created_at": "2022-04-14T02:09:08Z",
      "description": "Specifies the VPC endpoint 2, which belongs to account [7876999999999]abc_26.",
      "domain_id": "05b5408a0a80d2b10f06c0184a774460",
      "id": "0d837f75-90d5-4528-bd11-5d974238ebca",
      "marker_id": 302008767,
      "status": "accepted",
      "updated_at": "2022-04-14T07:55:40Z"
    },
    {
      "created_at": "2022-04-14T01:59:31Z",
      "description": "Specifies the VPC endpoint 1, which belongs to account [0605767a3300d5762fb7c0186d9e1779]abc_26.",
      "domain_id": "05b5408a0a80d2b10f06c0184a774460",
      "id": "0df78897-35b0-4a93-ad17-0bc0585f546b",
      "marker_id": 302001833,
      "status": "accepted",
      "updated_at": "2022-04-14T07:57:39Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
