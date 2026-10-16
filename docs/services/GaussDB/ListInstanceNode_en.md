# ListInstanceNode

This API is used to query node information.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/nodes`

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
    
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ListInstanceNode --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  node_list.[N].node_id
    string    **Definition**
    ID of a standard HTAP instance node.
    
    **Range**
    
    N/A
  node_list.[N].node_name
    string    **Definition**
    Name of a standard HTAP instance node.
    
    **Range**
    
    N/A
  node_list.[N].role
    string    **Definition**
    Role of a standard HTAP instance node.
    
    **Range**
    - fe-leader
    - fe-follower
    - fe-observer
    - be
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_list": [
    {
      "node_id": "f1a5641d62f44803ac38ffefed0e4736no07",
      "node_name": "htap-node01",
      "role": "fe-leader"
    }
  ]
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
