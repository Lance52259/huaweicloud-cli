# ListPolicyStatesStatistics

Query the current account policy statistics.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-states/statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config ListPolicyStatesStatistics --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].total_resource_count
    integer    Specifies the total count of resources
  value.[N].non_compliant_resource_count
    integer    Specifies the count of noncompliance resources
  value.[N].total_policy_count
    integer    Specifies the total count of policy assignments
  value.[N].non_compliant_policy_count
    integer    Specifies the count of noncompliance policy assignments
  value.[N].statistic_date
    string    Specifies the statistic date
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "value": [
    {
      "non_compliant_policy_count": 159,
      "non_compliant_resource_count": 379,
      "statistic_date": "2025-08-27",
      "total_policy_count": 196,
      "total_resource_count": 390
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
