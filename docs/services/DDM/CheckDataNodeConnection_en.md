# CheckDataNodeConnection

RDS Connectivity Check V3

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/rds/connection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter is the unique identifier of the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Must consist of English letters and digits, with a suffix of in09, and a length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --infos.[N].endpoint
    required    string    body    **Parameter Explanation**：
    
    Internal IP address and port number.
    
    Format: xx.xx.xx.xx:xx.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --infos.[N].password
    required    string    body    **Parameter Explanation**：
    
    The account and password of the data node.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --infos.[N].rds_instance_id
    required    string    body    **Parameter Explanation**：
    
    RDS instance ID. This parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in01" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --infos.[N].username
    required    string    body    **Parameter Explanation**：
    
    The account name of the data node.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

1. Run `hcloud DDM CheckDataNodeConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CheckDataNodeConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "infos": [
      {
        "endpoint": "value",
        "password": "value",
        "rds_instance_id": "value",
        "username": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CheckDataNodeConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rds_check_info": [
    {
      "error_code": null,
      "error_message": null,
      "rds_instance_id": "b3110ddff4xxxxxxxxxx7f2b752cd2a70in01",
      "success": "true"
    }
  ]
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
