# ModifyGaussMysqlDns

This API is used to change a private domain name.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/dns`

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
    required    string    path    Instance ID.
  --dns_name
    required    string    body    Prefix of the new domain name. The value can contain 8 to 63 characters. Only lowercase letters and digits are allowed.
```

## Examples

```bash
hcloud GaussDB ModifyGaussMysqlDns --cli-profile=profileName --project_id=value --instance_id=value --dns_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "d5169969-e391-482a-9755-042b2d83ed17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
