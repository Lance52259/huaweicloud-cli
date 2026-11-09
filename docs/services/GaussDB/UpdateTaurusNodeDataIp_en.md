# UpdateTaurusNodeDataIp

This API is used to change the private IP address for read of a read replica.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/{{node_id}}/internal-ip`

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
    
    Node ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --internal_ip
    required    string    body    **Definition**
    
    Private IP address.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateTaurusNodeDataIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateTaurusNodeDataIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "internal_ip": "string"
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
hcloud GaussDB UpdateTaurusNodeDataIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
