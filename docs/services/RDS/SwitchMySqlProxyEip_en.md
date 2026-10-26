# SwitchMySqlProxyEip

Database proxy bind/unbind EIP.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/bind`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --proxy_id
    required    string    path    **Description**：
    
    Proxy ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --bind
    required    string    body    **Description**：
    
    Whether the request is to bind an EIP.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - true: indicates that the request is to bind an EIP.
    - false: indicates that the request is to unbind an EIP.
    
    **Default**：
    
    None.
  --public_ip
    required    string    body    **Description**：
    
    EIP address to be bound.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --public_ip_id
    optional    string    body    **Description**：
    
    ID of the EIP address. This parameter must be specified when binding an EIP, and is not required when unbinding an EIP.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SwitchMySqlProxyEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SwitchMySqlProxyEip --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bind": "value",
    "public_ip": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SwitchMySqlProxyEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "e7d8ae19-8e53-4e16-aa64-95df8e945e05"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
