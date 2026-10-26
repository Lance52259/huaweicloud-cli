# ListCloudStorage

Queries cloud storage.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-storages`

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
    optional    string    query    Cloud storage ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListCloudStorage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListCloudStorage --skeleton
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
hcloud WorkspaceApp ListCloudStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Cloud storage ID.
  items.[N].name
    string    Cloud storage name.
  items.[N].project_config_id
    string    Cloud storage ID.
  items.[N].cluster_group_id
    string    SFS cluster ID.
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
      "project_config_id": "111ed8f4-2223-4b04-a4d1-12345a2f30d8",
      "share_claim_count": 0,
      "user_claim_count": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
