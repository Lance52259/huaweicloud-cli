# UpdateInstanceConfiguration

This API is used to modify parameters of a specified instance.

- Service: RDS (RDS)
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
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --values.{*}
    required    string    body    Parameter values defined by users based on the default parameter templates. If this parameter is not specified, no parameter value is to be changed.
     
     - **key**: parameter name. For example, in **"max_connections":"10"**, the key is **max_connections**. If **key** is left blank, the parameter value is not to be changed. If **key** is not empty, the parameter **value** cannot be empty, either.
     - **value**: parameter value. For example, in **"max_connections":"10"**, the value is **10**.
```

## Examples

```bash
hcloud RDS UpdateInstanceConfiguration --cli-profile=profileName --project_id=value --instance_id=value --values.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restart_required": false
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
