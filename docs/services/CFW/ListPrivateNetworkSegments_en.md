# ListPrivateNetworkSegments

This API is used to query the east-west private CIDR block list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/firewall/{{fw_instance_id}}/east-west/private-network-segments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ListPrivateNetworkSegments --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.private_network_list.[N].conf_id
    string    **Definition**
    Private CIDR block ID, which is required when you update the private CIDR block.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.private_network_list.[N].protect_network
    string    **Definition**
    Private CIDR block, in the format of IP/Mask.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.private_network_list.[N].az_info
    string    **Definition**
    AZ of the private CIDR block, for example, AZ1.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.private_network_list.[N].subnet_name
    string    **Definition**
    Subnet name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.total
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
  data.quota
    integer    **Definition**
    Private CIDR block quota.
    **Range**
    N/A
  data.support_az_list.[N]
    array<string>    **Definition**
    List of available AZs.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "private_network_list": [
      {
        "conf_id": "4",
        "protect_network": "100.64.0.0/10"
      },
      {
        "az_info": "AZ1",
        "conf_id": "1",
        "protect_network": "10.0.0.0/8",
        "subnet_name": "test"
      },
      {
        "conf_id": "2",
        "protect_network": "172.16.0.0/12"
      },
      {
        "conf_id": "3",
        "protect_network": "192.168.0.0/16"
      }
    ],
    "quota": 32,
    "support_az_list": [
      "AZ1",
      "AZ3"
    ],
    "total": 4
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00000008",
  "error_msg": "Internal system error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
