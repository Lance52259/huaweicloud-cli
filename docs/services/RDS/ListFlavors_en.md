# ListFlavors

This API is used to query database specifications.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/flavors/{{database_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --database_name
    required    string    path    DB engine. Its value can be any of the following and is case-insensitive:
     **MySQL**
     **PostgreSQL**
     **SQLServer**
     **MariaDB**
  --is_serverless
    optional    string    query    Specifies whether to query serverless specifications. The value can be any of the following (case-sensitive):
    true: Serverless specifications are queried.
    false (default value): Non-serverless specifications are queried.
  --spec_code
    optional    string    query    Specification code
  --version_name
    optional    string    query    Database version. For details about how to obtain the database version, see "5.1 Querying Version Information About a DB Engine". (You can enter a minor version number.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "is_serverless": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "az_desc": {
        "az1": "availability zone one",
        "az2": "availability zone two"
      },
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "id": "2988b9cc-2aac-3a94-898c-14666702f129",
      "instance_mode": "ha",
      "ram": 2,
      "spec_code": "rds.mysql.c2.medium.ha",
      "vcpus": "1",
      "version_name": [
        "5.6",
        "5.7",
        "8.0"
      ]
    },
    {
      "az_desc": {
        "az1": "availability zone one",
        "az2": "availability zone two"
      },
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "id": "2988b9cc-2aac-3a94-898c-14666702f130",
      "instance_mode": "replica",
      "ram": 2,
      "spec_code": "rds.mysql.c2.medium.rr",
      "vcpus": "1",
      "version_name": [
        "5.6",
        "5.7",
        "8.0"
      ]
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
