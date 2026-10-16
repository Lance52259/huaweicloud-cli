# ShowServerLimits

This API is used to query the quotas of all resources for a specified tenant, including used quotas.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/limits`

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
hcloud ECS ShowServerLimits --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  absolute.maxImageMeta
    integer    Specifies the maximum length of the image metadata.
  absolute.maxPersonality
    integer    Specifies the maximum number of files that can be injected.
  absolute.maxPersonalitySize
    integer    Specifies the maximum size (byte) of the file to be injected.
  absolute.maxSecurityGroupRules
    integer    Specifies the maximum number of security group rules that you can configure in a security group.
    
    NOTE:
    The quota complies with the VPC quota limit.
  absolute.maxSecurityGroups
    integer    SSpecifies the maximum number of security groups you can use.
    
    NOTE:
    The quota complies with the VPC quota limit.
  absolute.maxServerGroupMembers
    integer    Specifies the maximum number of ECSs in an ECS group.
  absolute.maxServerGroups
    integer    Specifies the maximum number of server groups.
  absolute.maxServerMeta
    integer    Specifies the maximum length of the metadata you can use.
  absolute.maxTotalCores
    integer    Specifies the maximum number of CPU cores you can use.
  absolute.maxTotalFloatingIps
    integer    Specifies the maximum number of floating IP addresses you can use.
  absolute.maxTotalInstances
    integer    Specifies the maximum number of ECSs you can use.
  absolute.maxTotalKeypairs
    integer    Specifies the maximum number of SSH key pairs you can use.
  absolute.maxTotalRAMSize
    integer    Specifies the maximum memory space (MB) you can use.
  absolute.totalCoresUsed
    integer    Specifies the number of used ECSs.
  absolute.totalFloatingIpsUsed
    integer    Specifies the number of used floating IP addresses.
  absolute.totalInstancesUsed
    integer    Specifies the number of the used CPU cores.
  absolute.totalRAMUsed
    integer    Specifies the used memory size (MB).
  absolute.totalSecurityGroupsUsed
    integer    Specifies the number of used security groups.
  absolute.totalServerGroupsUsed
    integer    Specifies the number of used server groups.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "absolute": {
    "maxImageMeta": 128,
    "maxPersonality": 5,
    "maxPersonalitySize": 10240,
    "maxSecurityGroupRules": 20,
    "maxSecurityGroups": 10,
    "maxServerGroupMembers": 16,
    "maxServerGroups": 10,
    "maxServerMeta": 128,
    "maxTotalCores": 20480,
    "maxTotalFloatingIps": 10,
    "maxTotalInstances": 2048,
    "maxTotalKeypairs": -1,
    "maxTotalRAMSize": 25165824,
    "totalCoresUsed": 40,
    "totalFloatingIpsUsed": 0,
    "totalInstancesUsed": 21,
    "totalRAMUsed": 75776,
    "totalSecurityGroupsUsed": 1,
    "totalServerGroupsUsed": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
