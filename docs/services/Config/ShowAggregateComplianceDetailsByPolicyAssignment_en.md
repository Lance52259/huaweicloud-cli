# ShowAggregateComplianceDetailsByPolicyAssignment

This API is used to query resources evaluated by a specified aggregated assignment and their compliance statuses. An evaluation result contains the evaluated resource and its compliance status.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-details`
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
  --account_id
    optional    string    body    Specifies the source account ID.
  --compliance_state
    optional    string    body    Specifies the compliance result.
  --policy_assignment_name
    optional    string    body    Specifies the assignment name.
  --resource_id
    optional    string    body    Specifies the resource ID.
  --resource_name
    optional    string    body    Specifies the resource name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_id": "string",
    "aggregator_id": "string",
    "compliance_state": "NonCompliant",
    "policy_assignment_name": "string",
    "resource_id": "string",
    "resource_name": "string"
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
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_states.[N].domain_id
    string    Specifies the user ID.
  policy_states.[N].region_id
    string    Specifies the ID of the region that the resource belongs to.
  policy_states.[N].resource_id
    string    Specifies the resource ID.
  policy_states.[N].resource_name
    string    Specifies the resource name.
  policy_states.[N].resource_provider
    string    Specifies the cloud service name.
  policy_states.[N].resource_type
    string    Specifies the resource type.
  policy_states.[N].trigger_type
    string    Specify the trigger type. The options are "resource" and "period"
  policy_states.[N].compliance_state
    string    Specifies the compliance status.
  policy_states.[N].policy_assignment_id
    string    Specifies the policy assignment ID.
  policy_states.[N].policy_assignment_name
    string    Specifies the policy assignment name.
  policy_states.[N].policy_definition_id
    string    Specifies the policy ID.
  policy_states.[N].evaluation_time
    string    Specifies the compliance evaluation time.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  },
  "policy_states": [
    {
      "compliance_state": "NonCompliant",
      "domain_id": "39f4a9434e0c4bf3806e5aff54adea39",
      "evaluation_time": 1678790655196,
      "policy_assignment_id": "64104fff86952b3af614cabb",
      "policy_assignment_name": "required-tag-check",
      "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
      "region_id": "region1",
      "resource_id": "04d5a1a31c314ebba8c73daa66c6cd12",
      "resource_name": "group1",
      "resource_provider": "iam",
      "resource_type": "groups",
      "trigger_type": "resource"
    },
    {
      "compliance_state": "NonCompliant",
      "domain_id": "39f4a9434e0c4bf3806e5aff54adea39",
      "evaluation_time": 1678790655197,
      "policy_assignment_id": "64104fff86952b3af614cabb",
      "policy_assignment_name": "required-tag-check",
      "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
      "region_id": "global",
      "resource_id": "06c113bd3edf40eabc552d29a775b9cf",
      "resource_name": "group2",
      "resource_provider": "iam",
      "resource_type": "groups",
      "trigger_type": "resource"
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
