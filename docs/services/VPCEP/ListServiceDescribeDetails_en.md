# ListServiceDescribeDetails

This API is used to query basic information about a VPC endpoint service. You can use this API to query the target VPC endpoint service. This API can also be used by other users to query basic information about your VPC endpoint service, without exposing your server information.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services/describe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_service_name
    optional    string    query    Specifies the name of the VPC endpoint service. Note: Either this field or the id field must be specified. Otherwise, an error occurs.
  --id
    optional    string    query    Specifies the ID of the VPC endpoint service. The ID is the unique identifier of the VPC endpoint service. Note: Either this parameter or endpoint_service_name must be specified.
```

## Examples

```bash
hcloud VPCEP ListServiceDescribeDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the unique ID of the VPC endpoint service.
  service_name
    string    Specifies the name of the VPC endpoint service.
  service_type
    string    Specifies the type of the VPC endpoint service. Only your private services can be configured into interface VPC endpoint services.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can create VPC endpoints to connect to gateway and interface VPC endpoint services.
  created_at
    string    Specifies when the VPC endpoint service was created.
    The UTC time format *YYYY-MM-DDTHH:MM:SSZ* is used.
  is_charge
    boolean    Specifies whether the VPC endpoint connected to the VPC endpoint service is billed.
     - **true**: The VPC endpoint is billed.
     - **false**: The VPC endpoint is not billed.
  public_border_group
    string    Specifies the public border group information about the pool corresponding to the VPC endpoint.
  enable_policy
    boolean    Specifies whether the VPC endpoint policy can be customized.
     - **false**: The VPC endpoint policy cannot be customized.
     - **true**: The VPC endpoint policy can be customized.
    The default value is **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2018-09-17T07:28:31Z",
  "id": "9d4c1028-1336-4556-9881-b5d807c1b8a8",
  "is_charge": "true",
  "service_name": "test123",
  "service_type": "interface"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
