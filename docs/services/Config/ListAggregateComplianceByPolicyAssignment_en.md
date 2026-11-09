# ListAggregateComplianceByPolicyAssignment

This API is used to query aggregated assignments. For an assignment, the numbers of both compliant and non-compliant resources are included.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignments/compliance`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --filter.account_id
    optional    string    body    Specifies the source account ID.
  --filter.compliance_state
    optional    string    body    Specifies the compliance result.
  --filter.policy_assignment_name
    optional    string    body    Specifies the assignment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListAggregateComplianceByPolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListAggregateComplianceByPolicyAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggregator_id": "string",
    "filter": {
      "account_id": "string",
      "compliance_state": "NonCompliant",
      "policy_assignment_name": "string"
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListAggregateComplianceByPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregate_policy_assignments.[N].policy_assignment_id
    string    Specifies the assignment ID.
  aggregate_policy_assignments.[N].policy_assignment_name
    string    Specifies the assignment name.
  aggregate_policy_assignments.[N].compliance.compliance_state
    string    Specifies the compliance result.
  aggregate_policy_assignments.[N].compliance.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  aggregate_policy_assignments.[N].compliance.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  aggregate_policy_assignments.[N].account_id
    string    Specifies the source account ID.
  aggregate_policy_assignments.[N].account_name
    string    Account name
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregate_policy_assignments": [
    {
      "account_id": "789d4ac10eda4d9b8e090f5c2b1e4459",
      "account_name": "demo1",
      "compliance": {
        "compliance_state": "Compliant",
        "resource_details": {
          "compliant_count": 18,
          "non_compliant_count": 0
        }
      },
      "policy_assignment_id": "62bdbe5913c6836025b1e3af",
      "policy_assignment_name": "volumes-encrypted-check"
    },
    {
      "account_id": "83240c3f2ec1465aaa0124c87810ce65",
      "account_name": "demo1",
      "compliance": {
        "compliance_state": "NonCompliant",
        "resource_details": {
          "compliant_count": 28,
          "non_compliant_count": 2
        }
      },
      "policy_assignment_id": "631ea13f57e0427679a1794d",
      "policy_assignment_name": "cts-lts-enable"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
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
