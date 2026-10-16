# CollectPolicyStatesSummary

This API is used to query the compliance summary by domain ID.

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-states/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud RMS CollectPolicyStatesSummary --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_assignments
    array    Specifies the compliance summary list.
  policy_assignments.compliance_state
    string    Specifies the resource compliance status.
  policy_assignments.policy_assignment
    string    -
  policy_assignments.policy_assignment.created
    string    Specifies the time when the policy assignment is added.
  policy_assignments.policy_assignment.created_by
    string    Specifies the policy assignment creator.
  policy_assignments.policy_assignment.custom_policy
    string    -
  policy_assignments.policy_assignment.custom_policy.auth_type
    string    Specifies the ayth type.
  policy_assignments.policy_assignment.custom_policy.auth_value
    object    Specifies the ayth value.
  policy_assignments.policy_assignment.custom_policy.auth_value.{*}
    object    Specifies the ayth type detail.
  policy_assignments.policy_assignment.custom_policy.function_urn
    string    Specifies the function urn.
  policy_assignments.policy_assignment.description
    string    Specifies the policy assignment description.
  policy_assignments.policy_assignment.id
    string    Specifies the policy assignment ID.
  policy_assignments.policy_assignment.name
    string    Specifies the policy assignment name.
  policy_assignments.policy_assignment.parameters
    object    Specifies the policy assignment parameter.
  policy_assignments.policy_assignment.parameters.{*}
    string    -
  policy_assignments.policy_assignment.parameters.{*}.value
    object    Specifies the value of the policy assignment parameter.
  policy_assignments.policy_assignment.period
    string    Specifies the policy assignment period. The options are "One_Hour", "Three_Hours", "Six_Hours", "Twelve_Hours", "TwentyFour_Hours"
  policy_assignments.policy_assignment.policy_assignment_type
    string    Specifies the policy assignment type.
  policy_assignments.policy_assignment.policy_definition_id
    string    Specifies the ID of the policy used by the policy assignment.
  policy_assignments.policy_assignment.policy_filter
    string    -
  policy_assignments.policy_assignment.policy_filter.region_id
    string    Specifies the region ID.
  policy_assignments.policy_assignment.policy_filter.resource_id
    string    Specifies the resource ID.
  policy_assignments.policy_assignment.policy_filter.resource_provider
    string    Specifies the provider name.
  policy_assignments.policy_assignment.policy_filter.resource_type
    string    Specifies the resource type.
  policy_assignments.policy_assignment.policy_filter.tag_key
    string    Specifies the tag key.
  policy_assignments.policy_assignment.policy_filter.tag_value
    string    Specifies the tag value.
  policy_assignments.policy_assignment.state
    string    Specifies the policy assignment status.
  policy_assignments.policy_assignment.updated
    string    Specifies the time when the policy assignment is updated.
  policy_assignments.results
    string    -
  policy_assignments.results.assignment_details
    string    -
  policy_assignments.results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  policy_assignments.results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  policy_assignments.results.resource_details
    string    -
  policy_assignments.results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  policy_assignments.results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  results
    string    -
  results.assignment_details
    string    -
  results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  results.resource_details
    string    -
  results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_assignments": [
    {
      "compliance_state": "string",
      "policy_assignment": {
        "created": "string",
        "created_by": "string",
        "custom_policy": {
          "auth_type": "agency",
          "auth_value": {
            "{*}": {}
          },
          "function_urn": "string"
        },
        "description": "string",
        "id": "string",
        "name": "string",
        "parameters": {
          "{*}": {
            "value": {}
          }
        },
        "period": "string",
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
        "state": "string",
        "updated": "string"
      },
      "results": {
        "assignment_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        },
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        }
      }
    }
  ],
  "results": {
    "assignment_details": {
      "compliant_count": 0,
      "non_compliant_count": 0
    },
    "resource_details": {
      "compliant_count": 0,
      "non_compliant_count": 0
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
