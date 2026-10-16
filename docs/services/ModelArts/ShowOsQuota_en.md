# ShowOsQuota

This API is used to obtain the quotas of some ModelArts OS resources, such as resource pool quotas and network quotas. This API is used when you need to know the usage limits of resource pools or network resources, plan resource allocation, or monitor resource usage. Before using this API, ensure that ModelArts OS is deployed and you have the required permissions (such as administrator permissions or resource management permissions). After the API is called, the system returns details about resource pool quotas and network quotas, helping you better plan and manage resources. If you do not have the required permission, the service is unavailable, or the quota information is not configured, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowOsQuota --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition**: Resource type.
    **Range**:
    - 	 **VPC**: Virtual private cloud.
    - 	 **SUBNET**: Subnet.
    - 	 **SECURITY_GROUP**: Security group.
    - 	 **SECURITY_GROUP_RULE**: Security group rule.
    - 	 **PUBLIC_IP**: Public IP address.
    - 	 **VPC_PEER**: Number of VPC peering connections.
    - 	 **FIREWALL**: Firewall.
    - 	 **SHARE_BANDWIDTH**: Shared bandwidth.
    - 	 **SHARE_BANDWIDTH_IP**: Shared bandwidth IP address.
    - 	 **LOADBALANCER**: Load balancer.
    - 	 **LISTENER**: Listener.
    - 	 **PHYSICAL_CONNECT**: Physical connection.
    - 	 **VIRTUAL_INTERFACE**: Virtual interface.
    - 	 **VPC_CONTAIN_ROUTETABLE**: Route tables contained in the VPC.
    - 	 **ROUTETABLE_CONTAIN_ROUTES**: Routes contained in the routing table.
  quotas.resources.[N].quota
    string    **Definition**: Upper limit of the resource quota.
    **Range**: N/A
  quotas.resources.[N].used
    string    **Definition**: Used quota.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 15,
        "type": "pool",
        "used": 10
      },
      {
        "quota": 15,
        "type": "network",
        "used": 10
      }
    ]
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
