# AllowDbPrivileges

This API is used to configure permissions of a database account for a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-privilege`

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
  --db_name
    required    string    body    Database name.The value contains 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with **pg** or a digit, and must be different from GaussDB template database names.GaussDB template databases: postgres, template0, and template1
  --users.[N].name
    required    string    body    Username of the database account.The database account name contains 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with **pg** or a digit and must be different from the system usernames.System users: rdsAdmin, rdsMetric, rdsBackup, and rdsRepl
  --users.[N].readonly
    required    boolean    body    Permissions of the database account.
    **true**: read only
    **false**: read/write
  --users.[N].schema_name
    required    string    body    Schema name.The value cannot be empty and contains 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with **pg** or a digit, and must be different from GaussDB template database names and existing schema names.GaussDB template databases: postgres, template0, and template1. Existing schemas: public and information_schema.
```

## Examples

1. Run `hcloud GaussDBforopenGauss AllowDbPrivileges --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss AllowDbPrivileges --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_name": "value",
    "users": [
      {
        "name": "value",
        "readonly": true,
        "schema_name": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss AllowDbPrivileges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
