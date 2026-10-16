# UpdateDbUser

This API is used to change the username and password for a registered database user. This API does not change the user name and password of database user objects on an instance. Ensure that the username and password you entered are valid and correct.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{db_user_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --db_user_id
    required    string    path    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --instance_id
    required    string    path    Instance ID
  --db_user_password
    required    string    body    Password of the database user
  --db_username
    required    string    body    Database user name
```

## Examples

1. Run `hcloud DAS UpdateDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateDbUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_user_password": "value",
    "db_username": "value"
  },
  "path": {
    "db_user_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS UpdateDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Modification result. If the modification is successful, **OK** is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "OK"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
