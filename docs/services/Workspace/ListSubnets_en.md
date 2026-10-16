# ListSubnets

Lists subnets.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/subnets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    optional    string    query    AZ ID.
  --vpc_id
    optional    string    query    VPC ID.
```

## Examples

```bash
hcloud Workspace ListSubnets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subnets.[N].id
    string    Subnet ID.
  subnets.[N].unused
    boolean    Whether the subnet is not used by Workspace. If the subnet is not used, it can be deleted from Workspace.
  subnets.[N].checked
    boolean    Whether the subnet is used by Workspace.
  subnets.[N].vpc_id
    string    VPC ID.
  subnets.[N].name
    string    Subnet name.
  subnets.[N].cidr
    string    Subnet CIDR block.
  subnets.[N].gateway_ip
    string    Subnet gateway.
  subnets.[N].dhcp_enable
    boolean    Whether DHCP is supported.
  subnets.[N].ipv6_enable
    boolean    Whether IPV6 is supported.
  subnets.[N].primary_dns
    string    Primary DNS.
  subnets.[N].secondary_dns
    string    Secondary DNS.
  subnets.[N].status
    string    Subnet status.
  subnets.[N].availability_zone
    string    AZ.
  subnets.[N].neutron_subnet_id
    string    Network ID.
  subnets.[N].neutron_ipv6_subnet_id
    string    IPv6 network ID.
  subnets.[N].description
    string    Description.
  subnet_size
    integer    Number of subnets.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnets": [
    {
      "availability_zone": "cn-north-7a",
      "cidr": "192.168.2.0/24",
      "description": "aabb",
      "dhcp_enable": "true",
      "gateway_ip": "192.168.2.1",
      "id": "63cdf62c-6114-469d-a16d-9b8128e75106",
      "ipv6_enable": "false",
      "name": "subnet-cyctest",
      "neutron_subnet_id": "6081c420-23cb-4741-9bfd-743e71372604",
      "primary_dns": "100.79.1.250",
      "status": "ACTIVE",
      "vpc_id": "210a7165-439f-46ea-96a8-3ba3981b6f49"
    },
    {
      "availability_zone": "cn-north-7a",
      "cidr": "192.168.0.0/24",
      "description": "test",
      "dhcp_enable": true,
      "gateway_ip": "192.168.0.1",
      "id": "7f8022b3-937d-4259-8459-b58ce160dca5",
      "ipv6_enable": false,
      "name": "subnet-sce01",
      "neutron_subnet_id": "f002b78d-bba3-4e78-95ad-60448b5c5d56",
      "primary_dns": "100.79.1.250",
      "status": "ACTIVE",
      "vpc_id": "46eddaf2-fb03-4645-8d23-5f741aee76ed"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
