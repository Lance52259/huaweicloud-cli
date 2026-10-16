# ListGaussMySqlDatabaseUser

This API is used to query database users of a TaurusDB instance.

- Service: GaussDB (GaussDB)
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
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. Run `hcloud GaussDB ListGaussMySqlDatabaseUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListGaussMySqlDatabaseUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ListGaussMySqlDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].name
    string    Database username.
  users.[N].host
    string    Host IP address.
  users.[N].comment
    string    Remarks of the database user.
  users.[N].databases.[N].name
    string    Database name.
  users.[N].databases.[N].readonly
    boolean    Whether the database is read-only.
    - **true**: read-only
    - **false**: read/write
  total_count
    integer    Total number of database users of a DB instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1,
  "users": [
    {
      "comment": "database_user_comment",
      "databases": [
        {
          "name": "test",
          "readonly": false
        }
      ],
      "host": "127.0.0.1",
      "name": "gaussdb_mysql_user1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
