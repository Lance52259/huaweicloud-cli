# ModifyInstanceIp

This API is used to select a specified iMetal instance and change its IP address.

The iMetal instance must be ready (commissioned successfully) or the IP address fails to be changed and the iMetal instance is powered off.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/{{id}}/ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    imetal instance id
  --nics.[N].ip_address
    optional    string    body    Static IP address specified during the network interface creation. This parameter does not take effect during batch installation. If this parameter is left blank or set to '', an unused IP address in the subnet is automatically assigned as the IP address for the network interface. If this parameter is specified, its value must be an unused IP address in the CIDR block of the subnet.
  --nics.[N].subnet_id
    optional    string    body    ID of the CloudDCN subnet which the created network interface belongs to. You can query the ID using the CloudDCN API: https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html
  --vpc_id
    optional    string    body    ID of the VPC which the network interface to be created belongs to. You can query the ID using the VPC API: https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html
```

## Examples

1. Run `hcloud CloudDC ModifyInstanceIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ModifyInstanceIp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CloudDC ModifyInstanceIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
