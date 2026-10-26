# SetSecurityGroup

Setting Security Group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/nics/{{nic_id}}/securitygroup`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS SetSecurityGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS SetSecurityGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS SetSecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
