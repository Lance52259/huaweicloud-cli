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
    optional    array<string>    body    Specifies tag values.
  --policy_filter_v2.region_ids.[N]
    optional    array<string>    body    Specifies the region IDs.
  --policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    Specifies the resource list.
  --policy_filter_v2.resource_types.[N]
    optional    array<string>    body    Specifies the cloud services.
  --policy_filter_v2.tag_key_logic
    optional    string    body    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  --policy_filter_v2.tags.[N].key
    optional    string    body    Specifies the tag key.
  --policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values.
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
      "auth_type": "value",
      "auth_value": {
        "{*}": "value"
      },
      "function_urn": "value"
    },
    "description": "value",
    "name": "value",
    "parameters": {
      "{*}": {
        "value": "value"
      }
    },
    "period": "value",
    "policy_assignment_type": "value",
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
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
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
