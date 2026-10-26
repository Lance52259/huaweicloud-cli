# DeleteTaurusDbNodeProcesses

This API is used to terminate specified user session threads on a TaurusDB node, excluding any internal session threads passed in.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/processes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID, which uniquely identifies a node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --processes.[N]
    required    array<integer>    body    **Definition**
    
    IDs of user session threads to be terminated.
    
    To obtain this value, call the API for querying user session threads on a node or run the **show processlist** command.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB DeleteTaurusDbNodeProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB DeleteTaurusDbNodeProcesses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "processes": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB DeleteTaurusDbNodeProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  processes_killed.[N]
    array<integer>    **Definition**
    
    IDs of terminated user session threads.
  processes_not_found.[N]
    array<integer>    **Definition**
    
    IDs of user session threads that were not found.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "processes_killed": [
    2075425,
    2075426
  ],
  "processes_not_found": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
