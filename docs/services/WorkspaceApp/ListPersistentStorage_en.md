# ListPersistentStorage

Queries the WKS storage.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/persistent-storages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --name
    optional    string    query    Queries the name (fuzzy match).
  --offset
    optional    integer    query    Query offset.
  --storage_id
    optional    string    query    WKS storage ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListPersistentStorage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListPersistentStorage --skeleton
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
    "name": "value",
    "offset": 1,
    "storage_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListPersistentStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    WKS storage ID.
  items.[N].name
    string    Name.
  items.[N].storage_metadata.storage_handle
    string    SFS file system name.
  items.[N].storage_metadata.storage_class
    string    Storage type.
    **sfs**: SFS 3.0 storage
  items.[N].storage_metadata.name
    string    Name.
  items.[N].storage_metadata.region
    string    Region.
  items.[N].storage_metadata.export_location
    string    URL: **protocol://[bucket-name].sfs3.[region-name].myhuaweicloud.com:port**.
  items.[N].create_time
    string    Creation time.
  items.[N].user_claim_count
    integer    Number of personal directory statements.
  items.[N].share_claim_count
    integer    Number of shared directory declarations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "create_time": "2023-06-08T07:08:09.412Z",
      "id": "94b8e5c7-008f-40d7-b59a-084de3638286",
      "name": "user-file-persistent",
      "share_claim_count": 0,
      "storage_metadata": {
        "export_location": "https://sfs3.cn-****myhuaweicloud.com:443",
        "name": "sfs-tmp",
        "region": "cn-north-5",
        "storage_class": "sfs",
        "storage_handle": "sfs-tmp"
      },
      "user_claim_count": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
