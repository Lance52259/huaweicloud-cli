# DeleteProcess

This API is used to kill sessions by user, database, or session ID. 
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/process`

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
  --db_user_id
    required    string    body    Database user ID
  --database
    optional    string    body    Database name
  --process_ids.[N]
    optional    array<string>    body    Session IDs. Specify at least one parameter among **process_ids**, **user**, and **database**.
  --user
    optional    string    body    User
```

## Examples

1. Run `hcloud DAS DeleteProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS DeleteProcess --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database": "value",
    "db_user_id": "value",
    "process_ids": [
      {}
    ],
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS DeleteProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
