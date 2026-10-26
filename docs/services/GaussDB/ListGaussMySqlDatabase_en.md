# ListGaussMySqlDatabase

This API is used to query databases of a TaurusDB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --charset
    optional    string    query    Database character set, for example, **utf8mb4** or **gbk**.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --name
    optional    string    query    Database name.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListGaussMySqlDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListGaussMySqlDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "charset": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListGaussMySqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].name
    string    Database name.
  databases.[N].charset
    string    Database character set, for example, **utf8mb4** or **gbk**.
  databases.[N].comment
    string    Database remarks
  databases.[N].users.[N].name
    string    Database username.
  databases.[N].users.[N].host
    string    Host IP address.
  databases.[N].users.[N].readonly
    boolean    Whether the database is read-only.
    - **true**: read-only
    - **false**: read/write
  total_count
    integer    Total number of databases.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "charset": "utf8mb4",
      "comment": "database_comment",
      "name": "test",
      "users": [
        {
          "host": "127.0.0.1",
          "name": "gaussdb_mysql_user1",
          "readonly": false
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
