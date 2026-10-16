# ShowPriceRate

Price products.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/price/v3.0/rate`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --[N].cloud_service_type_code
    required    string    body    Cloud service type.
  --[N].region_id
    required    string    body    Region ID.
  --[N].resource_type_code
    required    string    body    Resource type.
  --[N].accumulate_factor_name
    optional    string    body    Accumulated factor name.
  --[N].accumulate_factor_value
    optional    string    body    Accumulated factor value.
  --[N].az_id
    optional    string    body    AZ ID.
  --[N].begin_time
    optional    string    body    Start time. The value is UTC time in the format of yyyymmddhhmmss.
  --[N].count
    optional    string    body    Number of applications.
  --[N].end_time
    optional    string    body    End time. The value is UTC time in the format of yyyymmddhhmmss.
  --[N].extend_params
    optional    string    body    Extended field.
  --[N].resource_spec_code
    optional    string    body    Resource specifications.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowPriceRate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowPriceRate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accumulate_factor_name": "value",
    "accumulate_factor_value": "value",
    "az_id": "value",
    "begin_time": "value",
    "cloud_service_type_code": "value",
    "count": "value",
    "end_time": "value",
    "extend_params": "value",
    "region_id": "value",
    "resource_spec_code": "value",
    "resource_type_code": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowPriceRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "begin_time": "20161127111111",
    "currency": "USD",
    "end_time": "20171127111111",
    "price": "0.0",
    "symbol": "$",
    "type": "spec"
  },
  {
    "begin_time": "20161127111111",
    "currency": "CNY",
    "end_time": "20171127111111",
    "price": "0.0",
    "symbol": "$",
    "type": "atom"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
