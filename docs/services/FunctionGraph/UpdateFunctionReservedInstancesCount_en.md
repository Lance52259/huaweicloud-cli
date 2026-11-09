# UpdateFunctionReservedInstancesCount

This API is used to change the number of reserved instances.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/reservedinstances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "count": 2,
    "idle_mode": true,
    "tactics_config": {
      "cron_configs": [
        {
          "count": 0,
          "cron": "string",
          "expired_time": 1706149526,
          "name": "string",
          "start_time": 1706149526
        }
      ],
      "metric_configs": [
        {
          "min": 0,
          "name": "string",
          "threshold": 90,
          "type": "Concurrency"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
