# ListUpdateRecord

This API is used to obtain the upgrade records of the current cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/records`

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
    optional    integer    query    Number of records
  --offset
    optional    integer    query    Offset
```

## Examples

```bash
hcloud DWS ListUpdateRecord --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of cluster upgrade records
  records.[N].item_id
    string    Upgrade project ID
  records.[N].status
    string    Upgrade status
  records.[N].record_type
    string    Upgrade type
  records.[N].from_version
    string    Source version
  records.[N].to_version
    string    Target version
  records.[N].start_time
    string    Start time
  records.[N].end_time
    string    End time
  records.[N].job_id
    string    Upgrade task ID
  records.[N].failed_reason
    string    Cause of failure
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "end_time": "2023-08-04T06:54:59",
      "failed_reason": null,
      "from_version": "8.2.0",
      "item_id": "930d2820-fc17-4a42-9a50-eb695bf05e83",
      "job_id": "2c90804789bf441e0189bf4c78fd0001",
      "record_type": "update-cluster",
      "start_time": "2023-08-04T06:46:46",
      "status": "UpdateCompleted_Success",
      "to_version": "8.2.0.100"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
