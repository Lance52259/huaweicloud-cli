# ListHistoryComponentConfiguration

This API is used to obtain the configuration data of historical component versions.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations/versions`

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
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of lists.
  records.[N].configuration_status
    string    Node configuration status. The options are as follows: **UN_SAVED**: The node has not been saved; **SAVE_AND_UN_DEPLOY**: The node has been saved but not deployed; **DEPLOYING**: The not is being deployed.
    **MOVE_AND_UN_DEPLOY**: removed and not applied; **FAIL_DEPLOY**: deployment failed; **DEPLOYED**: deployed
  records.[N].list.[N].configuration_id
    string    id
  records.[N].list.[N].file_name
    string    File name.
  records.[N].list.[N].file_type
    string    File type.
  records.[N].list.[N].node_id
    string    Node ID.
  records.[N].list.[N].param
    string    Parameter.
  records.[N].list.[N].type
    string    Type.
  records.[N].list.[N].version
    string    Version.
  records.[N].node_id
    string    Node ID.
  records.[N].node_name
    string    Node name.
  records.[N].node_status
    string    Node status. **NORMAL**: normal; **ANOMALIES**: abnormal; **FAULTS**: faulty; **LOST_CONTACT**: disconnected.
  records.[N].specification
    string    Node specifications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
