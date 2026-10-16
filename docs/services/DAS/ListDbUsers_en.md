# ListDbUsers

This API is used to query database users registered on DAS. **db_user_id** returned by this API is required for calling other APIs (such as the API for querying instance sessions). This API does not return database user objects of an instance.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-users`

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
    optional    string    query    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --db_username
    optional    string    query    Database user name
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Offset If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. Run `hcloud DAS ListDbUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListDbUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_user_id": "value",
    "db_username": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  db_users.[N].db_user_id
    string    Database user ID
  db_users.[N].db_username
    string    Database user name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_users": [
    {
      "db_user_id": "24c0c455-1f0e-448b-acb2-6e184b4ffcfa",
      "db_username": "root"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
