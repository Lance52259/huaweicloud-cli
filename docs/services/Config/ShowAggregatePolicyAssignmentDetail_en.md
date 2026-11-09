# ShowAggregatePolicyAssignmentDetail

This API is used to query details about a specified aggregated assignment.

- Service: Config (Config)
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

Run `hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton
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
hcloud Config ShowAggregatePolicyAssignmentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregator_name
    string    Aggregator name of an aggregator rule.
  policy_assignment_type
    string    Rule owner.
  id
    string    Rule ID.
  name
    string    Rule name.
  description
    string    Rule description.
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
  policy_filter_v2.region_ids.[N]
    array<string>    Specifies the region ID.
  policy_filter_v2.resource_types.[N]
    array<string>    Specifies the resource type.For example: iam.users
  policy_filter_v2.resource_ids.[N]
    array<string>    Specifies the resource ID.
  policy_filter_v2.tag_key_logic
    string    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  policy_filter_v2.tags.[N].key
    string    Specifies the tag key.
  policy_filter_v2.tags.[N].values.[N]
    array<string>    Specifies the tag value.
  policy_filter_v2.exclude_tag_key_logic
    string    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  policy_filter_v2.exclude_tags.[N].key
    string    Specifies the tag key.
  policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    Specifies the tag value.
  period
    string    Triggering period.
  state
    string    Rule status.
  created
    string    Time when a rule was created.
  updated
    string    Time when a rule was updated.
  policy_definition_id
    string    Policy ID of a rule.
  custom_policy.function_urn
    string    Specifies the function urn.
  custom_policy.auth_type
    string    Specifies the ayth type.
  custom_policy.auth_value.{*}
    object    Specifies the ayth value.
  parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  created_by
    string    Creator of a rule.
  target_type
    string    Remediation method.
  target_id
    string    The URN of a remediation object.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregator_name": "aggregator",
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
  "tags": [
    {
      "key": "tagkey",
      "value": "tagValue"
    }
  ],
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
