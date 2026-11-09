# CreateSecretVersion

Creates a new secret version in the specified secret to encrypt and keep the new secret value. By default, The latest secret version in **SYSCURRENT** state. The previous version is in the **SYSPREVIOUS** state. You can overwrite the default behavior by specifying the **VersionStage** parameter.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/secrets/{{secret_name}}/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Secret name
  --expire_time
    optional    integer    body    Expiration time of the secret version. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the current time. Value based on which the validity period is determined when the secret subscribes to the version expiration event type. This parameter is left blank by default.
  --secret_binary
    optional    string    body    Value of a new secret. The value is encrypted and stored in the initial version of the secret.
    Type: Base64-encoded binary data object
    Constraint: Either **secret_binary** or **secret_string** must be configured. The maximum size is 32 KB.
  --secret_string
    optional    string    body    Value of a new secret. The value is encrypted and stored in the initial version of the secret.
    Constraint: Either **secret_binary** or **secret_string** must be configured. The maximum size is 32 KB.
  --version_stages.[N]
    optional    array<string>    body    Version status added to a secret version when the version is stored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS CreateSecretVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS CreateSecretVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "expire_time": 1581507580000,
    "secret_binary": "this is a demo secret binary",
    "secret_string": "this is a demo secret string",
    "version_stages": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "secret_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS CreateSecretVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  version_metadata.id
    string    Secret version ID, which is unique under a secret object.
  version_metadata.create_time
    integer    Time when a secret version was created. The timestamp indicates the total seconds since January 1, 1970.
  version_metadata.expire_time
    integer    Expiration time of the secret version. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time. When the secret subscribes to the version expiration event type, the validity period is determined based on this parameter. This parameter is left blank by default.
  version_metadata.kms_key_id
    string    ID of the KMS CMK used to encrypt a secret version value.
  version_metadata.secret_name
    string    Secret name
  version_metadata.version_stages.[N]
    array<string>    Version status added to a secret version when the version is stored.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version_metadata": {
    "create_time": 1581507580000,
    "id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
    "secret_name": "secret-name-demo",
    "version_stages": [
      "pending",
      "used"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
