# CreateVodTranscodingTask

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vod/transcodings`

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
  --important
    optional    boolean    body    -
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
  --projectId
    optional    string    body    -
  --reportUrl
    optional    string    body    -
  --subtitle.input.bucket
    optional    string    body    OBS bucket name
  --subtitle.input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --subtitle.input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --subtitle.input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --subtitle.inputs.[N].input.bucket
    optional    string    body    OBS bucket name
  --subtitle.inputs.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --subtitle.inputs.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --subtitle.inputs.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --subtitle.inputs.[N].language
    optional    string    body    Language label
  --subtitle.subtitle_type
    optional    integer    body    Subtitle file type. Possible values:
    
     - **0**: No subtitle file is generated.
     - **1**: external subtitle file.
     - **2**: WebVTT file.
  --thumbnail.out.bucket
    optional    string    body    OBS bucket name
  --thumbnail.out.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --thumbnail.out.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --thumbnail.out.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --thumbnail.params.amount
    optional    integer    body    A frame is considered a black frame if the proportion of black dots is greater than or equal to this value.
  --thumbnail.params.aspect_ratio
    optional    integer    body    Aspect ratio.
  --thumbnail.params.dots.[N]
    optional    array<integer>    body    Array of time points for capturing snapshots. Up to 10 time points are supported.
    
     Only one time point is supported for single snapshot capture.
  --thumbnail.params.dots_ms.[N]
    optional    array<integer>    body    Time point array of a specified time snapshot in synchronous snapshot mode, in milliseconds.
    
    For example, enter [1000] to capture the image frame at the 1000th ms position of the video. Only one time point is supported.
  --thumbnail.params.duration
    optional    integer    body    Capture duration when the sampling type is set to **TIME**. This parameter is used together with **time** and **start_time**, indicating that the first snapshot is captured at the time specified by **start_time** and snapshots are captured at the interval specified by **time** until the duration specified by this parameter elapses.
    
     Value range: [0, ToEnd] **ToEND** indicates that snapshot capture lasts until the end of the video.
    
    
     Default value: **ToEND**.
    
    
     Unit: second.
    
     > **0** indicates that snapshot capture lasts from **start_time** to the end of the video.
  --thumbnail.params.format
    optional    integer    body    Snapshot file format.
    
     The value is:
    
     1: jpg
  --thumbnail.params.frame_type
    optional    string    body    Type of the frame corresponding to a snapshot.
  --thumbnail.params.height
    optional    integer    body    Snapshot height
  --thumbnail.params.max_length
    optional    integer    body    The longest side of a snapshot. The other side of the snapshot is scaled proportionally with the longest side and input video pixel.
    
    
     Value range: [240, 3840]
    
    
     Unit: pixel
    
     >
     If this parameter, **width**, and **height** are all set, the values of **width** and **height** are used. If only this parameter is set, the value of this parameter is used.
    
     > If this parameter, **width**, and **height** are not set, the width and height of the input video are used.
  --thumbnail.params.output_filename
    optional    string    body    Snapshot file name.
    
    
     - If only one snapshot is captured (the sampling type is **DOTS** and only one time point is specified), the output file name is the specified snapshot file name.
    
    
     -
     If multiple snapshots are captured (the sampling type is **DOTS** and multiple time points are specified or the sampling type is **TIME**), an output file name is the specified snapshot file name followed by the time point, for example, **output_filename_10.jpg**.
    
    
     - If you specify the snapshots to be compressed into a TAR package, the output file name is the TAR package name.
  --thumbnail.params.start_time
    optional    integer    body    Start time if the sampling type is TIME. This parameter is used together with time.
    
     Default value: 0
    
     Unit: second
  --thumbnail.params.threshold
    optional    integer    body    A pixel value less than this value is considered a black dot.
  --thumbnail.params.time
    optional    integer    body    Interval for taking snapshots.
    
     Default value: 12
    
     Unit: second
  --thumbnail.params.type
    optional    string    body    Sampling type.
    
     Possible values:
     - **TIME**: Snapshots are captured at certain intervals.
     - **DOTS**: Snapshots are captured at specific time points. Select this type for single snapshot capture.
     - **DOTS_MS**: Snapshots are captured Specifies the millisecond value at a specified time point.
    
     Default value: **TIME**.
  --thumbnail.params.width
    optional    integer    body    Snapshot width
  --thumbnail.tar
    optional    integer    body    Whether to compress captured snapshots to a TAR package
    
     Possible values are:
     - 0: Yes
     - 1: No
  --trans_template_id.[N]
    optional    array<integer>    body    -
  --transcodingId
    optional    string    body    -
  --watermarks.[N].image_watermark.base
    optional    string    body    Video which the watermark is overlaid on.
    
     Possible values are:
     - input: The watermark is overlaid on the input video. The actual size of the output video is scaled proportionally based on the watermark size.
     - output: The watermark is overlaid on the output file.
  --watermarks.[N].image_watermark.dx
    optional    string    body    Horizontal offset between the start point of the watermark and the vertex of the output video.
    
    
     Possible values:
    
    
     - Integer: horizontal offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: horizontal offset ratio of the watermark start point to the video width. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video width is 1920 pixels, **dx** is set to **0.1**, and **referpos** is set to **TopRight**, the horizontal offset between the upper right corner of the watermark and the right vertex of the video is 192.
  --watermarks.[N].image_watermark.dy
    optional    string    body    Vertical offset between the start point of the watermark and the vertex of the output video.
    
    
     - Integer: vertical offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: vertical offset ratio of the watermark start point to the video height. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video height is 1080 pixels, **dy** is set to **0.1**, and **referpos** is set to **TopRight**, the vertical offset between the upper right corner of the watermark and the right vertex of the video is 108.
  --watermarks.[N].image_watermark.height
    optional    string    body    Watermark height.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark height (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video height and watermark heightA maximum of four decimal places are supported, for example, 0.9999.
  --watermarks.[N].image_watermark.image_process
    optional    string    body    How the image watermark is processed. This parameter is used only when type is set to Image.
    
     Possible values are:
     - Original: simple scaling
     - Grayed: Turn the color image to gray.
     - Transparent: transparent
  --watermarks.[N].image_watermark.random_time_max
    optional    string    body    Maximum rotation interval time
    
    Unit: s
  --watermarks.[N].image_watermark.random_time_min
    optional    string    body    Minimum rotation interval time
    
    Unit: s
  --watermarks.[N].image_watermark.referpos
    optional    string    body    Watermark position.
    
     Possible values are:
     - TopRight: upper right corner
     - TopLeft: upper left cornerBottom
     - Right: lower right corner
     - BottomLeft: lower left corner
  --watermarks.[N].image_watermark.timeline_duration
    optional    string    body    How long the watermark lasts, which is used together with timeline_start.
    
     Its value is a digit greater than or equal to 0.
    
     Default value: ToEND
    
     ToEND indicates that the watermark lasts until the end of the video.
  --watermarks.[N].image_watermark.timeline_start
    optional    string    body    Watermark start time, which is used together with timeline_duration.
    
     Its value is a digit.
    
     Unit: s
  --watermarks.[N].image_watermark.width
    optional    string    body    Watermark width.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark width (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video width and watermark widthA maximum of four decimal places are supported, for example, 0.9999.
  --watermarks.[N].input.bucket
    optional    string    body    OBS bucket name
  --watermarks.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --watermarks.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --watermarks.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --watermarks.[N].template_id
    optional    string    body    ID of a watermark template. You can call an API to create a watermark template.
  --watermarks.[N].text_context
    optional    string    body    Base64-coded text watermark.
    
     For example, if the text watermark to be added is "Test Text Watermark", the value is 5rWL6K+V5paH5a2X5rC05Y2w.
  --watermarks.[N].text_watermark.base
    optional    string    body    Video which the watermark is overlaid on.
     Possible values:
     - **input**: The watermark is overlaid on the input file. After transcoding, the size of the output file is scaled based on the aspect ratio of images.
     - **output**: The watermark is overlaid on the output file.
     Default value: **input**.
  --watermarks.[N].text_watermark.dx
    optional    string    body    Horizontal offset between the start point of the watermark and the vertex of the output video.
    
    
     Possible values:
    
    
     - Integer: horizontal offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: horizontal offset ratio of the watermark start point to the video width. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video width is 1920 pixels, **dx** is set to **0.1**, and **referpos** is set to **TopRight**, the horizontal offset between the upper right corner of the watermark and the right vertex of the video is 192.
  --watermarks.[N].text_watermark.dy
    optional    string    body    Vertical offset between the start point of the watermark and the vertex of the output video.
    
    
     - Integer: vertical offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: vertical offset ratio of the watermark start point to the video height. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video height is 1080 pixels, **dy** is set to **0.1**, and **referpos** is set to **TopRight**, the vertical offset between the upper right corner of the watermark and the right vertex of the video is 108.
  --watermarks.[N].text_watermark.font_color
    optional    string    body    Font color.
    
     Possible values:
     **black**, **blue**, **white**, **green**, **red**, **yellow**, **brown**, **gold**, **pink**, **orange**, and **purple**.
  --watermarks.[N].text_watermark.font_name
    optional    string    body    Font. Only **fzyouh** is supported.
  --watermarks.[N].text_watermark.font_size
    optional    integer    body    Font size.
    
     Value range: 4 to 120
  --watermarks.[N].text_watermark.random_time_max
    optional    string    body    Maximum rotation interval time
    
    Unit: s
  --watermarks.[N].text_watermark.random_time_min
    optional    string    body    Minimum rotation interval time
    
    Unit: s
  --watermarks.[N].text_watermark.referpos
    optional    string    body    Watermark position.
    
     Possible values are:
     - TopRight: upper right corner
     - TopLeft: upper left cornerBottom
     - Right: lower right corner
     - BottomLeft: lower left corner
  --watermarks.[N].text_watermark.timeline_duration
    optional    string    body    How long the watermark lasts, which is used together with timeline_start.
    
     Its value is a digit greater than or equal to 0.
    
     Default value: ToEND
    
     ToEND indicates that the watermark lasts until the end of the video.
  --watermarks.[N].text_watermark.timeline_start
    optional    string    body    Watermark start time, which is used together with timeline_duration.
    
     Its value is a digit.
    
     Unit: s
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateVodTranscodingTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateVodTranscodingTask --skeleton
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
    "important": true,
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
    "projectId": "string",
    "reportUrl": "string",
    "subtitle": {
      "input": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "inputs": [
        {
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "language": "string"
        }
      ],
      "subtitle_type": 0
    },
    "thumbnail": {
      "out": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "params": {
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
      "tar": 0
    },
    "trans_template_id": [
      {}
    ],
    "transcodingId": "string",
    "watermarks": [
      {
        "image_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "height": "string",
          "image_process": "string",
          "random_time_max": "string",
          "random_time_min": "string",
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string",
          "width": "string"
        },
        "input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "template_id": "string",
        "text_context": "string",
        "text_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "random_time_max": "string",
          "random_time_min": "string",
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string"
        }
      }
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
hcloud MPC CreateVodTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    integer    Task ID.
     If the returned status code is 200 OK, the value is the task ID generated after the task is accepted.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
