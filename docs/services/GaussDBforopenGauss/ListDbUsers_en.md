# ListDbUsers

This API is used to query details about database users for a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-users`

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
  --limit
    optional    integer    query    Number of records displayed on each page. Value range: **1** to **100**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDbUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDbUsers --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].name
    string    Account name.
  users.[N].attribute.rolsuper
    boolean    Whether a user has the super user permission. The value can be **true** or **false**.
  users.[N].attribute.rolinherit
    boolean    Whether a user automatically inherits the permissions of the role to which the user belongs. The value can be **true** or **false**.
  users.[N].attribute.rolcreaterole
    boolean    Whether a user can create other sub-users. The value can be **true** or **false**.
  users.[N].attribute.rolcreatedb
    boolean    Whether a user can create a database. The value can be **true** or **false**.
  users.[N].attribute.rolcanlogin
    boolean    Whether a user can log in to the database. The value can be **true** or **false**.
  users.[N].attribute.rolconnlimit
    integer    Maximum number of concurrent connections to a DB instance. The value **-1** means no limit.
  users.[N].attribute.rolreplication
    boolean    Whether a user is a replication role. The value can be **true** or **false**.
  users.[N].attribute.rolbypassrls
    boolean    Whether a user bypasses each row-level security policy. The value can be **true** or **false**.
  users.[N].attribute.rolpassworddeadline
    string    Time when a user password expires.
  users.[N].memberof
    string    Default permissions of a user.
  users.[N].lock_status
    boolean    Whether the user is locked. The value can be **true** or **false**.
  total_count
    integer    Total number of database users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "attribute": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds"
    },
    {
      "attribute": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds001"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
