# BatchDeleteRemediationExceptions

This API is used to batch delete remediation exceptions.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-exception/delete`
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
  --exceptions.[N].resource_id
    required    string    body    Resource ID.
  --exceptions.[N].message
    optional    string    body    The reason for adding an exception.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config BatchDeleteRemediationExceptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config BatchDeleteRemediationExceptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "exceptions": [
      {
        "message": "string",
        "resource_id": "string"
      }
    ]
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
hcloud Config BatchDeleteRemediationExceptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
