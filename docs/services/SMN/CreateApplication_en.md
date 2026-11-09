# CreateApplication

This API is used to create a platform application.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Specifies the application name.
    
    The name can contain a maximum of 64 characters, including only letters, underscores (_), and digits.
  --platform
    required    string    body    Specifies the application platform.
    
    Only HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
  --platform_credential
    required    string    body    For HMS, set it to the app secret,
    which contains 32 to 64 characters and includes letters and digits only.
    
    For APNS and APNS_SANDBOX, set it to the certificate private key,
    which is encoded using Base64 and cannot exceed 8 KB.
  --platform_principal
    required    string    body    For HMS, set it to the app ID, which contains a maximum of 20 characters, including only letters and digits.
    For APNS and APNS_SANDBOX, set it to the platform certificate, which is encoded using Base64 and cannot exceed 8 KB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN CreateApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN CreateApplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "application_name",
    "platform": "HMS",
    "platform_credential": "appSecret",
    "platform_principal": "appId"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  application_urn
    string    Specifies the unique resource ID of an application.
  application_id
    string    Specifies the application resource ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "application_id": "a3a4643dc12b4g77ad6e35a16002558c",
  "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name002",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
