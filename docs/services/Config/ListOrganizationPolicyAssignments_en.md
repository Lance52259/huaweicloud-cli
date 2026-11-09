# ListOrganizationPolicyAssignments

This API is used to query organization assignments.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/policy-assignments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --organization_policy_assignment_id
    optional    string    query    Specifies the organization assignment id.
  --organization_policy_assignment_name
    optional    string    query    Specifies the organization assignment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListOrganizationPolicyAssignments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListOrganizationPolicyAssignments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "organization_policy_assignment_id": "value",
    "organization_policy_assignment_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListOrganizationPolicyAssignments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  organization_policy_assignments.[N].owner_id
    string    Specifies the organization assignment creator.
  organization_policy_assignments.[N].organization_id
    string    Specifies the organization ID.
  organization_policy_assignments.[N].organization_policy_assignment_urn
    string    Specifies the unique ID of the organization assignment.
  organization_policy_assignments.[N].organization_policy_assignment_id
    string    Specifies the organization assignment ID.
  organization_policy_assignments.[N].organization_policy_assignment_name
    string    Specifies the organization assignment name.
  organization_policy_assignments.[N].description
    string    Specifies the description information.
  organization_policy_assignments.[N].period
    string    Specifies the trigger period.
  organization_policy_assignments.[N].policy_filter.region_id
    string    Specifies the region ID.
  organization_policy_assignments.[N].policy_filter.resource_provider
    string    Specifies the provider name.
  organization_policy_assignments.[N].policy_filter.resource_type
    string    Specifies the resource type.
  organization_policy_assignments.[N].policy_filter.resource_id
    string    Specifies the resource ID.
  organization_policy_assignments.[N].policy_filter.tag_key
    string    Specifies the tag key.
  organization_policy_assignments.[N].policy_filter.tag_value
    string    Specifies the tag value.
  organization_policy_assignments.[N].policy_filter_v2.region_ids.[N]
    array<string>    Specifies the region ID.
  organization_policy_assignments.[N].policy_filter_v2.resource_types.[N]
    array<string>    Specifies the resource type.For example: iam.users
  organization_policy_assignments.[N].policy_filter_v2.resource_ids.[N]
    array<string>    Specifies the resource ID.
  organization_policy_assignments.[N].policy_filter_v2.tag_key_logic
    string    The logical relationship when parameter tags takes multiple values, for example: When the tags is "tags.1.key":"a", "tags.1.values":"a", "tags.2.key":"b", "tags.2.values":"b", if this parameter is set to AND, it means that the rule only applies to resources bound with both tags a:a and b:b. If not specified, the default logic is OR.
  organization_policy_assignments.[N].policy_filter_v2.tags.[N].key
    string    Specifies the tag key.
  organization_policy_assignments.[N].policy_filter_v2.tags.[N].values.[N]
    array<string>    Specifies the tag value.
  organization_policy_assignments.[N].policy_filter_v2.exclude_tag_key_logic
    string    The logical relationship when parameter exclude_tags takes multiple values, for example: When the exclude_tags is "exclude_tags.1.key":"a", "exclude_tags.1.values":"a", "exclude_tags.2.key":"b", "exclude_tags.2.values":"b", if this parameter is set to AND, it means that the rule excludes resources that are bound with the tags a:a and b:b. If not specified, the default logic is OR.
  organization_policy_assignments.[N].policy_filter_v2.exclude_tags.[N].key
    string    Specifies the tag key.
  organization_policy_assignments.[N].policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    Specifies the tag value.
  organization_policy_assignments.[N].parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  organization_policy_assignments.[N].policy_definition_id
    string    Specifies the policy ID.
  organization_policy_assignments.[N].created_at
    string    Specifies the creation time.
  organization_policy_assignments.[N].updated_at
    string    Specifies the update time.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "organization_policy_assignments": [
    {
      "created_at": "2022-01-18T06:37:54.432Z",
      "description": "The ECS resource is non-compliant if the image it used is not in the allowed list",
      "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
      "organization_policy_assignment_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "organization_policy_assignment_name": "allowed-images-by-id",
      "organization_policy_assignment_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:organizationPolicyAssignment:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
      "owner_id": "e74e043fab784a45ad88f5ef6a4bcffc",
      "parameters": {},
      "period": null,
      "policy_definition_id": "5fa265c0aa1e6afc05a0ff07",
      "policy_filter": {
        "region_id": null,
        "resource_id": null,
        "resource_provider": "evs",
        "resource_type": "volumes",
        "tag_key": null,
        "tag_value": null
      },
      "updated_at": "2022-01-18T06:37:54.432Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESIGQwMmI3ZmE5ZDVhNzRlNjM4YzE0MDJkMDg2OGY3MWZkGgTnpS5u"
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
