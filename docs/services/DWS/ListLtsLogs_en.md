# ListLtsLogs

This API is used to obtain the LTS log list.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/lts-logs`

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
    optional    integer    query    Number of records to be queried
  --offset
    optional    integer    query    Offset
```

## Examples

```bash
hcloud DWS ListLtsLogs --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_status
    string    Whether the log function is enabled. Options: OPEN, CLOSE, DELETE
  lts_access_list.[N].status
    string    Configuration status. Options: OPEN, CLOSE, ARCHIVED
  lts_access_list.[N].id
    string    Log ID
  lts_access_list.[N].log_type
    string    Log type
  lts_access_list.[N].log_desc
    string    Log description
  lts_access_list.[N].access_url
    string    URL for accessing LTS logs
  lts_access_list.[N].report_interval
    integer    Log reporting interval in seconds. Only returned when status is OPEN.
  lts_access_list.[N].max_report_size
    integer    Maximum size of a single report in bytes. Only returned when status is OPEN.
  count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_status": "OPEN",
  "count": 2,
  "lts_access_list": [
    {
      "access_url": "/lts/?region=cn-north-7\u0026locale=#/cts/logEventsLeftMenu/events?groupId=b6680a92-e14f-4a7d-b669-4f702db806f7\u0026groupName=s-5\u0026topicId=1a9fe6d0-d383-4d58-adb6-2c26d229944e\u0026topicName=messages\u0026epsId=0",
      "id": "c0c4e5f2-9b2a-4b47-a649-baf40b33e2e0",
      "log_desc": "operating system messages log",
      "log_type": "messages",
      "status": "OPEN"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
