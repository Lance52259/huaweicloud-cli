# EncryptCluster

This API is used to convert a cluster to an encrypted cluster. Constraint: The minimum version that supports cluster encryption is 8.0.0. The minimum guestAgent version that supports cluster encryption is 8.3.0.200.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/encrypt`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --encrypt.crypt_algorithm
    optional    string    body    Encryption type.
    - generalCipher: AES-CBC algorithm encryption.
    - SMcompatible: SM4 algorithm encryption.
  --encrypt.master_key_id
    optional    string    body    KMS key ID.
  --encrypt.master_key_name
    optional    string    body    KMS key name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS EncryptCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS EncryptCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "encrypt": {
      "crypt_algorithm": "string",
      "master_key_id": "string",
      "master_key_name": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS EncryptCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9080d08cc99d28018ccd139e942498"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
