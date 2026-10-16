# UpdateMultiTenant

This API is used to enable or disable multi-tenancy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/multi-tenant`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --multi_tenant_switch
    required    boolean    body    Whether to enable multi-tenancy for an instance.
    - **true**: Multi-tenancy is enabled.
    - **false**: Multi-tenancy is disabled.
```

## Examples

```bash
hcloud GaussDB UpdateMultiTenant --cli-profile=profileName --project_id=value --instance_id=value --multi_tenant_switch=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for enabling or disabling multi-tenancy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "aef6a470-fb63-4d5b-b644-12ead7e019b3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
