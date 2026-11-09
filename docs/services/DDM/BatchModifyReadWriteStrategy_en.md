# BatchModifyReadWriteStrategy

Batch setting of reading strategies

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/action/batch-modify-read-write-strategy`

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
  --read_weight_list.[N].{*}
    optional    integer    body    **Parameter Explanation**：
    
    Percentage of instance reading and writing.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

```bash
hcloud DDM BatchModifyReadWriteStrategy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  data
    object    **Parameter Explanation**：
    
    Return message.
    
    **Parameter Range**：
    
    Not applicable.
  request_id
    string    **Parameter Explanation**：
    
    Request ID.
    
    **Parameter Range**：
    
    Not applicable.
  success
    boolean    **Parameter Explanation**：
    
    if successful
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "data": null,
  "request_id": "b9fb4283-087a-47a6-a4b7-67c8005711f1",
  "success": true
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
