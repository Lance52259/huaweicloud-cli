# ListGovernancePolicys

This API is used to query the governance policy list.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v3/{{project_id}}/govern/governance/display`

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
  --environment
    required    string    query    Environment. Value **all** indicates to query all environments.
  --app
    optional    string    query    Application.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE ListGovernancePolicys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE ListGovernancePolicys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "environment": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE ListGovernancePolicys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].matchGroup.name
    string    Traffic name.
  [N].matchGroup.status
    string    Enabling status. Value: enabled or disabled.
  [N].matchGroup.selector.environment
    string    Environment.
  [N].matchGroup.selector.app
    string    Application.
  [N].matchGroup.selector.service
    string    Optional. Governance is delivered to a microservice.
  [N].matchGroup.spec.alias
    string    Feature name.
  [N].matchGroup.spec.matches.[N].name
    string    Condition name.
  [N].matchGroup.spec.matches.[N].apiPath
    object    Matched **PATH**.
  [N].matchGroup.spec.matches.[N].headers
    object    Matched **Headers**.
  [N].matchGroup.spec.matches.[N].method.[N]
    array<string>    Matched **Method**.
  [N].matchGroup.spec.matches.[N].serviceName
    string    Matched microservice name.
  [N].policies.[N].id
    string    Governance policy ID.
  [N].policies.[N].name
    string    Governance policy name.
  [N].policies.[N].kind
    string    Governance kind. Value: retry, rate-limiting, loadbalance, circuit-breaker, instance-isolation, fault-injection, or bulkhead.
  [N].policies.[N].status
    string    Enabling status. Value: enabled or disabled.
  [N].policies.[N].selector.environment
    string    Environment.
  [N].policies.[N].selector.app
    string    Application.
  [N].policies.[N].selector.service
    string    Optional. Governance is delivered to a microservice.
  [N].policies.[N].spec
    object    Governance policy definition content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "matchGroup": {
      "name": "",
      "selector": {
        "app": "string",
        "environment": "string",
        "service": "string"
      },
      "spec": {
        "alias": "string",
        "matches": [
          {
            "apiPath": {},
            "headers": {},
            "method": [
              "string"
            ],
            "name": "string",
            "serviceName": "string"
          }
        ]
      },
      "status": "enabled"
    },
    "policies": [
      {
        "id": "string",
        "kind": "string",
        "name": "string",
        "selector": {
          "app": "string",
          "environment": "string",
          "service": "string"
        },
        "spec": {},
        "status": "string"
      }
    ]
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
