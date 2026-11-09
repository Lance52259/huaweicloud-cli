# UpdateServiceSpecificCredentialV5

This API is used to update the status or description of a service-specific credential.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/users/{{user_id}}/service-specific-credentials/{{credential_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --credential_id
    required    string    path    **Definition**
    ID of a service-specific credential.
    
    **Constraints**
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --user_id
    required    string    path    **Definition**
    IAM user ID.
    
    **Constraints**
    The user ID must exist and be valid.
    
    **Range**
    64 bits
    
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of the credential to be set. Specify either **status** or **description**.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 0 to 255 characters and must comply with the regular expression ^[^@#%&<>\\\$\^\*]*$.
    
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Credential status. You cannot manually set the status to **expired**. (The system automatically sets the status to **expired** when a credential expires.) Specify either **status** or **description**.
    
    **Constraints**
    N/A
    
    **Range**
    The value can be **active** or **inactive**.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "status": "active"
  },
  "path": {
    "credential_id": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdateServiceSpecificCredentialV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
