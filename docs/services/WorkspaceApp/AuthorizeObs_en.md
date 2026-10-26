# AuthorizeObs

Obtains the temporary AK/SK uploaded to an OBS bucket.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-warehouse/action/authorize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_file_name
    required    string    body    Application name. Requirements:
    1. The file name prefix consists of visible characters and spaces and cannot contain only spaces.
    2. Contains 1 to 255 characters.
    3. Ends with .msi, .exe, .zip, or .rar.
```

## Examples

```bash
hcloud WorkspaceApp AuthorizeObs --cli-profile=profileName --project_id=value --app_file_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  server_end_point
    string    Accessed service endpoint.
  bucket_name
    string    Name of the stored bucket.
  directory
    string    Storage directory.
  ak
    string    Obtained AK.
  sk
    string    Obtained SK.
  expires_at
    string    Expiration time of the AK/SK and security token.
  policy.version
    string    Version number.
  policy.statement.effect
    string    Status (normal or disabled). Options:
    - **Allow**: normal
    - **Deny**: disabled.
  policy.statement.action.[N]
    array<string>    All granted permissions.
  policy.statement.resource.[N]
    array<string>    Accessible resource.
  security_token
    string    Security verification token, which is a string encrypted using the obtained AK and SK.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ak": "5BJ**********30",
  "bucket_name": "wks-app-test123456",
  "directory": "file/Postman.exe",
  "expires_at": "2020-01-08T03:16:01:599000Z",
  "policy": {
    "statement": {
      "action": [
        "obs:object:putObject",
        "obs:object:deleteObject"
      ],
      "effect": "Allow",
      "resource": [
        "obs:*:*:object:wks-app-test123456/file/Postman.exe"
      ]
    },
    "version": "1.1"
  },
  "security_token": "ggp**********iwi",
  "server_end_point": "https://obs.cn-nor***huaweicloud.com",
  "sk": "2yB**********5gt"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
