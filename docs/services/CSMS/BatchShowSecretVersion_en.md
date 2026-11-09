# BatchShowSecretVersion

This API is used to query plaintext secret values in batches. Only the latest secret value is obtained, that is, only the secret version whose status is **SYSCURRENT** is obtained.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/secrets/batch-get-secret-value`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name_list.[N]
    optional    array<string>    body    **Definition**
    Name of the secret whose value is to be obtained.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS BatchShowSecretVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS BatchShowSecretVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "secret_name_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS BatchShowSecretVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**
    Total number of returned secret versions.
    **Range**
    N/A
  versions.[N].version_metadata.id
    string    Secret version ID, which is unique under a secret object.
  versions.[N].version_metadata.create_time
    integer    Time when a secret version was created. The timestamp indicates the total seconds since January 1, 1970.
  versions.[N].version_metadata.expire_time
    integer    Expiration time of the secret version. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time. When the secret subscribes to the version expiration event type, the validity period is determined based on this parameter. This parameter is left blank by default.
  versions.[N].version_metadata.kms_key_id
    string    ID of the KMS CMK used to encrypt a secret version value.
  versions.[N].version_metadata.secret_name
    string    Secret name
  versions.[N].version_metadata.version_stages.[N]
    array<string>    Version status added to a secret version when the version is stored.
  versions.[N].secret_binary
    string    Plaintext of a binary secret encoded using Base64. CSMS encrypts the plaintext and stores it in the initial version of the secret.
    Type: Base64-encoded binary data object
  versions.[N].secret_string
    string    Plaintext of a text secret. CSMS encrypts the plaintext and stores it in the initial version of the secret.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "versions": [
    {
      "secret_string": "{\"AA\":\"AA\"}",
      "version_metadata": {
        "create_time": 1786671025000,
        "expire_time": null,
        "id": "v5",
        "kms_key_id": "6452d410-dbb7-4700-9c10-9ff1d470e132",
        "secret_name": "001123",
        "version_stages": [
          "SYSCURRENT"
        ]
      }
    },
    {
      "secret_string": "{\"AA2\":\"AA\"}",
      "version_metadata": {
        "create_time": 1786671025000,
        "expire_time": null,
        "id": "v2",
        "kms_key_id": "6452d410-dbb7-4700-9c10-9ff1d470e132",
        "secret_name": "001123",
        "version_stages": [
          "SYSCURRENT"
        ]
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
