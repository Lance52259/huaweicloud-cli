# ChangeContainerStatus

This API is used to manage the container lifecycle.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/kubernetes/{{container_name}}/container/isolate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --container_name
    required    string    path    **Definition**
    Container Name
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_id
    required    string    query    **Definition**
    Container ID
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --opr
    required    string    query    **Definition**
    Operation Type
    **Constraints**
    Mandatory
    **Range**
    - **Recover**
    - **Pause**
    - **Kill**
    - **Isolate**
    
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ChangeContainerStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeContainerStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "container_name": "value",
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "opr": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ChangeContainerStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 1 to 256 characters.
  container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 1 to 256 characters.
  success
    boolean    **Definition**
    Successful or not.
    **Range**
    - **true**: yes
    - **false**: no
  new_status
    string    **Definition**
    Status.
    **Range**
    - **Running**
    - **Terminated**
    - **Waiting**
      - **Isolated**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "container_id": "xxx",
  "container_name": "container_name_example",
  "new_status": "Running",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
