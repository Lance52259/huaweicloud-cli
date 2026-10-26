# ListStorageAssignment

Queries personal storage directories.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/persistent-storages/actions/list-attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --claim_mode
    required    string    query    Storage claim type. If **claim_mode** is set to **share**, **storage_claim_id** is mandatory.
    **USER**: user directory
    **SHARE**: shared directory
  --storage_id
    required    string    query    WKS storage ID.
  --attach
    optional    string    query    Member.
  --attach_type
    optional    string    query    Associated object type.
    **USER**: user
    **USER_GROUP**: user group
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Query offset.
  --storage_claim_id
    optional    string    query    WKS storage directory declaration ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListStorageAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListStorageAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "attach": "value",
    "attach_type": "value",
    "claim_mode": "value",
    "limit": 1,
    "offset": 1,
    "storage_claim_id": "value",
    "storage_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListStorageAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N]
    array<string>    Object associated with the storage declaration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "attachment": {
        "attach": "USER001***@local.com",
        "attach_type": "USER"
      },
      "claim_mode": "SHARE",
      "delimiter": "/",
      "folder_path": "shares/video/",
      "policy_statement": {
        "actions": [
          "GetObject"
        ],
        "policy_statement_id": "xxxxx-xxx-xx"
      },
      "storage_claim_id": 544959151881584640,
      "storage_metadata": {
        "export_location": "https://sfs3.cn-north-xx.myhuaweicloud.com:443",
        "name": "sfs-tmp",
        "region": "cn-north-5",
        "storage_class": "sfs",
        "storage_handle": "sfs-tmp"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
