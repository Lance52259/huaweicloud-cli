# UpdatePolicyInstance

This API is used to update a specific policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/policyinstances/{{policyinstanceid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policyinstanceid
    required    string    path    Policy instance ID
  --constraintTemplateID
    optional    string    body    Policy template ID
  --enforcementAction
    optional    string    body    Policy enforcement action. The options are **warn** and **deny**.
  --namespaces.[N]
    optional    array<string>    body    Namespace
  --parameters
    optional    object    body    Policy instance parameters
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdatePolicyInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdatePolicyInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "constraintTemplateID": "value",
    "enforcementAction": "value",
    "namespaces": [
      {}
    ],
    "parameters": "value"
  },
  "path": {
    "policyinstanceid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdatePolicyInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobID
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobID": "ae4e4da4-92f7-48c9-822d-6a9978d30d16"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
