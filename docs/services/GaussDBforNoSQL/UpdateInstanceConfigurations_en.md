# UpdateInstanceConfigurations

This API is used to modify parameters of a specified instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3.1/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    instance id
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --values.{*}
    required    string    body    **Definition**
    Parameter values defined by users based on a default parameter template.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    If this parameter is not specified, its value will not be changed.
```

## Examples

```bash
hcloud GaussDBforNoSQL UpdateInstanceConfigurations --cli-profile=profileName --project_id=value --instance_id=value --values.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "463b4b58-d0e8-4e2b-9560-5dea4552fde9",
  "restart_required": false
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
