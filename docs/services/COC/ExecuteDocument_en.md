# ExecuteDocument

Executing a Custom Job

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/documents/{{document_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --document_id
    required    string    path    -
  --description
    optional    string    body    Execution Description
  --document_type
    optional    string    body    Type of Job Executed
  --parameters.[N].key
    optional    string    body    Specifies the key of a parameter
  --parameters.[N].value
    optional    string    body    Parameter value
  --sys_tags.[N].key
    optional    string    body    Indicates the key of the system tag
  --sys_tags.[N].value
    optional    string    body    Indicates the value of the system tag
  --target_parameter_name
    optional    string    body    Indicates the parameter name of the object to be executed in batch in rate control mode
  --targets.[N].key
    optional    string    body    Dimension of the instantiation execution target. The options are InstanceValues and BatchValues
  --targets.[N].values.[N]
    optional    array<string>    body    Specifies the target instance to be executed based on the global parameter specified by target_parameter_name
  --version
    optional    string    body    Job Version Number,If this parameter is not transferred, the latest version is used by default
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ExecuteDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ExecuteDocument --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "document_type": "PRIVATE",
    "parameters": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "target_parameter_name": "string",
    "targets": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "version": "string"
  },
  "path": {
    "document_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ExecuteDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ticket ID returned by the system when a job is executed.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "EX20250701210145012xxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
