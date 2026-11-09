# Restore2Exist

Restore to Exist

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/recovery`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --data_node_relations.[N].source_instance_id
    required    string    body    source instance id
  --data_node_relations.[N].target_instance_id
    required    string    body    target instance id
  --source.restore_time
    required    number    body    restore time
  --target.instance_id
    required    string    body    instance id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM Restore2Exist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM Restore2Exist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_node_relations": [
      {
        "source_instance_id": "string",
        "target_instance_id": "string"
      }
    ],
    "source": {
      "restore_time": 0
    },
    "target": {
      "instance_id": "string"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM Restore2Exist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Parameter Explanation**:
    
    workflow ID.
    
    **Parameter Range**:
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "0b063c71-364f-4012-95c9-576dfedf350"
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
