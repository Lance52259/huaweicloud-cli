# ListUpdatableVersion

This API is used to obtain the target version to which a cluster can be upgraded.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/avail-versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListUpdatableVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListUpdatableVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListUpdatableVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
