# BatchResizeFlavor

Batch resize instance specifications

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/batch/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud RDS BatchResizeFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchResizeFlavor --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud RDS BatchResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
