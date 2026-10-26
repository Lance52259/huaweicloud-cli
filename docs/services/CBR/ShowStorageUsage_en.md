# ShowStorageUsage

This API is used to query capacity statistics.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/storage_usage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried
  --offset
    optional    integer    query    Offset value
  --resource_id
    optional    string    query    Filtering based on the backup object ID is supported.
  --resource_type
    optional    string    query    Filtering based on the backup object type is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ShowStorageUsage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ShowStorageUsage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ShowStorageUsage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_count
    integer    Number of resources that meet the filter criteria
  storage_usage.[N].backup_count
    integer    Number of backups
  storage_usage.[N].backup_size
    integer    Backup capacity
  storage_usage.[N].resource_id
    string    Resource ID
  storage_usage.[N].resource_name
    string    Resource name
  storage_usage.[N].resource_type
    string    Resource type
  storage_usage.[N].backup_size_multiaz
    integer    Multiple-AZ backup size
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_count": 1,
  "storage_usage": [
    {
      "backup_count": 1,
      "backup_size": 0,
      "backup_size_multiaz": 0,
      "resource_id": "89d466e5-b7f9-4e45-807a-d5f17f44fc84",
      "resource_name": "ECS_name",
      "resource_type": "OS::Nova::Server"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
