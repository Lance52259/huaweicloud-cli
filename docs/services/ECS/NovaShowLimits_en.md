# NovaShowLimits

This API is used to query tenant quota limits.

Tenants are only allowed to query their own quota limits.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/limits`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
```

## Examples

```bash
hcloud ECS NovaShowLimits --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  limits.rate.[N]
    array<string>    The value is empty.
  limits.absolute.maxServerMeta
    string    Specifies the limit of ECS metadata quantity.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.maxPersonality
    string    Specifies the quantity limit of injected files.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.totalServerGroupsUsed
    string    Specifies the number of used ECS groups.
  limits.absolute.maxImageMeta
    string    Specifies the limit of the image metadata quantity.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.maxPersonalitySize
    string    Specifies the size limit of injected files.
    
    If the value is -1, there is no size limit.
  limits.absolute.maxTotalRAMSize
    string    Specifies the total memory size limit.
    
    If the value is -1, there is no size limit.
  limits.absolute.maxTotalKeypairs
    string    Specifies the limit of key pair quantity.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.maxSecurityGroupRules
    string    Specifies the maximum number of security group rules.
    
    If the value is -1, there is no quantity limit.
    
    This parameter is not supported in microversion 2.35 and later.
  limits.absolute.maxServerGroups
    string    Specifies the maximum number of ECS groups.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.totalCoresUsed
    string    Specifies the number of used cores.
  limits.absolute.totalRAMUsed
    string    Specifies the size of used memory.
  limits.absolute.maxSecurityGroups
    string    Specifies the maximum number of security groups.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.totalInstancesUsed
    string    Specifies the number of used ECSs.
  limits.absolute.totalSecurityGroupsUsed
    string    Specifies the number of used security groups.
  limits.absolute.maxTotalFloatingIps
    string    Specifies the maximum number of floating IP addresses.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.totalFloatingIpsUsed
    string    Specifies the number of used floating IP addresses.
  limits.absolute.maxTotalInstances
    string    Specifies the maximum number of ECSs.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.maxTotalCores
    string    Specifies the maximum number of cores.
    
    If the value is -1, there is no quantity limit.
  limits.absolute.maxServerGroupMembers
    string    Specifies the maximum number of members in an ECS group.
    
    If the value is -1, there is no quantity limit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limits": {
    "absolute": {
      "maxImageMeta": 128,
      "maxPersonality": 5,
      "maxPersonalitySize": 10240,
      "maxSecurityGroupRules": 20,
      "maxSecurityGroups": 10,
      "maxServerGroupMembers": -1,
      "maxServerGroups": -1,
      "maxServerMeta": 128,
      "maxTotalCores": 20480,
      "maxTotalFloatingIps": 10,
      "maxTotalInstances": 2048,
      "maxTotalKeypairs": -1,
      "maxTotalRAMSize": 25165824,
      "totalCoresUsed": 0,
      "totalFloatingIpsUsed": 0,
      "totalInstancesUsed": 0,
      "totalRAMUsed": 0,
      "totalSecurityGroupsUsed": 0,
      "totalServerGroupsUsed": 0
    },
    "rate": []
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
