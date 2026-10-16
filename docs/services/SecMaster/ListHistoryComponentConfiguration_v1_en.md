# ListHistoryComponentConfiguration

This API is used to obtain the configuration data of historical component versions.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations/versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud SecMaster ListHistoryComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
