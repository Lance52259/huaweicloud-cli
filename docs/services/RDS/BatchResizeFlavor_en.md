# BatchResizeFlavor

Batch resize instance specifications

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/batch/resize`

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
    
    en-us.
  --instance_ids.[N]
    required    array<string>    body    **Description**： 
    
    Instance ID list. 
    
    **Limitations**：
    
    A maximum of 10 instances can be submitted at a time. 
    
    **Range**：
    
    None.
    
    **Default**： 
    
    None.
  --spec_code
    required    string    body    **Description**：
    
    Resource specification code.
    
    **Limitations**： 
    
    None. 
    
    **Range**：
    
    None. 
    
    **Default**： 
    
    None.
  --auto_pay
    optional    boolean    body    **Description**：
    
    Specifies whether to automatically pay from the customer's account when changing the specification of a yearly/monthly instance.
    
    **Limitations**： 
    
    None. 
    
    **Range**：
    
    None. 
    
    **Default**： 
    
    false
  --delay
    optional    boolean    body    **Description**：
    
    Whether to perform a scheduled specification change.
    
    **Limitations**： 
    
    None. 
    
    **Range**：
    
    None. 
    
    **Default**： 
    
    false
  --occupy_ip
    optional    boolean    body    **Description**：
    
    Indicates whether to occupy the IP for specification change.
    
    **Limitations**： 
    
    None. 
    
    **Range**：
    
    None. 
    
    **Default**： 
    
    true
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS BatchResizeFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchResizeFlavor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_pay": true,
    "delay": true,
    "instance_ids": [
      {}
    ],
    "occupy_ip": true,
    "spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS BatchResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "19d29efc-926b-450d-aeff-83a1268f56ff"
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
