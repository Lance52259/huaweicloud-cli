# ShowDbUser

This API is used to query information of a specified database user. It does not query database user objects on an instance.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{db_user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --db_user_id
    required    string    path    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowDbUser --cli-profile=profileName --project_id=value --db_user_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  db_user.db_user_id
    string    Database user ID
  db_user.db_username
    string    Database user name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_user": {
    "db_user_id": "2e407f6b-8c09-494a-a62f-31b01439596f",
    "db_username": "root"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
