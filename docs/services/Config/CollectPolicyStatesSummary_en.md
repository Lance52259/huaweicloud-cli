# CollectPolicyStatesSummary

This API is used to query compliance summary by user.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-states/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --tags
    optional    array    query    Tag list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CollectPolicyStatesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectPolicyStatesSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "tags": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CollectPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  policy_assignments.[N].compliance_state
    string    Specifies the resource compliance status.
  policy_assignments.[N].policy_assignment.policy_assignment_type
    string    Specifies the policy assignment type.
  policy_assignments.[N].policy_assignment.id
    string    Specifies the policy assignment ID.
  policy_assignments.[N].policy_assignment.name
    string    Specifies the policy assignment name.
  policy_assignments.[N].policy_assignment.description
    string    Specifies the policy assignment description.
  policy_assignments.[N].policy_assignment.policy_filter.region_id
    string    Specifies the region ID.
  policy_assignments.[N].policy_assignment.policy_filter.resource_provider
    string    Specifies the provider name.
  policy_assignments.[N].policy_assignment.policy_filter.resource_type
    string    Specifies the resource type.
  policy_assignments.[N].policy_assignment.policy_filter.resource_id
    string    Specifies the resource ID.
  policy_assignments.[N].policy_assignment.policy_filter.tag_key
    string    Specifies the tag key.
  policy_assignments.[N].policy_assignment.policy_filter.tag_value
    string    Specifies the tag value.
  policy_assignments.[N].policy_assignment.policy_filter_v2.region_ids.[N]
    array<string>    Specifies the region ID.
  policy_assignments.[N].policy_assignment.policy_filter_v2.resource_types.[N]
    array<string>    Specifies the resource type.For example: iam.users
  policy_assignments.[N].policy_assignment.policy_filter_v2.resource_ids.[N]
    array<string>    Specifies the resource ID.
  policy_assignments.[N].policy_assignment.policy_filter_v2.tag_key_logic
    string    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  policy_assignments.[N].policy_assignment.policy_filter_v2.tags.[N].key
    string    Specifies the tag key.
  policy_assignments.[N].policy_assignment.policy_filter_v2.tags.[N].values.[N]
    array<string>    Specifies the tag value.
  policy_assignments.[N].policy_assignment.policy_filter_v2.exclude_tag_key_logic
    string    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  policy_assignments.[N].policy_assignment.policy_filter_v2.exclude_tags.[N].key
    string    Specifies the tag key.
  policy_assignments.[N].policy_assignment.policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    Specifies the tag value.
  policy_assignments.[N].policy_assignment.period
    string    Specifies the policy assignment period. The options are "One_Hour", "Three_Hours", "Six_Hours", "Twelve_Hours", "TwentyFour_Hours"
  policy_assignments.[N].policy_assignment.state
    string    Specifies the policy assignment status.
  policy_assignments.[N].policy_assignment.created
    string    Specifies the time when the policy assignment is added.
  policy_assignments.[N].policy_assignment.updated
    string    Specifies the time when the policy assignment is updated.
  policy_assignments.[N].policy_assignment.policy_definition_id
    string    Specifies the ID of the policy used by the policy assignment.
  policy_assignments.[N].policy_assignment.custom_policy.function_urn
    string    Specifies the function urn.
  policy_assignments.[N].policy_assignment.custom_policy.auth_type
    string    Specifies the ayth type.
  policy_assignments.[N].policy_assignment.custom_policy.auth_value.{*}
    object    Specifies the ayth value.
  policy_assignments.[N].policy_assignment.parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  policy_assignments.[N].policy_assignment.tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  policy_assignments.[N].policy_assignment.tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  policy_assignments.[N].policy_assignment.created_by
    string    Specifies the policy assignment creator.
  policy_assignments.[N].policy_assignment.target_type
    string    Execution method of remediation.
  policy_assignments.[N].policy_assignment.target_id
    string    The ID of a remediation object.
  policy_assignments.[N].results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  policy_assignments.[N].results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  policy_assignments.[N].results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  policy_assignments.[N].results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_assignments": [
    {
      "compliance_state": "NonCompliant",
      "policy_assignment": {
        "created": "2025-06-17T07:49:38.717Z",
        "created_by": "ServiceLinkedAgencyForRMSConforms",
        "custom_policy": null,
        "description": "The evaluation based on this rule is triggered upon configuration changes. Evaluation result: non-compliant; All CTS trackers in the account failed to track the specified OBS buckets.",
        "id": "68511e12374e70675172b9c1",
        "name": "cts-obs-bucket-track2-Q2E4Mw",
        "parameters": {
          "trackBucket": {
            "value": "rms"
          }
        },
        "period": "TwentyFour_Hours",
        "policy_assignment_type": "builtin",
        "policy_definition_id": "77982d0e4e8954e37d0f6919",
        "policy_filter": {
          "region_id": null,
          "resource_id": null,
          "resource_provider": null,
          "resource_type": null,
          "tag_key": null,
          "tag_value": null
        },
        "policy_filter_v2": null,
        "state": "Enabled",
        "tags": [
          {
            "key": "AAA",
            "value": "AAA"
          }
        ],
        "target_id": null,
        "target_type": null,
        "updated": "2025-06-17T07:49:38.717Z"
      },
      "results": {
        "assignment_details": null,
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 1
        }
      }
    }
  ],
  "results": {
    "assignment_details": {
      "compliant_count": 1,
      "non_compliant_count": 1
    },
    "resource_details": {
      "compliant_count": 503,
      "non_compliant_count": 527
    }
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
### Error response example (HTTP 404)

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
