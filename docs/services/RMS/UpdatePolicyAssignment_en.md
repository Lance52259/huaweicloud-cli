# UpdatePolicyAssignment

This API is used to modify a policy assignment.

- Service: RMS (RMS)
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS UpdatePolicyAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS UpdatePolicyAssignment --skeleton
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
    }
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
hcloud RMS UpdatePolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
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
