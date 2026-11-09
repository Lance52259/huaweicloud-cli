# UpdatePolicyAssignment

This API is used to modify a policy assignment.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
  --name
    required    string    body    Specifies the policy assignment name.
  --custom_policy.auth_type
    optional    string    body    Specifies the ayth type.
  --custom_policy.auth_value.{*}
    optional    object    body    Specifies the ayth value.
  --custom_policy.function_urn
    optional    string    body    Specifies the function urn.
  --description
    optional    string    body    Specifies the policy assignment description.
  --parameters.{*}.value
    optional    object    body    Specifies the value of the policy assignment parameter.
  --period
    optional    string    body    Specifies the policy assignment period. The options are "One_Hour", "Three_Hours", "Six_Hours", "Twelve_Hours", "TwentyFour_Hours"
  --policy_assignment_type
    optional    string    body    Specifies the policy assignment type.
  --policy_definition_id
    optional    string    body    Specifies the policy definition ID.
  --policy_filter.region_id
    optional    string    body    Specifies the region ID.
  --policy_filter.resource_id
    optional    string    body    Specifies the resource ID.
  --policy_filter.resource_provider
    optional    string    body    Specifies the provider name.
  --policy_filter.resource_type
    optional    string    body    Specifies the resource type.
  --policy_filter.tag_key
    optional    string    body    Specifies the tag key.
  --policy_filter.tag_value
    optional    string    body    Specifies the tag value.
  --policy_filter_v2.exclude_tag_key_logic
    optional    string    body    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  --policy_filter_v2.exclude_tags.[N].key
    optional    string    body    Specifies the tag key.
  --policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag value.
  --policy_filter_v2.region_ids.[N]
    optional    array<string>    body    Specifies the region ID.
  --policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    Specifies the resource ID.
  --policy_filter_v2.resource_types.[N]
    optional    array<string>    body    Specifies the resource type.For example: iam.users
  --policy_filter_v2.tag_key_logic
    optional    string    body    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  --policy_filter_v2.tags.[N].key
    optional    string    body    Specifies the tag key.
  --policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag value.
  --tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  --tags.[N].value
    optional    string    body    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdatePolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdatePolicyAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_policy": {
      "auth_type": "agency",
      "auth_value": {
        "{*}": "value"
      },
      "function_urn": "string"
    },
    "description": "string",
    "name": "string",
    "parameters": {
      "{*}": {
        "value": {}
      }
    },
    "period": "One_Hour",
    "policy_assignment_type": "builtin",
    "policy_definition_id": "string",
    "policy_filter": {
      "region_id": "string",
      "resource_id": "string",
      "resource_provider": "string",
      "resource_type": "string",
      "tag_key": "string",
      "tag_value": "string"
    },
    "policy_filter_v2": {
      "exclude_tag_key_logic": "AND",
      "exclude_tags": [
        {
          "key": "string",
          "values": [
            {}
          ]
        }
      ],
      "region_ids": [
        {}
      ],
      "resource_ids": [
        {}
      ],
      "resource_types": [
        {}
      ],
      "tag_key_logic": "AND",
      "tags": [
        {
          "key": "string",
          "values": [
            {}
          ]
        }
      ]
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdatePolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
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
  tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  created_by
    string    Specifies the policy assignment creator.
  target_type
    string    Execution method of remediation.
  target_id
    string    The ID of a remediation object.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": "2020-11-20T07:03:00",
  "created_by": "custom",
  "description": "The EVS disk is non-compliant if it is unmounted.",
  "id": "5fb76a240f2daf0b9662a04d",
  "name": "volume-inuse-check",
  "parameters": {},
  "policy_definition_id": "5fa36558aa1e6afc05a3d0a7",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": "evs",
    "resource_type": "volumes",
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
  "target_id": null,
  "target_type": null,
  "updated": "2020-11-20T07:03:00"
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
