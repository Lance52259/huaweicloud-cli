# ShowNetworkAvailableIp

This API is used to query available IP addresses on a specified network. It is used when you need to quickly obtain available IP addresses during network planning, resource allocation, or troubleshooting. Before calling this API, ensure that you have the permissions to access the target network and the network range (such as the subnet mask or IP address segment) is valid. After this API is called, the system returns a list of available IP addresses on the specified network. You can assign IP addresses or perform further operations based on the query results. If the network is unreachable, you do not have the required permissions, or the network range is incorrect, an error message is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/networks/{{network_name}}/network-ip-availabilities`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --network_name
    required    string    path    **Definition**: Network ID. To obtain the value, see the **metadata.name** field in network details.
    **Constraints**: The value can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --network_id
    required    string    query    **Definition**: Subnet ID. To obtain the value, see the **networkId** field in **status.subnets** of the network details.
    **Constraints**: The value can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowNetworkAvailableIp --cli-profile=profileName --project_id=value --network_name=value --network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**: Subnet name.
    **Range**: N/A
  networkId
    string    **Definition**: Subnet ID.
    **Range**: N/A
  subnetIpAvailability.[N].cidr
    string    **Definition**: Subnet CIDR.
    **Range**: N/A
  subnetIpAvailability.[N].ipVersion
    integer    **Definition**: Network version.
    **Range**:
    - **4**: IPv4
  subnetIpAvailability.[N].usedIps
    integer    **Definition**: Number of used IP addresses.
    **Range**: N/A
  subnetIpAvailability.[N].totalIps
    integer    **Definition**: Total number of IP addresses in the subnet.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "default-subnet",
  "networkId": "2526defb-8b30-4fa9-82ab-e7dde66ef16a",
  "subnetIpAvailability": [
    {
      "cidr": "172.18.0.0/16",
      "ipVersion": 4,
      "totalIps": 65531,
      "usedIps": 13
    }
  ]
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50025001",
  "error_msg": "Network not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
