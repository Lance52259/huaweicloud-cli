# ListEnvMonitorItem

This API is used to query the monitoring item list.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/monitor-item-mgr/get-env-monitor-item-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --env_id
    required    integer    body    Environment ID.
  --page
    required    integer    body    Page number.
  --page_size
    optional    integer    body    Number of records on each page.
```

## Examples

1. Run `hcloud APM ListEnvMonitorItem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListEnvMonitorItem --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "env_id": 1,
    "page": 1,
    "page_size": 1
  }
}
```

```bash
hcloud APM ListEnvMonitorItem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "monitor_item_list": [
    {
      "collect_interval": 60,
      "collector_id": 61,
      "collector_name": "Thread",
      "config_change_time": "2022-05-28 20:35:13",
      "config_change_user_id": null,
      "config_change_user_name": null,
      "disabled": false,
      "display_name": "Thread",
      "env_id": 913,
      "id": 55150,
      "status_change_time": null,
      "status_change_user_id": null,
      "status_change_user_name": null
    },
    {
      "collect_interval": 60,
      "collector_id": 74,
      "collector_name": "HttpClient",
      "config_change_time": "2024-05-31 15:04:31",
      "config_change_user_id": "7df6775cd82b4963a1837368cbbe5a07",
      "config_change_user_name": "paas_aom_apm",
      "disabled": false,
      "display_name": "HttpClient monitoring",
      "env_id": 913,
      "id": 32788,
      "status_change_time": "2023-07-24 10:07:55",
      "status_change_user_id": "7df6775cd82b4963a1837368cbbe5a07",
      "status_change_user_name": "paas_aom_apm"
    }
  ],
  "total_count": 2,
  "total_page": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
