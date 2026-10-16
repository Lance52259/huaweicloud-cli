# ListDNatInfo

This API is used to query the NAT gateways bound to an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dnat`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListDNatInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dnat_list.[N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  dnat_list.[N].nat_gateway_id
    string    **Definition**:
    ID of the public NAT gateway.  For details about how to obtain the ID, see [Querying Public NAT Gateways](https://support.huaweicloud.com/intl/en-us/api-natgateway/ListNatGateways.html).
    **Constraints**:
    This parameter is mandatory when action is set to BIND.  The VPC and subnet of the NAT gateway must match those of the GaussDB instance.
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
  dnat_list.[N].port_id
    string    **Definition**:
    Port ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  dnat_list.[N].public_ip_id
    string    **Definition**:
    EIP ID.  Obtain the value of the response parameter id by referring to [Querying EIPs](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0003.html).
    **Constraints**:
    N/A
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
  dnat_list.[N].public_ip
    string    **Definition**:
    EIP that has been bound. For distributed instances, this parameter is valid only for CNs. For centralized instances, this parameter is valid for all nodes. The parameter value is returned after an ECS is created and an EIP is bound to a DB instance.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  dnat_list.[N].external_service_port
    integer    **Definition**:
    Port used to provide services to external systems. You can connect to the DB instance using the EIP and this port number.
    **Constraints**:
    This parameter is mandatory when action is set to BIND.
    **Range**:
    0–65535
    **Default Value**:
    N/A
  dnat_list.[N].internal_service_port
    integer    **Definition**:
    Internal service port.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  dnat_list.[N].private_ip
    string    **Definition**:
    Private IP address of the node. For distributed instances, this parameter is valid only for CNs. For centralized instances, this parameter is valid for all nodes. The parameter value is returned after an ECS is created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dnat_list": [
    {
      "dnat_rule_id": "5e8f0582-a97a-4e3d-9dfd-698d5c677a44",
      "external_service_port": 8000,
      "internal_service_port": 8000,
      "nat_gateway_id": "5e8f0582-a97a-4e3d-9dfd-698d5c677a44",
      "node_id": "0483b6b16e954cb88930a360d2c4e663no14",
      "port_id": "1531e260-bf2a-42bf-b8f4-025ebbf4f62f",
      "private_ip": "192.168.108.154",
      "public_ip": "100.85.117.46",
      "public_ip_id": "5f25430f-d4f1-4aeb-a48c-bc501f4a597e"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
