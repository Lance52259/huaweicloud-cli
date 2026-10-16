# CollectPolicyStatesSummary

This API is used to query compliance summary by user.

- Service: Config (Config)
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
  --tags.[N]
    optional    array<string>    query    Tag list.
```

## Examples

1. Run `hcloud Config CollectPolicyStatesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectPolicyStatesSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "tags.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Config CollectPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_assignments": [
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
  ],
  "results": {
    "assignment_details": {
      "compliant_count": 1,
      "non_compliant_count": 1
    },
    "resource_details": {
      "compliant_count": 503,
      "non_compliant_count": 527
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
