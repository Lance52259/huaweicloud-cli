# UpdateInstanceName

This API is used to change a DB instance name.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --name
    required    string    body    Instance name. Instances of the same type can have same names under the same tenant.
    The value can consist of 4 to 64 characters and starts with a letter. It is case-sensitive and contains only letters, digits, hyphens (-), and underscores (_).
```

## Examples

```bash
hcloud GaussDBforopenGauss UpdateInstanceName --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID for changing an instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
