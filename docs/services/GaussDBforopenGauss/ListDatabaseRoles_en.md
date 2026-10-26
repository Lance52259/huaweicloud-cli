# ListDatabaseRoles

This API is used to query database roles for a specified instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/db-role`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records displayed per page.
    **Constraints**:
    N/A
    **Range**:
    [1, 100]
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Offset for pagination. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 11th to 20th data records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDatabaseRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabaseRoles --skeleton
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
hcloud GaussDBforopenGauss ListDatabaseRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  roles.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].memberof
    string    **Definition**:
    Default permissions of the user/role.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].lock_status
    boolean    **Definition**:
    Whether the user/role is locked.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolsuper
    boolean    **Definition**:
    Whether the user/role has administrator permissions.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolinherit
    boolean    **Definition**:
    Whether the user/role automatically inherits the permissions of its parent role.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolcreaterole
    boolean    **Definition**:
    Whether the user/role can create other users/roles.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolcreatedb
    boolean    **Definition**:
    Whether the user/role can create databases.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolcanlogin
    boolean    **Definition**:
    Whether the user/role can log in to the database.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolconnlimit
    integer    **Definition**:
    Maximum number of concurrent connections to the instance for the user/role. The value -1 indicates no limit.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolreplication
    boolean    **Definition**:
    Whether the user/role is a replication role.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolbypassrls
    boolean    **Definition**:
    Whether the user/role bypasses each row-level security policy.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roles.[N].attribute.rolpassworddeadline
    string    **Definition**:
    Password expiration time of the user/role.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "attribute": {
        "rolbypassrls": true,
        "rolcanlogin": true,
        "rolconnlimit": 1000,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolpassworddeadline": "",
        "rolreplication": true,
        "rolsuper": true
      },
      "lock_status": "root",
      "memberof": "utf8",
      "name": "rds-test"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
