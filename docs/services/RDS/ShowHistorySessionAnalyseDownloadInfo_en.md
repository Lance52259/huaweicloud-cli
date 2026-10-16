# ShowHistorySessionAnalyseDownloadInfo

Query the download information for history session analysis.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/history-session-analyse-upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Instance ID
  --type
    required    string    query    type。
    session    Indicates the download history session.
    wait_event    Indicates the download history wait events.
    top_sql   Indicates the top SQL in download history.
```

## Examples

```bash
hcloud RDS ShowHistorySessionAnalyseDownloadInfo --cli-profile=profileName --project_id=value --instance_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "list": [
    {
      "end_time": 1765249216000,
      "file_link": "xxx",
      "file_link_expiration_time": 1765281653734,
      "file_name": "a8e531baf4804b0a840e1b98cd146caf_topSql_download_1_20251209115539926.zip",
      "file_size": "225.0",
      "start_time": 1764869600000,
      "status": "SUCCESS",
      "workflow_id": "705bbb2d-b568-42ee-8ad7-f9b43f6780f1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
