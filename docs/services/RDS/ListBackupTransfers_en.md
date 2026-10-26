# ListBackupTransfers

Querying Transfer Tasks

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/transfer-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --begin_time
    optional    integer    query    Start timestamp
  --end_time
    optional    integer    query    End timestamp
  --filter_content
    optional    string    query    Filter keywords
  --filter_field
    optional    string    query    Filter fields
  --limit
    optional    integer    query    Number of records to be queried
  --offset
    optional    integer    query    Query page index
  --order_field
    optional    string    query    Sorting field
  --order_rule
    optional    string    query    Sorting rule
  --transfer_type
    optional    string    query    Type of transfer tasks，default is manual
    manual:Manual transfer task
    auto:Auto transfer task
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListBackupTransfers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListBackupTransfers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "filter_content": "value",
    "filter_field": "value",
    "limit": 1,
    "offset": 1,
    "order_field": "value",
    "order_rule": "value",
    "transfer_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListBackupTransfers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 3,
  "transfer_list": [
    {
      "begin_time": 1741171386518,
      "destination": "obs-4144",
      "end_time": 1741171389039,
      "file_name": "test/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    },
    {
      "begin_time": 1741171082762,
      "destination": "obs-rdstest1",
      "end_time": 1741171087592,
      "file_name": "0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    },
    {
      "begin_time": 1741166966484,
      "destination": "obs-rdstest1",
      "end_time": 1741166970807,
      "file_name": "0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp/0cf6f193231e41feac6deabbf6620274_9addef3bcf264a8a82e710d62b3f1439in01_Db_38e7f95bc332408e9b4d6409fc28f9a0br01_20250305072659001_20250305072705879_2c6b7a6bd85b4a4596673e37acc732deno01_xbcloud_.qp",
      "id": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "instance_id": "9addef3bcf264a8a82e710d62b3f1439in01",
      "name": "mysql-local-adf1-20250305072705950",
      "size": 3607.899415,
      "status": "Completed"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
