# BatchRestoreDatabase

Database level point-in-time recovery

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/batch/restore/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instances.[N].databases.[N].new_name
    required    string    body    after name
  --instances.[N].databases.[N].old_name
    required    string    body    before name
  --instances.[N].instance_id
    required    string    body    Instance ID
  --instances.[N].restore_time
    required    integer    body    restore time
  --instances.[N].is_fast_restore
    optional    boolean    body    Whether to use fast restoration. The value can be true or false.
    To set this parameter, check whether fast restoration is supported by referring to Checking Whether Fast Restoration Can Be Used for Restoring Databases or Tables (RDS for MySQL). If fast restoration is supported, but there are XA transactions in the DB instance, set this parameter to false to prevent data loss.
    If this parameter is not specified, the system determines whether to use fast restoration based on the query result of Checking Whether Fast Restoration Can Be Used for Restoring Databases or Tables (RDS for MySQL). If fast restoration is supported, but there are XA transactions in the DB instance, set this parameter to false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS BatchRestoreDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchRestoreDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instances": [
      {
        "databases": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ],
        "instance_id": "value",
        "is_fast_restore": true,
        "restore_time": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS BatchRestoreDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_result": [
    {
      "instance_id": "5d742eda6e574ff3a003191638ef8c51in01",
      "job_id": "749d6254-f4f0-4f72-aa32-876e220d2496"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
