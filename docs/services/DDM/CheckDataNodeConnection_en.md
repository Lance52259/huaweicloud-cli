# CheckDataNodeConnection

RDS Connectivity Check V3

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/rds/connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CheckDataNodeConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CheckDataNodeConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "infos": [
      {
        "endpoint": "endpoint",
        "password": "password",
        "rds_instance_id": "rds_instance_id",
        "username": "username"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM CheckDataNodeConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rds_check_infos.[N].error_code
    string    **Parameter Explanation**：
    
    Error code.
    
    **Parameter Range**：
    
    Not applicable.
  rds_check_infos.[N].error_message
    string    **Parameter Explanation**：
    
    Error message.
    
    **Parameter Range**：
    
    Not applicable.
  rds_check_infos.[N].rds_instance_id
    string    **Parameter Explanation**：
    
    RDS instance ID, this parameter is the unique identifier of the instance.
    
    **Parameter Range**：
    
    Must consist of English letters and digits, with a suffix of in09, and a length of 36 characters.
  rds_check_infos.[N].success
    string    **Parameter Explanation**：
    
    Whether successful.
    
    **Parameter Range**：
    
    False or true.
```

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
