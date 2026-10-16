# ShowAggregatePolicyStateComplianceSummary

This API is used to query the number of compliant and non-compliant rules of one or more accounts in the aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --account_id
    optional    string    body    Specifies the source account ID.
  --group_by_key
    optional    string    body    Specifies the key DOMAIN used to group resource counts.
```

## Examples

1. Run `hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_id": "value",
    "aggregator_id": "value",
    "group_by_key": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregatePolicyStateComplianceSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "assignment_details": {
        "compliant_count": 0,
        "non_compliant_count": 1
      },
      "group_account_name": "demo1",
      "group_name": "39f4a9434e0c4bf3806e5aff54adea39",
      "resource_details": {
        "compliant_count": null,
        "non_compliant_count": 70
      }
    },
    {
      "assignment_details": {
        "compliant_count": 1,
        "non_compliant_count": 0
      },
      "group_account_name": "demo2",
      "group_name": "789d4ac10eda4d9b8e090f5c2b1e4459",
      "resource_details": {
        "compliant_count": null,
        "non_compliant_count": 0
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
