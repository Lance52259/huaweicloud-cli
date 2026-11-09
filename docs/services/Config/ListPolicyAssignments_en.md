# ListPolicyAssignments

This API is used to query all policy assignments.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments`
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
  --policy_assignment_name
    optional    string    query    Specifies the assignment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListPolicyAssignments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListPolicyAssignments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "policy_assignment_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListPolicyAssignments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].policy_assignment_type
    string    Specifies the policy assignment type.
  value.[N].id
    string    Specifies the policy assignment ID.
  value.[N].name
    string    Specifies the policy assignment name.
  value.[N].description
    string    Specifies the policy assignment description.
  value.[N].policy_filter.region_id
    string    Specifies the region ID.
  value.[N].policy_filter.resource_provider
    string    Specifies the provider name.
  value.[N].policy_filter.resource_type
    string    Specifies the resource type.
  value.[N].policy_filter.resource_id
    string    Specifies the resource ID.
  value.[N].policy_filter.tag_key
    string    Specifies the tag key.
  value.[N].policy_filter.tag_value
    string    Specifies the tag value.
  value.[N].policy_filter_v2.region_ids.[N]
    array<string>    Specifies the region ID.
  value.[N].policy_filter_v2.resource_types.[N]
    array<string>    Specifies the resource type.For example: iam.users
  value.[N].policy_filter_v2.resource_ids.[N]
    array<string>    Specifies the resource ID.
  value.[N].policy_filter_v2.tag_key_logic
    string    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  value.[N].policy_filter_v2.tags.[N].key
    string    Specifies the tag key.
  value.[N].policy_filter_v2.tags.[N].values.[N]
    array<string>    Specifies the tag value.
  value.[N].policy_filter_v2.exclude_tag_key_logic
    string    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  value.[N].policy_filter_v2.exclude_tags.[N].key
    string    Specifies the tag key.
  value.[N].policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    Specifies the tag value.
  value.[N].period
    string    Specifies the policy assignment period. The options are "One_Hour", "Three_Hours", "Six_Hours", "Twelve_Hours", "TwentyFour_Hours"
  value.[N].state
    string    Specifies the policy assignment status.
  value.[N].created
    string    Specifies the time when the policy assignment is added.
  value.[N].updated
    string    Specifies the time when the policy assignment is updated.
  value.[N].policy_definition_id
    string    Specifies the ID of the policy used by the policy assignment.
  value.[N].custom_policy.function_urn
    string    Specifies the function urn.
  value.[N].custom_policy.auth_type
    string    Specifies the ayth type.
  value.[N].custom_policy.auth_value.{*}
    object    Specifies the ayth value.
  value.[N].parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  value.[N].tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  value.[N].tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  value.[N].created_by
    string    Specifies the policy assignment creator.
  value.[N].target_type
    string    Execution method of remediation.
  value.[N].target_id
    string    The ID of a remediation object.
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
    "current_count": 1,
    "next_marker": null
  },
  "value": [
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
