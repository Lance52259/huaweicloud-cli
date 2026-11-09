# ShowAggregatePolicyAssignmentDetail

This API is used to query details about a specified aggregated assignment.

- Service: RMS (RMS)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignment/detail`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --account_id
    required    string    body    Specifies the source account ID.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --policy_assignment_id
    required    string    body    Specifies the assignment ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS ShowAggregatePolicyAssignmentDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS ShowAggregatePolicyAssignmentDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_id": "string",
    "aggregator_id": "string",
    "policy_assignment_id": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS ShowAggregatePolicyAssignmentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_assignment_type
    string    Specifies the policy assignment type.
  id
    string    Specifies the policy assignment ID.
  name
    string    Specifies the policy assignment name.
  description
    string    Specifies the policy assignment description.
  policy_filter.region_id
    string    Specifies the region ID.
  policy_filter.resource_provider
    string    Specifies the provider name.
  policy_filter.resource_type
    string    Specifies the resource type.
  policy_filter.resource_id
    string    Specifies the resource ID.
  policy_filter.tag_key
    string    Specifies the tag key.
  policy_filter.tag_value
    string    Specifies the tag value.
  period
    string    Specifies the policy assignment period. The options are "One_Hour", "Three_Hours", "Six_Hours", "Twelve_Hours", "TwentyFour_Hours"
  state
    string    Specifies the policy assignment status.
  created
    string    Specifies the time when the policy assignment is added.
  updated
    string    Specifies the time when the policy assignment is updated.
  policy_definition_id
    string    Specifies the ID of the policy used by the policy assignment.
  custom_policy.function_urn
    string    Specifies the function urn.
  custom_policy.auth_type
    string    Specifies the ayth type.
  custom_policy.auth_value.{*}
    object    Specifies the ayth value.
  parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  created_by
    string    Specifies the policy assignment creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": "2023-04-03T06:40:12.846Z",
  "created_by": "customer",
  "description": "A resource is non-compliant if it does not have a specified tag.",
  "id": "64104fff86952b3af614cabb",
  "name": "required-tag-check",
  "period": null,
  "policy_assignment_type": "builtin",
  "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": null,
    "resource_type": null,
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "updated": "2023-04-03T06:40:12.846Z"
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
