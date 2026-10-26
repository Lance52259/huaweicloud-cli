# ListBackups

Get backup list

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_name
    optional    string    query    backup name
  --instance_id
    optional    string    query    instance id
  --instance_name
    optional    string    query    instance nam
  --limit
    optional    integer    query    Pagination parameters, number of items per page
  --offset
    optional    integer    query    index position, offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListBackups --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups
    array    Backup Info
  backups.backup_type
    string    backup type
  backups.created
    string    created
  backups.description
    string    description
  backups.file_size
    number    file size
  backups.id
    string    Backup ID
  backups.instance_id
    string    instance id
  backups.instance_name
    string    instance name
  backups.instance_status
    string    instance status
  backups.name
    string    Backup name
  backups.status
    string    status
  backups.updated
    string    updated
  limit
    integer    limit
  offset
    integer    offset
  total
    integer    total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "backup_type": "string",
      "created": "string",
      "description": "string",
      "file_size": 0,
      "id": "string",
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "name": "string",
      "status": "string",
      "updated": "string"
    }
  ],
  "limit": 0,
  "offset": 0,
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
