# UpdateGaussMySqlInstancePort

This API is used to change the database port of a DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/port`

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
    required    string    path    Instance ID of a tenant in a project.
  --port
    required    integer    body    Port number.
    
    Value range: 1024 to 65535, excluding 5342 to 5345, 12017, 20000, 20201, 20202, and 33062.
```

## Examples

```bash
hcloud GaussDB UpdateGaussMySqlInstancePort --cli-profile=profileName --project_id=value --instance_id=value --port=1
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
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
