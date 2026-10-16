# UpdateFunctionReservedInstancesCount

This API is used to change the number of reserved instances.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/reservedinstances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --count
    required    integer    body    Number of reserved instances.
  --idle_mode
    optional    boolean    body    Whether to enable the idle mode.
  --tactics_config.cron_configs.[N].count
    optional    integer    body    Number of started reserved instances.
  --tactics_config.cron_configs.[N].cron
    optional    string    body    Cron expression.
  --tactics_config.cron_configs.[N].expired_time
    optional    integer    body    Expiry time.
  --tactics_config.cron_configs.[N].name
    optional    string    body    Scheduled configuration name.
  --tactics_config.cron_configs.[N].start_time
    optional    integer    body    Start time.
  --tactics_config.metric_configs.[N].min
    optional    integer    body    Minimum value.
  --tactics_config.metric_configs.[N].name
    optional    string    body    Flow control configuration name.
  --tactics_config.metric_configs.[N].threshold
    optional    integer    body    Flow control threshold.
  --tactics_config.metric_configs.[N].type
    optional    string    body    Flow control type. Currently, only reserved instance utilization is supported.
```

## Examples

1. Run `hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "count": 1,
    "idle_mode": true,
    "tactics_config": {
      "cron_configs": [
        {
          "count": 1,
          "cron": "value",
          "expired_time": 1,
          "name": "value",
          "start_time": 1
        }
      ],
      "metric_configs": [
        {
          "min": 1,
          "name": "value",
          "threshold": 1,
          "type": "value"
        }
      ]
    }
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of reserved instances.
  idle_mode
    boolean    Whether to enable idle mode.
  tactics_config.cron_configs.[N].name
    string    Scheduled configuration name.
  tactics_config.cron_configs.[N].cron
    string    Cron expression.
  tactics_config.cron_configs.[N].count
    integer    Number of started reserved instances.
  tactics_config.cron_configs.[N].start_time
    integer    Start time.
  tactics_config.cron_configs.[N].expired_time
    integer    Expiry time.
  tactics_config.metric_configs.[N].name
    string    Flow control configuration name.
  tactics_config.metric_configs.[N].type
    string    Flow control type. Currently, only reserved instance utilization is supported.
  tactics_config.metric_configs.[N].threshold
    integer    Flow control threshold.
  tactics_config.metric_configs.[N].min
    integer    Minimum value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
