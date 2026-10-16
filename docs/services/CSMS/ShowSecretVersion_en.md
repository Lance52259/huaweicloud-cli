# ShowSecretVersion

This API is used to query information about a specified secret version and plaintext secret values in the version. Only secrets in the ENABLED state can be queried.
You can use /v1/{project_id}/secrets/{secret_name}/versions/latest (that is, set {version_id} in the URL of the current interface to latest) to access the secret value of the latest version.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/secrets/{{secret_name}}/versions/{{version_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Secret name
  --version_id
    required    string    path    Version identifier of a secret.
```

## Examples

```bash
hcloud CSMS ShowSecretVersion --cli-profile=profileName --project_id=value --secret_name=value --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.version_metadata.id
    string    Secret version ID, which is unique under a secret object.
  version.version_metadata.create_time
    integer    Time when a secret version was created. The timestamp indicates the total seconds since January 1, 1970.
  version.version_metadata.expire_time
    integer    Expiration time of the secret version. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time. When the secret subscribes to the version expiration event type, the validity period is determined based on this parameter. This parameter is left blank by default.
  version.version_metadata.kms_key_id
    string    ID of the KMS CMK used to encrypt a secret version value.
  version.version_metadata.secret_name
    string    Secret name
  version.version_metadata.version_stages.[N]
    array<string>    Version status added to a secret version when the version is stored.
  version.secret_binary
    string    Plaintext of a binary secret encoded using Base64. CSMS encrypts the plaintext and stores it in the initial version of the secret.
    Type: Base64-encoded binary data object
  version.secret_string
    string    Plaintext of a text secret. CSMS encrypts the plaintext and stores it in the initial version of the secret.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": {
    "secret_string": {
      "\\\"demo_key\\\":\\\"demo_value\\\"": null
    },
    "version_metadata": {
      "create_time": 1581507580000,
      "id": "v6",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "secret_name": "secret-name-demo",
      "version_stages": [
        "pending",
        "used"
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
