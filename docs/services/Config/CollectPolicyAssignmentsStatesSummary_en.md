# CollectPolicyAssignmentsStatesSummary

This API is used to query compliance summary by rule ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
  --resource_name
    optional    string    query    Specifies the resource name.
```

## Examples

```bash
hcloud Config CollectPolicyAssignmentsStatesSummary --cli-profile=profileName --domain_id=value --policy_assignment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compliance_state": "NonCompliant",
  "policy_assignment": {
    "created": "2025-06-17T07:49:38.717Z",
    "created_by": "ServiceLinkedAgencyForRMSConforms",
    "custom_policy": null,
    "description": "The evaluation based on this rule is triggered upon configuration changes. Evaluation result: non-compliant; All CTS trackers in the account failed to track the specified OBS buckets.",
    "id": "68511e12374e70675172b9c1",
    "name": "cts-obs-bucket-track2-Q2E4Mw",
    "parameters": {
      "trackBucket": {
        "value": "rms"
      }
    },
    "period": "TwentyFour_Hours",
    "policy_assignment_type": "builtin",
    "policy_definition_id": "77982d0e4e8954e37d0f6919",
    "policy_filter": {
      "region_id": null,
      "resource_id": null,
      "resource_provider": null,
      "resource_type": null,
      "tag_key": null,
      "tag_value": null
    },
    "policy_filter_v2": null,
    "state": "Enabled",
    "tags": [
      {
        "key": "AAA",
        "value": "AAA"
      }
    ],
    "target_id": null,
    "target_type": null,
    "updated": "2025-06-17T07:49:38.717Z"
  },
  "results": {
    "assignment_details": null,
    "resource_details": {
      "compliant_count": 0,
      "non_compliant_count": 1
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
