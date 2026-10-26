# ModifyFCSnapshot

Change the name and description of an ECS snapshot.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots/{{snapshot_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --snapshot_id
    required    string    path    Indicates the ID of an ECS snapshot.
  --cloud_infra_id
    required    string    query    Indicates the ID of a cloud resource pool.
  --description
    optional    string    body    Indicates the snapshot description. The value can contain 0 to 1024 characters.
  --name
    optional    string    body    Indicates the snapshot name. The value can contain 0 to 256 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyFCSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyFCSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "server_id": "value",
    "snapshot_id": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyFCSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
