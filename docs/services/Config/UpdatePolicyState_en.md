# UpdatePolicyState

This API is used to update compliance result of resources under an account.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/policy-states`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --compliance_state
    required    string    body    Specifies the compliance status.
  --evaluation_hash
    required    string    body    Specifies the evaluation hash.
  --evaluation_time
    required    string    body    Specifies the evaluation time.
  --policy_assignment_id
    required    string    body    Specifies the policy assignment id.
  --trigger_type
    required    string    body    Specifies the trigger type.
  --policy_assignment_name
    optional    string    body    Specifies the policy assignment name.
  --policy_resource.domain_id
    optional    string    body    Specifies the ID of the user that the resource belongs to.
  --policy_resource.region_id
    optional    string    body    Specifies the region ID.
  --policy_resource.resource_id
    optional    string    body    Specifies the resource ID.
  --policy_resource.resource_name
    optional    string    body    Specifies the resource name.
  --policy_resource.resource_provider
    optional    string    body    Specifies the provider name.
  --policy_resource.resource_type
    optional    string    body    Specifies the resource type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdatePolicyState --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdatePolicyState --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "compliance_state": "NonCompliant",
    "evaluation_hash": "string",
    "evaluation_time": "string",
    "policy_assignment_id": "string",
    "policy_assignment_name": "string",
    "policy_resource": {
      "domain_id": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "resource_provider": "string",
      "resource_type": "string"
    },
    "trigger_type": "resource"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdatePolicyState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Specifies the user ID.
  region_id
    string    Specifies the ID of the region that the resource belongs to.
  resource_id
    string    Specifies the resource ID.
  resource_name
    string    Specifies the resource name.
  resource_provider
    string    Specifies the cloud service name.
  resource_type
    string    Specifies the resource type.
  trigger_type
    string    Specify the trigger type. The options are "resource" and "period"
  compliance_state
    string    Specifies the compliance status.
  policy_assignment_id
    string    Specifies the policy assignment ID.
  policy_assignment_name
    string    Specifies the policy assignment name.
  policy_definition_id
    string    Specifies the policy ID.
  evaluation_time
    string    Specifies the compliance evaluation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compliance_state": "string",
  "domain_id": "string",
  "evaluation_time": "string",
  "policy_assignment_id": "string",
  "policy_assignment_name": "string",
  "policy_definition_id": "string",
  "region_id": "string",
  "resource_id": "string",
  "resource_name": "string",
  "resource_provider": "string",
  "resource_type": "string",
  "trigger_type": "string"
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
