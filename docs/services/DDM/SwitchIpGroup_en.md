# SwitchIpGroup

Create access control group

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/acls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    **Parameter Explanation**：
    
    Group ID, this parameter serves as the unique identifier for the group.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Can only consist of English letters and numbers.
    
    **Default Value**：
    
    Not applicable.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --enable_ip_group
    optional    boolean    body    **Parameter Explanation**：
    
    Whether to enable the elastic load balancing IP group.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --group_id
    optional    string    body    **Parameter Explanation**：
    
    Elastic Load Balancing IP Group ID.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --ip_list.[N].description
    optional    string    body    **Parameter Explanation**：
    
    Description of Elastic Load Balancing.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --ip_list.[N].ip
    optional    string    body    **Parameter Explanation**：
    
    lexible load balancing IP.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --name
    optional    string    body    **Parameter Explanation**：
    
    Elastic Load Balancing IP Group Name.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --type
    optional    string    body    **Parameter Explanation**：
    
    Elastic Load Balancing IP Group Type.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

1. Run `hcloud DDM SwitchIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM SwitchIpGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enable_ip_group": true,
    "group_id": "value",
    "ip_list": [
      {
        "description": "value",
        "ip": "value"
      }
    ],
    "name": "value",
    "type": "value"
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM SwitchIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_ipgroup": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
