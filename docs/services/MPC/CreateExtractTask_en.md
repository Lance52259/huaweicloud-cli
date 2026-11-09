# CreateExtractTask

This API is used to create a task to parse the metadata of a video file.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/extract-metadata`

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
  --sync
    optional    integer    body    Whether to enable synchronous processing.
     - **0**: Synchronous processing is not enabled. Video metadata is not synchronized. It is queued for processing.
     - **1**: Synchronous processing is enabled. Video metadata is synchronized.
    
     Default value: **0**.
  --user_data
    optional    string    body    Custom user data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateExtractTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateExtractTask --skeleton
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
    "sync": 0,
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
hcloud MPC CreateExtractTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
  status
    string    Task status.
  create_time
    string    Task creation time.
  output.bucket
    string    OBS bucket name
  output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  output_file_name
    string    Output file name.
  description
    string    Task description. If a task is abnormal, this parameter indicates error details.
  metadata.size
    integer    File size
  metadata.duration_ms
    number    Video duration (unit: second), with decimal places.
  metadata.duration
    integer    Video duration
    Unit: s
  metadata.format
    string    File container format
  metadata.md5
    string    The MD5 value of the video.
  metadata.bitrate
    integer    Total bitrate. Unit: bit/s.
  metadata.video.[N].width
    integer    Video width
  metadata.video.[N].height
    integer    Video height
  metadata.video.[N].bitrate
    integer    Video bitrate, in kbit/s
  metadata.video.[N].bitrate_bps
    integer    Video bitrate, in bit/s
  metadata.video.[N].frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  metadata.video.[N].codec
    string    Video codec
  metadata.video.[N].dynamic_range
    string    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  metadata.video.[N].peak_bitrate
    integer    -
  metadata.video.[N].duration
    string    Video stream duration.unit:Second
  metadata.video.[N].duration_ms
    string    Video stream duration.unit:millisecond
  metadata.video.[N].rotate
    number    The angle to choose when shooting video.unit:degree
  metadata.audio.[N].language
    string    Audio track language.
  metadata.audio.[N].codec
    string    Audio codec
  metadata.audio.[N].sample
    integer    Audio sampling rate
  metadata.audio.[N].channels
    integer    Number of audio channels
  metadata.audio.[N].sky_switch
    integer    Whether up-firing audio is enabled.
  metadata.audio.[N].bitrate
    integer    Audio bitrate, in kbit/s
  metadata.audio.[N].bitrate_bps
    integer    Audio bitrate, in bit/s
  metadata.audio.[N].volume_adjust
    string    -
  metadata.audio.[N].volume
    string    -
  metadata.audio.[N].file_size
    integer    -
  metadata.audio.[N].duration
    string    Video stream duration.unit:Second
  metadata.audio.[N].duration_ms
    string    Video stream duration.unit:millisecond
  metadata.audio.[N].embed_video
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "string",
  "description": "string",
  "metadata": "string",
  "output": {
    "bucket": "string",
    "file_name": "string",
    "location": "string",
    "object": "string"
  },
  "output_file_name": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
