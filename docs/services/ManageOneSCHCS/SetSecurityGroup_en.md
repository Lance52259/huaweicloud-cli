# SetSecurityGroup

Setting Security Group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/nics/{{nic_id}}/securitygroup`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --nic_id
    required    string    path    Indicates the NIC ID.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloudInfraId
    optional    string    body    Indicates the cloud resource pool ID.
  --enableSecurityGroup
    optional    boolean    body    Indicates whether the security group is enabled.
  --fcSGId
    optional    string    body    Indicates the security group ID in FusionCompute.
  --securityGroupId
    optional    string    body    Indicates the security group ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS SetSecurityGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS SetSecurityGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloudInfraId": "value",
    "enableSecurityGroup": true,
    "fcSGId": "value",
    "securityGroupId": "value"
  },
  "path": {
    "nic_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS SetSecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 204) fields:

```text
  taskId
    string    Indicates the task ID returned by configuring a security group.
```

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "taskId": "string"
}
```

## Common Error Codes

No built-in error code data for this service.
