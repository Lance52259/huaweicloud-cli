# ShowFuncReservedInstanceMetrics

Query instance usage metrics of a function. 

- The metric unit is minute.
    If the query time range is less than 1 hour, the metric period is 1 minute. 
    If the query time range is less than 1 day, the metric period is 30 minutes.
    If the query time range is greater than 1 day, the metric period is 180 minutes.
- Metrics are classified into the following types: reservedinstancenum (usage of reserved instances) and concurrency (instance usage/concurrency).

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{func_urn}}/instancereports`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --func_urn
    required    string    path    Function URN. For details, see the function model description.
  --limit
    optional    string    query    Maximum number of data records returned in a request. Max.: 500. Default: 100.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
```

## Examples

```bash
hcloud FunctionGraph ShowFuncReservedInstanceMetrics --cli-profile=profileName --project_id=value --func_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instanceNum.[N].timestamp
    integer    Timestamp.
  instanceNum.[N].value
    number    Value.
  reservedInstanceNum.[N].timestamp
    integer    Timestamp.
  reservedInstanceNum.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceNum": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "reservedInstanceNum": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
