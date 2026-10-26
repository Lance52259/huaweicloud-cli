# ListShareBackups

Querying a Shared Backup List

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/share-backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_name
    optional    string    query    Backup name.
  --instance_id
    optional    string    query    Instance ID.
  --instance_name
    optional    string    query    Specifies the instance name.
  --limit
    optional    string    query    Number of query records. The default value is 100. The value cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    string    query    Index position and offset. The query starts after the offset of the first data record. The default value is 0. (If the offset is 0, the query starts from the first data record.) The value must be a number and cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListShareBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListShareBackups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_name": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListShareBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "backup_method": "Physics,",
      "begin_time": "1671525796958,",
      "datastore": [
        {
          "type": "postgresql,",
          "version": 11.16
        }
      ],
      "end_time": "1671526030579,",
      "id": "1a46f915495347099b354ccf7324dec7br03",
      "instance_id": "d63811fb21484c76a56df05e61b12f73in03,",
      "instance_name": "xxxx.xxx,",
      "instance_status": "deleted,",
      "name": "xxxx.xxx",
      "size": "5133.503907,",
      "status": "COMPLETED,",
      "user_name": "xxxx.xxx"
    }
  ],
  "total": 1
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
