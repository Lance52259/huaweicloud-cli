# ListGovernancePolicyByPolicyId

This API is used to query governance policy details.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v3/{{project_id}}/govern/governance/{{kind}}/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    required    string    header    Enterprise project ID.
  --x-engine-id
    required    string    header    Instance ID of an exclusive microservice engine.
  --x-environment
    optional    string    header    Environment.
  --kind
    required    string    path    Governance policy kind.
  --policy_id
    required    string    path    Governance policy ID.
```

## Examples

1. Run `hcloud CSE ListGovernancePolicyByPolicyId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE ListGovernancePolicyByPolicyId --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "kind": "value",
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE ListGovernancePolicyByPolicyId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Governance policy name.
  selector.environment
    string    Environment.
  selector.app
    string    Application.
  selector.service
    string    Optional. Governance is delivered to a microservice.
  spec
    object    Governance policy definition content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "string",
  "selector": {
    "app": "string",
    "environment": "string",
    "service": "string"
  },
  "spec": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
