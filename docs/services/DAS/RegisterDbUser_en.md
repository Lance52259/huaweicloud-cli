# RegisterDbUser

This API is used to register the database username and password with the DAS system. A database user ID will be returned in response and is required for calling other APIs, such as the API for querying instance sessions. The database password is encrypted and used for DAS API calls only. This API does not create database user objects on an instance. Ensure that the username and password you entered are valid and correct.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-users`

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
    required    string    body    Database type. The value is **MySQL**.
  --db_user_password
    required    string    body    Password of the database user
  --db_username
    required    string    body    Database user name
```

## Examples

1. Run `hcloud DAS RegisterDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS RegisterDbUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore_type": "value",
    "db_user_password": "value",
    "db_username": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS RegisterDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  db_user_id
    string    Database user ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_user_id": "2e407f6b-8c09-494a-a62f-31b01439596f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
