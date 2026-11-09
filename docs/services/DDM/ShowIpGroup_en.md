# ShowIpGroup

Query access control group

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/acls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

```bash
hcloud DDM ShowIpGroup --cli-profile=profileName --project_id=value --group_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enable_ipgroup
    boolean    **Parameter Explanation**：
    
    Whether to enable the elastic load balancing IP group.
    
    **Parameter Range**：
    
    Can only consist of English letters and numbers.
  group_id
    string    **Parameter Explanation**：
    
    Group ID. This parameter serves as the unique identifier for the parameter group.
    
    **Parameter Range**：
    
    Can only consist of English letters and numbers.
  instance_id
    string    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Parameter Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
  ipgroup
    object    **Parameter Explanation**：
    
    IP group information.
    
    **Parameter Range**：
    
    Can only consist of English letters and numbers.
  type
    string    **Parameter Explanation**：
    
    Elastic Load Balancing IP Group Type.
    
    **Parameter Range**：
    
    Can only consist of English letters and numbers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_ipgroup": false,
  "group_id": "77008e39f0xxxxxxxxxx85565a7bdf60gr09",
  "instance_id": "b7eabbbc6bxxxxxxxxxxadfffa99a7c2in09",
  "ipgroup": {
    "created_at": "2026-01-18T08:22:49Z",
    "id": "334bd570-xxxx-xxxx-xxxx-0b4724550049",
    "ip_list": [],
    "name": "",
    "updated_at": "2026-01-18T08:22:49Z"
  },
  "type": "black"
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
