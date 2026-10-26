# ListCloudStorageAssignment

Queries personal folders.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-storages/actions/list-folders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --claim_mode
    required    string    query    Storage declaration type. Currently, only **USER** is supported.
    * **USER**: Personal folder
    * **SHARE**: Shared folder
  --storage_id
    required    string    query    WKS storage ID.
  --attach
    optional    string    query    Name of an assigned user or user group. This parameter does not take effect when **attach_names** is transferred.
  --attach_names
    optional    array<string>    query    Name of an assigned user or user group.
  --capacity_filter
    optional    string    query    Whether to query capacity:
    - **true**: yes
    - **false**: no
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Query offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListCloudStorageAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListCloudStorageAssignment --skeleton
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
    "attach_names": [
      "value1"
    ],
    "capacity_filter": "value",
    "claim_mode": "value",
    "limit": 1,
    "offset": 1,
    "storage_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListCloudStorageAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].cloud_storage_assignment_id
    string    ID.
  items.[N].attach_name
    string    Username.
  items.[N].used_quota
    integer    Used capacity (unit: B).
  items.[N].quota
    integer    Total capacity (unit: B).
  items.[N].create_time
    string    Creation time.
  items.[N].action_put
    boolean    Permission of cloud storage on local devices for upload:
    **true**: allowed
    **false**: not allowed
  items.[N].action_get
    boolean    Permission of cloud storage on local devices for download:
    **true**: allowed
    **false**: not allowed
  items.[N].roam_action_put
    boolean    Permission of cloud storage on cloud desktops/cloud applications for upload:
    **true**: allowed
    **false**: not allowed
  items.[N].roam_action_get
    boolean    Permission of cloud storage on cloud desktops/cloud applications for download:
    **true**: allowed
    **false**: not allowed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {}
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
