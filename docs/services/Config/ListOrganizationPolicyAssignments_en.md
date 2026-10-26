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
