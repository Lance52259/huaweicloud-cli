# CreateThumbnailsTask

This API is used to create a snapshot task to capture snapshots from a video at every set interval.Ensure that an input media file is stored in an OBS bucket in the same region as MPC and the permission to access the OBS bucket has been granted.
 Constraints: Currently, only animated GIF files can be generated.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/thumbnails`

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
  --x-vod-projectId
    optional    string    header    example
  --input.bucket
    required    string    body    OBS bucket name
  --input.location
    required    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --input.object
    required    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --output.bucket
    required    string    body    OBS bucket name
  --output.location
    required    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --output.object
    required    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --canonical_grant_id
    optional    string    body    Domain ID of the user
  --domain_name
    optional    string    body    Domain name
  --input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --original_dir
    optional    integer    body    Whether to use the original output directory.
    
     Possible values are:
     - 0: The original output directory is not used. A random directory is added to the end of the output directory to prevent the snapshot file with the same outputUri from being overwritten.
     - 1: The original output directory is used.
  --output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --project_id
    optional    string    body    example
  --sync
    optional    integer    body    Whether to use the original output directory.
    
     Possible values:
     - **0**: The original output directory is not used. A random directory is added to the end of the delivered output directory to prevent the snapshots with the same output URI from being overwritten.
     - **1**: The original output directory is used.
     Default value: **0**.
  --tar
    optional    integer    body    Whether to enable synchronous processing. Synchronous processing quickly locates the snapshot position to take a snapshot.
    
     Possible values:
     - **0**: Synchronous processing is not enabled. Video metadata is not synchronized. It is queued for processing.
     - **1**: Synchronous processing is enabled. Currently, only one snapshot can be captured at each interval.
     Default value: **0**.
  --tenant_project_id
    optional    string    body    example
  --thumbnail_para.amount
    optional    integer    body    A frame is considered a black frame if the proportion of black dots is greater than or equal to this value.
  --thumbnail_para.aspect_ratio
    optional    integer    body    Aspect ratio.
  --thumbnail_para.dots.[N]
    optional    array<integer>    body    Array of time points for capturing snapshots. Up to 10 time points are supported.
    
     Only one time point is supported for single snapshot capture.
  --thumbnail_para.dots_ms.[N]
    optional    array<integer>    body    Time point array of a specified time snapshot in synchronous snapshot mode, in milliseconds.
    
    For example, enter [1000] to capture the image frame at the 1000th ms position of the video. Only one time point is supported.
  --thumbnail_para.duration
    optional    integer    body    Capture duration when the sampling type is set to **TIME**. This parameter is used together with **time** and **start_time**, indicating that the first snapshot is captured at the time specified by **start_time** and snapshots are captured at the interval specified by **time** until the duration specified by this parameter elapses.
    
     Value range: [0, ToEnd] **ToEND** indicates that snapshot capture lasts until the end of the video.
    
    
     Default value: **ToEND**.
    
    
     Unit: second.
    
     > **0** indicates that snapshot capture lasts from **start_time** to the end of the video.
  --thumbnail_para.format
    optional    integer    body    Snapshot file format.
    
     The value is:
    
     1: jpg
  --thumbnail_para.frame_type
    optional    string    body    Type of the frame corresponding to a snapshot.
  --thumbnail_para.height
    optional    integer    body    Snapshot height
  --thumbnail_para.max_length
    optional    integer    body    The longest side of a snapshot. The other side of the snapshot is scaled proportionally with the longest side and input video pixel.
    
    
     Value range: [240, 3840]
    
    
     Unit: pixel
    
     >
     If this parameter, **width**, and **height** are all set, the values of **width** and **height** are used. If only this parameter is set, the value of this parameter is used.
    
     > If this parameter, **width**, and **height** are not set, the width and height of the input video are used.
  --thumbnail_para.output_filename
    optional    string    body    Snapshot file name.
    
    
     - If only one snapshot is captured (the sampling type is **DOTS** and only one time point is specified), the output file name is the specified snapshot file name.
    
    
     -
     If multiple snapshots are captured (the sampling type is **DOTS** and multiple time points are specified or the sampling type is **TIME**), an output file name is the specified snapshot file name followed by the time point, for example, **output_filename_10.jpg**.
    
    
     - If you specify the snapshots to be compressed into a TAR package, the output file name is the TAR package name.
  --thumbnail_para.start_time
    optional    integer    body    Start time if the sampling type is TIME. This parameter is used together with time.
    
     Default value: 0
    
     Unit: second
  --thumbnail_para.threshold
    optional    integer    body    A pixel value less than this value is considered a black dot.
  --thumbnail_para.time
    optional    integer    body    Interval for taking snapshots.
    
     Default value: 12
    
     Unit: second
  --thumbnail_para.type
    optional    string    body    Sampling type.
    
     Possible values:
     - **TIME**: Snapshots are captured at certain intervals.
     - **DOTS**: Snapshots are captured at specific time points. Select this type for single snapshot capture.
     - **DOTS_MS**: Snapshots are captured Specifies the millisecond value at a specified time point.
    
     Default value: **TIME**.
  --thumbnail_para.width
    optional    integer    body    Snapshot width
  --user_data
    optional    string    body    Custom user data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateThumbnailsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateThumbnailsTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "canonical_grant_id": "string",
    "domain_name": "string",
    "input": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "original_dir": 0,
    "output": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "project_id": "string",
    "sync": 0,
    "tar": 0,
    "tenant_project_id": "string",
    "thumbnail_para": {
      "amount": 0,
      "aspect_ratio": 0,
      "dots": [
        {}
      ],
      "dots_ms": [
        {}
      ],
      "duration": 0,
      "format": 0,
      "frame_type": "INTRA",
      "height": 0,
      "max_length": 0,
      "output_filename": "string",
      "start_time": 0,
      "threshold": 0,
      "time": 0,
      "type": "TIME",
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
hcloud MPC CreateThumbnailsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID
  status
    string    Task status
  create_time
    string    Time when a task is created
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
    string    Snapshot file name
  thumbnail_time
    string    Capture time
  description
    string    Task description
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
