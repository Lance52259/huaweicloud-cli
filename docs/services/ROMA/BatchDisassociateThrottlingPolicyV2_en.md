# BatchDisassociateThrottlingPolicyV2

This API is used to unbind request throttling policies from APIs.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/throttle-bindings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action
    required    string    query    The value must be delete.
  --throttle_bindings.[N]
    optional    array<string>    body    Request throttling policy binding records to be canceled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA BatchDisassociateThrottlingPolicyV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA BatchDisassociateThrottlingPolicyV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "throttle_bindings": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA BatchDisassociateThrottlingPolicyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure.[N].api_id
    string    ID of an API from which a policy fails to be unbound.
  failure.[N].api_name
    string    Name of the API from which a policy fails to be unbound.
  failure.[N].bind_id
    string    ID of a binding record that fails to be canceled.
  failure.[N].error_code
    string    Error code displayed for a binding failure.
  failure.[N].error_msg
    string    Error message displayed for a binding failure.
  success_count
    integer    Number of request throttling policies that have been successfully unbound from APIs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "bind_id": "b11e5970f732440dbea647580647d57f",
      "error_code": "APIG.3012",
      "error_msg": "The request throttling policy binding record does not exist"
    }
  ],
  "success_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "parameter action should be \\\"delete\\\""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
