# UpdateOrganizationPolicyAssignment

This API is used to update an organization assignment.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/organizations/{{organization_id}}/policy-assignments/{{organization_policy_assignment_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --organization_policy_assignment_id
    required    string    path    Specifies the organization assignment ID.
  --organization_policy_assignment_name
    required    string    body    Specifies the organization assignment name.
  --custom_policy_assignment_metadata.description
    optional    string    body    Specifies the assignment description.
  --custom_policy_assignment_metadata.function_urn
    optional    string    body    URN of a custom function.
  --custom_policy_assignment_metadata.parameters.{*}.value
    optional    object    body    Specifies the value of the policy assignment parameter.
  --custom_policy_assignment_metadata.period
    optional    string    body    Specifies the trigger period.
  --custom_policy_assignment_metadata.policy_filter.region_id
    optional    string    body    Specifies the region ID.
  --custom_policy_assignment_metadata.policy_filter.resource_id
    optional    string    body    Specifies the resource ID.
  --custom_policy_assignment_metadata.policy_filter.resource_provider
    optional    string    body    Specifies the provider name.
  --custom_policy_assignment_metadata.policy_filter.resource_type
    optional    string    body    Specifies the resource type.
  --custom_policy_assignment_metadata.policy_filter.tag_key
    optional    string    body    Specifies the tag key.
  --custom_policy_assignment_metadata.policy_filter.tag_value
    optional    string    body    Specifies the tag value.
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tag_key_logic
    optional    string    body    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].key
    optional    string    body    Specifies the tag key.
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values.
  --custom_policy_assignment_metadata.policy_filter_v2.region_ids.[N]
    optional    array<string>    body    Specifies the region IDs.
  --custom_policy_assignment_metadata.policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    Specifies the resource list.
  --custom_policy_assignment_metadata.policy_filter_v2.resource_types.[N]
    optional    array<string>    body    Specifies the cloud services.
  --custom_policy_assignment_metadata.policy_filter_v2.tag_key_logic
    optional    string    body    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  --custom_policy_assignment_metadata.policy_filter_v2.tags.[N].key
    optional    string    body    Specifies the tag key.
  --custom_policy_assignment_metadata.policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values.
  --excluded_accounts.[N]
    optional    array<string>    body    Specifies the accounts to be excluded from the assignment.
  --managed_policy_assignment_metadata.description
    optional    string    body    Specifies the assignment description.
  --managed_policy_assignment_metadata.parameters.{*}.value
    optional    object    body    Specifies the value of the policy assignment parameter.
  --managed_policy_assignment_metadata.period
    optional    string    body    Specifies the trigger period.
  --managed_policy_assignment_metadata.policy_definition_id
    optional    string    body    Specifies the identifier of a predefined policy.
  --managed_policy_assignment_metadata.policy_filter.region_id
    optional    string    body    Specifies the region ID.
  --managed_policy_assignment_metadata.policy_filter.resource_id
    optional    string    body    Specifies the resource ID.
  --managed_policy_assignment_metadata.policy_filter.resource_provider
    optional    string    body    Specifies the provider name.
  --managed_policy_assignment_metadata.policy_filter.resource_type
    optional    string    body    Specifies the resource type.
  --managed_policy_assignment_metadata.policy_filter.tag_key
    optional    string    body    Specifies the tag key.
  --managed_policy_assignment_metadata.policy_filter.tag_value
    optional    string    body    Specifies the tag value.
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tag_key_logic
    optional    string    body    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].key
    optional    string    body    Specifies the tag key.
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values.
  --managed_policy_assignment_metadata.policy_filter_v2.region_ids.[N]
    optional    array<string>    body    Specifies the region IDs.
  --managed_policy_assignment_metadata.policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    Specifies the resource list.
  --managed_policy_assignment_metadata.policy_filter_v2.resource_types.[N]
    optional    array<string>    body    Specifies the cloud services.
  --managed_policy_assignment_metadata.policy_filter_v2.tag_key_logic
    optional    string    body    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  --managed_policy_assignment_metadata.policy_filter_v2.tags.[N].key
    optional    string    body    Specifies the tag key.
  --managed_policy_assignment_metadata.policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdateOrganizationPolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateOrganizationPolicyAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_policy_assignment_metadata": {
      "description": "value",
      "function_urn": "value",
      "parameters": {
        "{*}": {
          "value": "value"
        }
      },
      "period": "value",
      "policy_filter": {
        "region_id": "value",
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value",
        "tag_key": "value",
        "tag_value": "value"
      },
      "policy_filter_v2": {
        "exclude_tag_key_logic": "value",
        "exclude_tags": [
          {
            "key": "value",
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
        "tag_key_logic": "value",
        "tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ]
      }
    },
    "excluded_accounts": [
      {}
    ],
    "managed_policy_assignment_metadata": {
      "description": "value",
      "parameters": {
        "{*}": {
          "value": "value"
        }
      },
      "period": "value",
      "policy_definition_id": "value",
      "policy_filter": {
        "region_id": "value",
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value",
        "tag_key": "value",
        "tag_value": "value"
      },
      "policy_filter_v2": {
        "exclude_tag_key_logic": "value",
        "exclude_tags": [
          {
            "key": "value",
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
        "tag_key_logic": "value",
        "tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ]
      }
    },
    "organization_policy_assignment_name": "value"
  },
  "path": {
    "organization_id": "value",
    "organization_policy_assignment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdateOrganizationPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  created_at
    string    Specifies the creation time.
  description
    string    Specifies the description information.
  organization_id
    string    Specifies the organization ID.
  organization_policy_assignment_id
    string    Specifies the organization assignment ID.
  organization_policy_assignment_name
    string    Specifies the organization assignment name.
  organization_policy_assignment_urn
    string    Specifies the unique ID of the organization assignment.
  owner_id
    string    Specifies the organization assignment creator.
  parameters
    object    Specifies the assignment parameters.
  parameters.{*}
    string    -
  parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  period
    string    Specifies the trigger period.
  policy_definition_id
    string    Specifies the policy ID.
  policy_filter
    string    -
  policy_filter.region_id
    string    Specifies the region ID.
  policy_filter.resource_id
    string    Specifies the resource ID.
  policy_filter.resource_provider
    string    Specifies the provider name.
  policy_filter.resource_type
    string    Specifies the resource type.
  policy_filter.tag_key
    string    Specifies the tag key.
  policy_filter.tag_value
    string    Specifies the tag value.
  policy_filter_v2
    string    -
  policy_filter_v2.exclude_tag_key_logic
    string    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  policy_filter_v2.exclude_tags
    array    Exclude Tags.
  policy_filter_v2.exclude_tags.key
    string    Specifies the tag key.
  policy_filter_v2.exclude_tags.values
    array    Specifies tag values.
  policy_filter_v2.region_ids
    array    Specifies the region IDs.
  policy_filter_v2.resource_ids
    array    Specifies the resource list.
  policy_filter_v2.resource_types
    array    Specifies the cloud services.
  policy_filter_v2.tag_key_logic
    string    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  policy_filter_v2.tags
    array    Tags.
  policy_filter_v2.tags.key
    string    Specifies the tag key.
  policy_filter_v2.tags.values
    array    Specifies tag values.
  updated_at
    string    Specifies the update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "string",
  "description": "string",
  "organization_id": "string",
  "organization_policy_assignment_id": "string",
  "organization_policy_assignment_name": "string",
  "organization_policy_assignment_urn": "string",
  "owner_id": "string",
  "parameters": {
    "{*}": {
      "value": {}
    }
  },
  "period": "string",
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
          "string"
        ]
      }
    ],
    "region_ids": [
      "string"
    ],
    "resource_ids": [
      "string"
    ],
    "resource_types": [
      "string"
    ],
    "tag_key_logic": "AND",
    "tags": [
      {
        "key": "string",
        "values": [
          "string"
        ]
      }
    ]
  },
  "updated_at": "string"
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
