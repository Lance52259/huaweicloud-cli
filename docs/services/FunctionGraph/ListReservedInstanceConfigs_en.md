# ListReservedInstanceConfigs

This API is used to query reserved instances of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/reservedinstanceconfigs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    optional    string    query    Function URN. For details, see the function model descriptions.
  --limit
    optional    string    query    Maximum number of items to return in a request.
  --marker
    optional    string    query    Final record queried last time. Default value: 0.
```

## Examples

```bash
hcloud FunctionGraph ListReservedInstanceConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  reserved_instances.[N].function_urn
    string    Function URN.
  reserved_instances.[N].qualifier_type
    string    Limiting type. Options: version and alias.
  reserved_instances.[N].qualifier_name
    string    Limit value.
  reserved_instances.[N].min_count
    integer    Number of reserved instances.
  reserved_instances.[N].idle_mode
    boolean    Whether to enable idle mode.
  reserved_instances.[N].tactics_config.cron_configs.[N].name
    string    Scheduled configuration name.
  reserved_instances.[N].tactics_config.cron_configs.[N].cron
    string    Cron expression.
  reserved_instances.[N].tactics_config.cron_configs.[N].count
    integer    Number of started reserved instances.
  reserved_instances.[N].tactics_config.cron_configs.[N].start_time
    integer    Start time.
  reserved_instances.[N].tactics_config.cron_configs.[N].expired_time
    integer    Expiry time.
  reserved_instances.[N].tactics_config.metric_configs.[N].name
    string    Flow control configuration name.
  reserved_instances.[N].tactics_config.metric_configs.[N].type
    string    Flow control type. Currently, only reserved instance utilization is supported.
  reserved_instances.[N].tactics_config.metric_configs.[N].threshold
    integer    Flow control threshold.
  reserved_instances.[N].tactics_config.metric_configs.[N].min
    integer    Minimum value.
  page_info.next_marker
    integer    Next read location.
  page_info.previous_marker
    integer    Previous read location.
  page_info.current_count
    integer    Number of items on the current page.
  count
    integer    Number of functions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "page_info": {
    "current_count": 1,
    "next_marker": 1,
    "previous_marker": 0
  },
  "reserved_instances": [
    {
      "function_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:xxxxx:latest",
      "idle_mode": false,
      "min_count": 10,
      "qualifier_name": "latest",
      "qualifier_type": "version",
      "tactics_config": {
        "cron_configs": [
          {
            "count": 15,
            "cron": "0 1 * * * *",
            "expired_time": 1658160000,
            "name": "cronConfig",
            "start_time": 1658073600
          }
        ],
        "metric_configs": [
          {
            "min": 12,
            "name": "metricConfig",
            "threshold": 90,
            "type": "Concurrency"
          }
        ]
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
