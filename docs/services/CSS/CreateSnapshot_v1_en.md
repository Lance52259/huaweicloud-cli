# CreateSnapshot

This API is used to manually create a snapshot.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster for which you want to create a snapshot.
  --name
    required    string    body    Snapshot name. Enter 4 to 64 characters. Lowercase letters, digits, hyphens (-), and underscores (_) are allowed. The value must start with a letter.
  --description
    optional    string    body    Snapshot description. The value can contain up to 256 characters and cannot contain the following characters: !<>=&\"'
  --indices
    optional    string    body    Name of an index to be backed up. Multiple indexes are separated by commas (,). By default, all indexes are backed up. You can use \ * to match multiple indexes. For example, if you specify 2018-06\*, then the data of the indexes with the prefix **2018-06** will be backed up.The value can contain 0 to 1,024 characters. Uppercase letters, spaces, and the following special characters are not allowed: \"\\<|>/?
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateSnapshot/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateSnapshot/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "indices": "myindex1,myindex2",
    "name": "snapshot_001"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS CreateSnapshot/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  backup.id
    string    Snapshot ID
  backup.name
    string    Snapshot name
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "backup": {
    "id": "9dc4f5c9-33c0-45c7-9378-ae35ae350682",
    "name": "snapshot_101"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
