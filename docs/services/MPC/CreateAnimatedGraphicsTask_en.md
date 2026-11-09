# CreateAnimatedGraphicsTask

This API is used to create an animated GIF task to convert a complete video file or part of a video file into an animated GIF file.
 Ensure that an input media file is stored in an OBS bucket in the same region as MPC and the permission to access the OBS bucket has been granted.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/animated-graphics`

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
  --output_param.end
    optional    integer    body    End time
    
     Unit: millisecond
    
     The difference between end and start cannot exceed 60 seconds.
  --output_param.format
    optional    string    body    Format of an output file. Currently, only GIF format is supported.
  --output_param.frame_rate
    optional    integer    body    Frame rate of the output file.
    
     Value range: 1 to 75
  --output_param.height
    optional    integer    body    Height of an output file.
    
     The value is -1, 0, or a multiple of 2 from 32 to 2,160.
    
     >- If this parameter is set to -1, the height is adjusted based on the width. In this case, width cannot be -1 or 0.
     >- If this parameter is set to 0, the height of the input video is used. In this case, width can only be 0.
  --output_param.start
    optional    integer    body    Start time
    
     Unit: millisecond
  --output_param.width
    optional    integer    body    Width of an output file.
    
     The value is -1, 0, or a multiple of 2 from 32 to 3,840.
    
     >- If this parameter is set to -1, the width is adjusted based on the height. In this case, height cannot be -1 or 0.
     >- If this parameter is set to 0, the width of the input video is used. In this case, height can only be 0.
  --user_data
    optional    string    body    Custom user data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateAnimatedGraphicsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateAnimatedGraphicsTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "output_param": {
      "end": 0,
      "format": "gif",
      "frame_rate": 0,
      "height": 0,
      "start": 0,
      "width": 0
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
hcloud MPC CreateAnimatedGraphicsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": 100211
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
