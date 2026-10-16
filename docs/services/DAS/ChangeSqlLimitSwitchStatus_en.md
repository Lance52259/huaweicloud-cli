# ChangeSqlLimitSwitchStatus

This API is used to configure SQL Statement Concurrency Control. Only MySQL databases are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/switch`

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
  --datastore_type
    required    string    body    Database type
  --switch_status
    required    string    body    Switch status
```

## Examples

1. Run `hcloud DAS ChangeSqlLimitSwitchStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeSqlLimitSwitchStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore_type": "value",
    "switch_status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ChangeSqlLimitSwitchStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the SQL statement concurrency control task
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "15535"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
