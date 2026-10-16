# UpdateStarrocksParams

This API is used to modify parameters by node type.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**. Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --node_type
    required    string    body    Node type. Value:
    - **be**
    - **fe**
  --parameter_values.{*}
    required    string    body    Mapping between parameter names and parameter values. You can specify parameter values based on the default parameter template. If this parameter is not specified, the original parameter information is retained.
```

## Examples

1. Run `hcloud GaussDB UpdateStarrocksParams --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateStarrocksParams --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_type": "value",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateStarrocksParams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for modifying parameters of a specified instance.
  restart_required
    boolean    Whether a reboot is required.
    **true**: yes
    **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "aacd2f81-3fcb-427b-a52e-142639c6d1b9",
  "restart_required": false
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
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
