# RestoreSnapshot

This API is used to manually restore a snapshot.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/{{snapshot_id}}/restore`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose snapshot you want to restore.
  --snapshot_id
    required    string    path    Snapshot ID.
  --target_cluster
    required    string    body    ID of the cluster that a snapshot is to be restored to.
  --indices
    optional    string    body    Name of an index to be restored. Multiple indexes are separated by commas (,). By default, all indexes are restored. You can use \ * to match multiple indexes. For example, if you specify 2018-06\*, then the data of the indexes with the prefix **2018-06** will be restored.The value can contain 0 to 1,024 characters. Uppercase letters, spaces, and the following special characters are not allowed: \"\\<|>/?
  --rename_pattern
    optional    string    body    Rule for defining the indexes to be restored. The value contains a maximum of 1,024 characters. Indexes that match this rule will be restored. The filtering condition must be a regular expression.
    
    The value can contain 0 to 1,024 characters. Uppercase letters, spaces, and the following special characters are not allowed: \"\\<|>/?
    
    This parameter takes effect only when both **renameReplacement** and **renamePattern** are set.
  --rename_replacement
    optional    string    body    Rule for renaming an index. The value can contain 0 to 1,024 characters. Uppercase letters, spaces, and the following special characters are not allowed: \"\\<|>/? For example, **restored_index_$1** indicates adding the **restored_** prefix to the names of all the restored indexes.This parameter takes effect only when both **renameReplacement** and **renamePattern** are set.
  --replace_exist_indices
    optional    boolean    body    Replace an existing index.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS RestoreSnapshot/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS RestoreSnapshot/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "indices": "myindex1,myindex2",
    "rename_pattern": "string",
    "rename_replacement": "string",
    "replace_exist_indices": true,
    "target_cluster": "ea244205-d641-45d9-9dcb-ab2236bcd07e"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS RestoreSnapshot/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
