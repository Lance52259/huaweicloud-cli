# CreateBucketCredential

Generates bucket credential information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/buckets/actions/create-credential`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_name
    required    string    body    Complete file name. Characters such as :^;|~`{}[]<> are not allowed.
```

## Examples

```bash
hcloud Workspace CreateBucketCredential --cli-profile=profileName --project_id=value --file_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server_end_point
    string    Accessed service endpoint.
  bucket_name
    string    Name of the bucket for storage.
  object_path
    string    OBS object path.
    Note: **path** is the complete path of the object in OBS.
    For example, the bucket has the following directory structure:
      Bucket:
        ├─dir1
        | ├─object1.txt
        | └─object2.txt
        └─object3.txt
    Path of object 1: **dir1/object1.txt**
    Path of object 2: **dir1/object2.txt**
    Path of object 3: **object3.txt**
  policy.version
    string    Version number.
  policy.statement.effect
    string    Status:
    **Allow**: allowed
    **Deny**: disallowed
  policy.statement.action.[N]
    array<string>    All granted permissions.
  policy.statement.resource.[N]
    array<string>    Accessible resource.
  credential.access
    string    Access key.
  credential.secret
    string    Secret key.
  credential.security_token
    string    Security verification token.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket_name": "",
  "credential": {
    "access": "nvf***********390",
    "secret": "nvf***********390",
    "security_token": "nvf***********390"
  },
  "object_path": "app-file/xxxx.exe",
  "policy": {
    "statement": {
      "action": [
        "obs:object:PutObject"
      ],
      "effect": "Allow",
      "resource": [
        "obs:*:*:object:file/xxx.exe"
      ]
    },
    "version": "1.1"
  },
  "server_end_point": "obs.cn-north-xx.myhuaweicloud.com"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
