# CreateEncryptTask

This API is used to create an encryption task. The API has been discarded.

 Constraints:
 - Only transcoded files are encrypted.
 - A file to be encrypted must be an .m3u8 or .mpd file.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/encryptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --encryption.dash_encrypt.algorithm
    optional    string    body    -
  --encryption.dash_encrypt.drm_name
    optional    string    body    -
  --encryption.dash_encrypt.drm_system_id
    optional    string    body    -
  --encryption.dash_encrypt.encrypt_audio
    optional    boolean    body    -
  --encryption.dash_encrypt.iv
    optional    string    body    -
  --encryption.dash_encrypt.key
    optional    string    body    -
  --encryption.dash_encrypt.kid
    optional    string    body    -
  --encryption.dash_encrypt.manifest
    optional    string    body    -
  --encryption.dash_encrypt.pssh
    optional    string    body    -
  --encryption.hls_encrypt.algorithm
    optional    string    body    Encryption algorithm.
    
     Possible values are:
     - AES-128-CTR
     - AES-128-CBC
     - SM4CBC
    
     Default value: AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    Initial vector, which is a random number in base64Binary format
  --encryption.hls_encrypt.key
    optional    string    body    Content encryption key, which is in base64Binary format
  --encryption.hls_encrypt.url
    optional    string    body    Address of Key Management Service (KMS) used by the tenant
  --encryption.multidrm.content_id
    optional    string    body    example
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    example
  --encryption.multidrm.emi
    optional    integer    body    example
  --encryption.multidrm.encrypt_audio
    optional    integer    body    example
  --encryption.multidrm.streaming_mode
    optional    string    body    example
  --encryption.preview_duration
    optional    integer    body    example
  --input.bucket
    optional    string    body    OBS bucket name
  --input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --output.bucket
    optional    string    body    OBS bucket name
  --output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --user_data
    optional    string    body    Custom user data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateEncryptTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateEncryptTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "encryption": {
      "dash_encrypt": {
        "algorithm": "string",
        "drm_name": "string",
        "drm_system_id": "string",
        "encrypt_audio": true,
        "iv": "string",
        "key": "string",
        "kid": "string",
        "manifest": "string",
        "pssh": "string"
      },
      "hls_encrypt": {
        "algorithm": "string",
        "iv": "string",
        "key": "string",
        "url": "string"
      },
      "multidrm": {
        "content_id": "string",
        "drm_list": [
          {}
        ],
        "emi": 0,
        "encrypt_audio": 0,
        "streaming_mode": "DASH"
      },
      "preview_duration": 0
    },
    "input": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "output": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "user_data": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateEncryptTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": 100211
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
