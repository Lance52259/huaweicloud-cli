# UpdateGovernancePolicy

This API is used to change a governance policy.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/govern/governance/{{kind}}/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --name
    optional    string    body    Governance policy name.
  --selector.app
    optional    string    body    Application.
  --selector.environment
    optional    string    body    Environment.
  --selector.service
    optional    string    body    Optional. Governance is delivered to a microservice.
  --spec
    optional    object    body    Governance policy definition content.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE UpdateGovernancePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE UpdateGovernancePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "value",
    "selector": {
      "app": "value",
      "environment": "value",
      "service": "value"
    },
    "spec": "value"
  },
  "path": {
    "kind": "value",
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE UpdateGovernancePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Result message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
