# CreateEditingJobs

Create an editing task for cutting multiple video files into multiple video segments and merging these video segments into one video。
The video files to be edited must be stored in an OBS bucket in the same region as the media processing service, and the OBS bucket must be authorized。


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v2/{{project_id}}/editing/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --editing_settings.format
    optional    string    body    Output encapsulation format, HLS, MP4 (default MP4)
  --editing_settings.height
    optional    integer    body    Output the high or short side, integer type, the input decimal is rounded down, the default is 0, according to the source
    
    - When both Width and Height are 0, the resolution will be the source resolution;
    - When Width is 0 and Height is not 0, Width is scaled according to the source resolution;
    - When Width is not 0 and Height is 0, Height is scaled according to the source resolution;
    - When both Width and Height are not 0, the resolution is specified by the user.
  --editing_settings.reference
    optional    string    body    output reference datum, optional, empty by default
    
    - NONE The output resolution is based on the first input source, the bit rate is adaptive according to the output resolution, and the frame rate is fixed at 25fps
    - MAX_BITRATE is based on the input source parameters with the largest code rate
    - MAX_RESOLUTION is based on the input source parameters with the largest resolution
  --editing_settings.resolution_adaptation
    optional    string    body    Resolution adaptive strategy, options: OPEN, CLOSE (default OPEN)
    When the input is OPEN, width indicates the long side and height indicates the short side
    When the input is CLOSE, width means width and height means length
  --editing_settings.resolution_upsample
    optional    string    body    Resolution upsampling switch, options: ON, OFF (default OFF)
  --editing_settings.width
    optional    integer    body    Output width or length, integer type, input decimals rounded down, default 0, according to source
    
    - When the width and height are both 0, the resolution takes the source resolution;
    - When the width is 0 and the height is not 0, the width is scaled according to the source resolution;
    - When the width is not 0 and the height is 0, the height is scaled according to the source resolution;
    - When both width and height are non-zero, the resolution is specified by the user.
  --inputs.[N].input.bucket
    optional    string    body    OBS bucket name
  --inputs.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --inputs.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --inputs.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --inputs.[N].timeline_end
    optional    string    body    Cutting end time, unit: second.
  --inputs.[N].timeline_start
    optional    string    body    Cutting start time, unit: second.
  --metadata.[N].name
    optional    string    body    name of metadata
  --metadata.[N].value
    optional    string    body    value of metadata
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
    optional    string    body    user defined data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateEditingJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateEditingJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "editing_settings": {
      "format": "MP4",
      "height": 0,
      "reference": "NONE",
      "resolution_adaptation": "OPEN",
      "resolution_upsample": "ON",
      "width": 0
    },
    "inputs": [
      {
        "input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "timeline_end": "string",
        "timeline_start": "string"
      }
    ],
    "metadata": [
      {
        "name": "string",
        "value": "string"
      }
    ],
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
hcloud MPC CreateEditingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
