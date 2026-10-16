# GetAvailableVpcs

Return available data subnets based on the instance ID and management network subnet information.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/available-vpcs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Primary instance ID
  --vpc_id
    optional    string    query    If vpc_id is specified, only available subnets under this VPC are returned
  --vpc_name
    optional    string    query    If vpc_name is specified, only available subnets under the VPC with this name are returned
```

## Examples

```bash
hcloud RDS GetAvailableVpcs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vpcs": [
    {
      "id": "bb8b3156-e97e-4ff7-a56f-b90d7516636a",
      "name": "vpc-ddm-192",
      "subnets": [
        {
          "availability_zone": "az1xahz",
          "cidr": "192.168.192.0/18",
          "dhcp_enable": true,
          "gateway_ip": "192.168.192.1",
          "id": "d709e489-48db-4586-b170-b7eeed4e5b23",
          "ipv6_enable": false,
          "name": "subnet-ddm-192"
        }
      ]
    },
    {
      "id": "777ba07b-eed9-45d9-a1c6-ab1b600e9501",
      "name": "vpc-cz2",
      "subnets": [
        {
          "availability_zone": "az1xahz",
          "cidr": "192.168.20.0/24",
          "dhcp_enable": true,
          "gateway_ip": "192.168.20.1",
          "id": "00f569ed-f8c5-4ebf-a4af-625179fef160",
          "ipv6_enable": false,
          "name": "az1"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
