# UpdateComponentConfiguration

This API is used to save component configuration.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --component_id
    required    string    path    Component ID.
  --workspace_id
    required    string    path    Workspace ID.
  --configuration.[N].config_status
    optional    string    body    **Definition**
    Node deployment status.
    - **UN_SAVED**: to be saved
    - **SAVE_AND_UN_APPLY**: to be applied
    - **MOVE_AND_UN_APPLY**: to be removed
    - **APPLYING**: being applied
    - **FAIL_APPLY**: failed to be applied
    - **APPLIED**: applied
    
    **Constraints**
    N/A
    **Range**
    - **UN_SAVED**
    - **SAVE_AND_UN_APPLY**
    - **MOVE_AND_UN_APPLY**
    - **APPLYING**
    - **FAIL_APPLY**
    - **APPLIED**
    
    **Default Value**
    N/A
  --configuration.[N].list.[N].file_name
    optional    string    body    File name.
  --configuration.[N].list.[N].file_type
    optional    string    body    **Definition**
    File type.
    - **JVM** JVM configuration file type.
    - **LOG4J2**: Log4j2 log configuration file type
    - **YML**: YAML configuration file type
    
    **Constraints**
    N/A
    **Range**
    - **JVM**
    - **LOG4J2**
    - **YML**
    
    **Default Value**
    N/A
  --configuration.[N].list.[N].node_id
    optional    string    body    Node ID.
  --configuration.[N].list.[N].param.{*}
    optional    string    body    Parameter.
  --configuration.[N].list.[N].type
    optional    string    body    **Definition**
    Configuration type.
    - **HISTORY**: historical versions
    - **CURRENT_SAVE**: currently saved
    - **CURRENT_APPLY**: currently applied
    
    **Constraints**
    N/A
    **Range**
    - **HISTORY**
    - **CURRENT_SAVE**
    - **CURRENT_APPLY**
    
    **Default Value**
    N/A
  --configuration.[N].node_id
    optional    string    body    Node ID.
  --configuration.[N].node_name
    optional    string    body    Node name.
  --configuration.[N].specification
    optional    string    body    Specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateComponentConfiguration/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateComponentConfiguration/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": [
      {
        "config_status": "UN_SAVED",
        "list": [
          {
            "file_name": "string",
            "file_type": "JVM",
            "node_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
            "param": {
              "{*}": "value"
            },
            "type": "HISTORY"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_name": "string",
        "specification": "string"
      }
    ]
  },
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Result details.
  result
    string    Result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
