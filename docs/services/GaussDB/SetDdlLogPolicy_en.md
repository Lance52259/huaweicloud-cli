# SetDdlLogPolicy

This API is used to configure a DDL log download policy for a specified instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/ddl-log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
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
    
    Instance ID of a tenant in a project.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --keep_days
    required    integer    body    **Definition**
    
    Number of days for storing DDL logs.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1–30
    
    **Default Value**
    
    3
  --switch_status
    required    string    body    **Definition**
    
    Whether DDL log download is enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
    
    **Default Value**
    
    N/A
```

## Examples

1. Run `hcloud GaussDB SetDdlLogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SetDdlLogPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "keep_days": 1,
    "switch_status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetDdlLogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workflow_id
    string    **Definition**
    
    Workflow ID.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workflow_id": "e0da068a-0116-4df8-a374-736c3a4ffd83"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
