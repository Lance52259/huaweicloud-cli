# MoveTmlogFiles

Moving TMLOG Files
Compress and move the current TMLOG file to the backup directory.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/tmlogs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter is the unique identifier of the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Must consist of English letters and digits, with a suffix of in09, and a length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --node_ids.[N]
    required    array<string>    body    Node ID of the TMLOG to be moved.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM MoveTmlogFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM MoveTmlogFiles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_ids": [
      {}
    ]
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
hcloud DDM MoveTmlogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "24xxxx04-xxxx-xxxx-xxxx-c65xxxx857c9"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
