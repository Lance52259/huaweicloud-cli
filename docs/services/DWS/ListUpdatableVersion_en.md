# ListUpdatableVersion

This API is used to obtain the target version to which a cluster can be upgraded.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/avail-versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --limit
    optional    integer    query    Number of items
  --offset
    optional    integer    query    Offset
  --type
    optional    string    query    upgrade type
    cluster: upgrade cluster
    hotpatch: upgrade hotpatch
```

## Examples

1. Run `hcloud DWS ListUpdatableVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListUpdatableVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DWS ListUpdatableVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of cluster upgrade paths
  items.[N].id
    string    ID of an upgrade item
  items.[N].from
    string    Source version
  items.[N].to
    string    Target version
  items.[N].status
    string    Status of the upgrade path
  items.[N].process
    string    Upgrade progress
  items.[N].start_time
    string    Start time.
  items.[N].end_time
    string    End time
  items.[N].job_id
    string    Upgrade task ID
  items.[N].failed_reason
    string    Cause of failure
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "end_time": "",
      "failed_reason": null,
      "from": "8.2.0",
      "id": "930d2820-fc17-4a42-9a50-eb695bf05e83",
      "job_id": "2c90804789bf441e0189bf4c78fd0001",
      "process": "0",
      "start_time": "2023-08-04T06:54:52",
      "status": "Update_Success",
      "to": "8.2.0.100"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
