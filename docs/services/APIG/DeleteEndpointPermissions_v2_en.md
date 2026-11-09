# DeleteEndpointPermissions

This API is used to delete whitelist records of a gateway's VPC endpoint service in batches.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/permissions/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --permissions.[N]
    required    array<string>    body    Whitelist records. Each whitelist record is in the format of "iam:domain::Authorized_account_ID".
    
    The account ID contains 32 characters, including only letters (a–f) and digits. An asterisk (*) means that all users have access.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG DeleteEndpointPermissions/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG DeleteEndpointPermissions/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permissions": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG DeleteEndpointPermissions/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N]
    array<string>    Whitelist records. Each whitelist record is in the format of "iam:domain::Authorized_account_ID".
    
    The account ID contains 32 characters, including only letters (a–f) and digits. An asterisk (*) means that all users have access.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    "iam:domain::930ba6b0ea64457e8ed1861e596c7a9a"
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7314",
  "error_msg": "Endpoint service not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9007",
  "error_msg": "Failed to execute VCPEP request"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
