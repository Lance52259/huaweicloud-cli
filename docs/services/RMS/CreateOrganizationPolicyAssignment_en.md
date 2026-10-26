# CreateOrganizationPolicyAssignment

This API is used to create or update an organization assignment.

- Service: RMS (RMS)
- API Version: v1
- Request: `PUT /v1/resource-manager/organizations/{{organization_id}}/policy-assignments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --organization_policy_assignment_name
    required    string    body    Specifies the organization assignment name.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS CreateOrganizationPolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS CreateOrganizationPolicyAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
      }
    },
    "organization_policy_assignment_name": "value"
  },
  "path": {
    "organization_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS CreateOrganizationPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2022-01-18T06:37:54.432Z",
  "description": "The ECS resource is non-compliant if the image it used is not in the allowed list.",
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
