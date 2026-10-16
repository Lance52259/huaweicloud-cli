# UpdateInstanceConfigurations

This API is used to modify parameters of a specified instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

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
  --parameter_values.{*}
    required    string    body    Mapping between parameter names and parameter values. You can specify parameter values based on the default parameter template. If this parameter is not specified, the original parameter information is retained.
```

## Examples

```bash
hcloud GaussDB UpdateInstanceConfigurations --cli-profile=profileName --project_id=value --instance_id=value --parameter_values.{*}=value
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
    
    - **true**: yes
    - **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e5d698a9-d8db-47d2-bf75-3c9018f72b6f",
  "restart_required": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
