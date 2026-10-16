# UpdateHtapQueryQueuesControl

This API is used to enable or disable the query queue function.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/htap/query-queue/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which is compliant with the UUID format.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --enable_query_queue_select
    required    string    body    **Definition**
    
    Whether to enable the query queue.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    
    false
```

## Examples

```bash
hcloud GaussDB UpdateHtapQueryQueuesControl --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value --enable_query_queue_select=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    
    Response results.
    
    **Range**
    
    - success
    - failed
  msg
    string    **Definition**
    
    Response error information.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "success",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
