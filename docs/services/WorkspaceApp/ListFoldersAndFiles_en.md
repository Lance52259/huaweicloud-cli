# ListFoldersAndFiles

Queries folders and files in a specified directory.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-storages/actions/list-folder-files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --folder_url
    required    string    query    Folder path to be queried.
  --user_name
    required    string    query    Username.
  --cloud_storage_assignment_id
    optional    string    query    ID of a personal folder. (If a user has multiple folders and the personal folder ID is not specified, the file system that is created earliest is selected for file query.)
  --limit
    optional    integer    query    Maximum number of file systems to be listed. The returned file system list is sorted in alphabetical order. The default value is **1000**.
  --marker
    optional    string    query    Identifier from which the file list is returned in alphabetical order by file name.
```

## Examples

1. Run `hcloud WorkspaceApp ListFoldersAndFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListFoldersAndFiles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_storage_assignment_id": "value",
    "folder_url": "value",
    "limit": 1,
    "marker": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListFoldersAndFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  location
    string    Code of the region where the file system is located.
  prefix
    string    Prefix of the absolute path of the file name.
  files.[N].file_name
    string    File name.
  files.[N].size
    integer    File size.
  files.[N].content_type
    string    MIME type of a file.
  folders.[N].prefix
    string    Folder name.
  folders.[N].inode_no
    integer    File inode.
  marker
    string    Start position of the files in the current listing. This parameter is left blank by default.
  next_marker
    string    Start position of the next listing request. This parameter is left blank by default.
  max_keys
    integer    Maximum number of files that can be returned in the current listing. In other listing responses, the smaller one of the input value and the default value is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
