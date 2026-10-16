# ListCloudLogResources

This API is used to list cloud log resources.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --region_id
    optional    string    query    Region ID.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. Run `hcloud SecMaster ListCloudLogResources/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCloudLogResources/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListCloudLogResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datasets.[N].alert
    boolean    Whether to trigger an alert.
  datasets.[N].allow_alert
    boolean    Whether to configure an alert.
  datasets.[N].allow_lts
    boolean    Whether to allow long-term storage.
  datasets.[N].create_time
    integer    Creation time, which is a timestamp in milliseconds.
  datasets.[N].domain_id
    string    Tenant ID, which uniquely identifies a tenant.
  datasets.[N].enable
    string    Enabling status. For example, **active** indicates that the rule is enabled.
  datasets.[N].project_id
    string    Project ID, which is unique.
  datasets.[N].region
    boolean    Whether the data is region-level data.
  datasets.[N].region_id
    string    Region ID, which indicates the current region.
  datasets.[N].success
    boolean    Whether the operation is successful.
  datasets.[N].total
    integer    Total number of records.
  datasets.[N].update_time
    integer    Update time, which is a timestamp in milliseconds.
  datasets.[N].workspace_id
    string    Workspace ID, which uniquely identifies a workspace.
  exist
    boolean    Whether the resource exists.
  workspaces.[N]
    array<string>    Workspace list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datasets": [
    {
      "alert": false,
      "allow_alert": false,
      "allow_lts": false,
      "create_time": 1709609921316,
      "domain_id": "0996e744f600f3180f34c014f001b7c0",
      "enable": "active",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "region": false,
      "region_id": "region_c",
      "success": false,
      "total": 0,
      "update_time": 1714373922820,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ],
  "exist": true,
  "workspaces": [
    "abc"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
