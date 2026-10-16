# UpdateNewNodeAutoAddSwitch

This API is used to enable or disable automatic association of new nodes with proxy instances.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/new-node-auto-add`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --switch_status
    required    string    body    Whether new nodes are automatically associated with proxy instances.
    
    **Range**
    - **ON**: New nodes are automatically associated with proxy instances.
    - **OFF**: New nodes are not automatically associated with proxy instances.
  --weight
    optional    integer    body    Read weight of a new node.
    
    - If **switch_status** is **ON**, the value ranges from 0 to 1000.
    If **switch_status** is **OFF**, this parameter is unavailable.
```

## Examples

1. Run `hcloud GaussDB UpdateNewNodeAutoAddSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateNewNodeAutoAddSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "switch_status": "value",
    "weight": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateNewNodeAutoAddSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Results of enabling or disabling automatic association of new nodes with proxy instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
