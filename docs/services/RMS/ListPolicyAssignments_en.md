# ListPolicyAssignments

This API is used to query all policy assignments.

- Service: RMS (RMS)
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
```

## Examples

```bash
hcloud RMS ListPolicyAssignments --cli-profile=profileName --domain_id=value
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
  value.[N].created_by
    string    Specifies the policy assignment creator.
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
