# CreateDatabase

This API is used to create a database in a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/database`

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
  --name
    required    string    body    Database name.The database name can contain 1 to 63 characters. Only letters, digits, and underscores (_) are allowed. It cannot start with **pg** or a digit, and cannot be the same as template database names. GaussDB template databases: postgres, template0, and template1
  --character_set
    optional    string    body    Database character set. The default value is **C**.
  --lc_collate
    optional    string    body    Database collocation. Default value: **C**.Note:For different collation rules, the execution result of a statement may be different.For example, the execution result of **select 'a'>'A';** is **false** when this parameter is set to **en_US.utf8** and is **true** when this parameter is set to **'C'**. If a database is migrated from "O" to GaussDB, this parameter needs to be set to **'C'**. You can query the supported collation rules from the **pg_collation** table.
  --lc_ctype
    optional    string    body    Classification of characters. The default value is **C**.
  --owner
    optional    string    body    Database owner. The default value is **root**. It must be different system users and must be an existing user.
    
    System users: rdsAdmin, rdsMetric, rdsBackup, and rdsRepl
  --template
    optional    string    body    Database template name. The value can only be **template0**.
```

## Examples

1. Run `hcloud GaussDBforopenGauss CreateDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateDatabase --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "character_set": "value",
    "lc_collate": "value",
    "lc_ctype": "value",
    "name": "value",
    "owner": "value",
    "template": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
