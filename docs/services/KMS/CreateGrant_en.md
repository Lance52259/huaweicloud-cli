# CreateGrant

- Description: This API is used to create a grant. A grantee can perform operations on a granted key.
- Note:
   - The aliases of default master keys (aliases ended with **/default**) cannot be granted.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/create-grant`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --grantee_principal
    required    string    body    Indicates the ID of the authorized user. The value is between 1 to 64 bytes and meets the regular expression **^[a-zA-Z0-9]{1,64}$**.
    Example: 0d0466b00d0466b00d0466b00d0466b0
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --operations.[N]
    required    array<string>    body    List of granted operations.
    Values: **create-datakey**, **create-datakey-without-plaintext**, **encrypt-datakey**, **decrypt-datakey**, **describe-key**, **create-grant**, **retire-grant**, **encrypt-data**, **decrypt-data**
    A value containing only **create-grant** is invalid.
     - create-datakey: Creating a DEK
     - create-datakey-without-plaintext: Creating a Plaintext-free DEK
     - encrypt-datakey: Encrypting a DEK
     - decrypt-datakey: Decrypting a DEK
     - describe-key: Querying Key Details
     - retire-grant: Creating a Grant
     - encrypt-data: Encrypting Data
     - decrypt-data: Decrypting Data
  --grantee_principal_type
    optional    string    body    Authorization type. Values: user, domain. The default value is **user**.
  --name
    optional    string    body    Grant name. The value can contain 1 to 255 characters and matches the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**.
  --retiring_principal
    optional    string    body    Indicates the ID of the retiring user. The value is between 1 to 64 bytes and meets the regular expression **^[a-zA-Z0-9]{1,64}$**.
    Example: 0d0466b00d0466b00d0466b00d0466b0
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: **919c82d4-8046-4722-9094-35c3c6524cff**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateGrant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateGrant --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "grantee_principal": "string",
    "grantee_principal_type": "user",
    "key_id": "string",
    "name": "string",
    "operations": [
      {}
    ],
    "retiring_principal": "string",
    "sequence": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateGrant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  grant_id
    string    Grant ID, which contains 64 bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "grant_id": "7c9a3286af4fcca5f0a385ad13e1d21a50e27b6dbcab50f37f30f93b8939827d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
