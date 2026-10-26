# ShowStarRocksDatabaseUser

This API is used to query database accounts of a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --limit
    required    integer    query    Number of records to be queried. The value must be a positive integer ranging from 1 to 100.
  --offset
    required    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
  --user_name
    optional    string    query    Database account.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowStarRocksDatabaseUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowStarRocksDatabaseUser --skeleton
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
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowStarRocksDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_details.[N].user_name
    string    Username of the database account.
  user_details.[N].data_bases.[N]
    array<string>    Authorized databases.
  user_details.[N].dml
    integer    DML permissions.
    - **0**: read/write permission
    - **1**: read-only permission
    - **2**: read-only and configuration permissions
    - **3**: read/write and configuration permissions
  user_details.[N].ddl
    integer    Whether DDL permissions are granted.
    - **0**: DDL permissions are not granted.
    - **1**: DDL permissions are granted.
  total_count
    integer    Number of database accounts.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "user_details": [
    {
      "databases": [
        "*"
      ],
      "ddl": 0,
      "dml": 2,
      "user_name": "root"
    },
    {
      "databases": [
        "*"
      ],
      "ddl": 0,
      "dml": 2,
      "user_name": "user_test"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
