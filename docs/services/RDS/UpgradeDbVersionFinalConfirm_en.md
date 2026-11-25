# UpgradeDbVersionFinalConfirm

Final Confirmation After a Minor Version Upgrade

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade/operation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Request language type.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    - en-us
    - zh-cn
    **Default value**：
    
    en-us.
  --instance_id
    required    string    path    **Description**：
    
    Instance ID. This parameter is the unique identifier of an instance.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    N/A
    
    **Default value**：
    
    N/A
  --action
    required    string    body    **Description**
    
    Operation to be performed. confirm indicates that the upgrade is complete. rollback indicates that the instance will be rolled back to the original version.
    
    **Value range**
    
    confirm,rollback
    
    **Constraints**
    
    N/A
    
    **Default value**
    
    N/A
  --force_rollback
    optional    boolean    body    **Description**
    
    Whether to forcibly roll back during a rollback.
    
    **Value range**
    
    true,false
    
    **Constraints**
    
    N/A
    
    **Default value**
    
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpgradeDbVersionFinalConfirm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpgradeDbVersionFinalConfirm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "force_rollback": true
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
hcloud RDS UpgradeDbVersionFinalConfirm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "b3ae1078-fc1d-40b4-86a4-a01726fcba80"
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
