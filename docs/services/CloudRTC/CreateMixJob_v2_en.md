# CreateMixJob

Creates and starts a mixed stream recording job.

Both audio-only recording and audio & video recording are supported.

- Audio-only recording

If encode_template is set to audio_only, the three parties with the loudest voices are dynamically selected during audio stream mixing.

Leave layout_template, layout_panes, and other video-related parameters empty.

- Audio & video recording (including desktop sharing)

  If encode_template is not audio_only, layout_template and layout_panes must not be left empty.

  The three parties with the loudest voices are dynamically selected during audio stream mixing.

  The name of the stream mixing recording triggered by the API is in the format of {jobtype}\_{jobid}\_{roomid}, in which the value of jobtype is **m**, indicating that the stream mixing recording is triggered.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `POST /v2/apps/{{app_id}}/mix-stream-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app_id
    required    string    path    Application ID.
  --mix_param.encode_template
    required    string    body    Name of the encoding template.
    - 1920*1080_30_4620: The output stream is 1080p, the frame rate is 30 FPS, and the bitrate is 4.62 Mbit/s.
    - 1920*1080_30_3150: The output stream is 1080p, the frame rate is 30 FPS, and the bitrate is 3.15 Mbit/s.
    - 1920*1080_15_3460: The output stream is 1080p, the frame rate is 15 FPS, and the bitrate is 3.46 Mbit/s.
    - 1920*1080_15_2080: The output stream is 1080p, the frame rate is 15 FPS, and the bitrate is 2.08 Mbit/s.
    - 1280*720_30_3420: The output stream is 720p, the frame rate is 30 FPS, and the bitrate is 3.42 Mbit/s.
    - 1280*720_30_1710: The output stream is 720p, the frame rate is 30 FPS, and the bitrate is 1.71 Mbit/s.
    - 1280*720_15_2260: The output stream is 720p, the frame rate is 15 FPS, and the bitrate is 2.26 Mbit/s.
    - 1280*720_15_1130: The output stream is 720p, the frame rate is 15 FPS, and the bitrate is 1.13 Mbit/s.
    - 640*480_30_1500: The output stream is 480p, the frame rate is 30 FPS, and the bitrate is 1.50 Mbit/s.
    - 640*480_15_500: The output stream is 480p, the frame rate is 15 FPS, and the bitrate is 500 kbit/s.
    - 480*360_30_490: The output stream is 360p, the frame rate is 30 FPS, and the bitrate is 490 kbit/s.
    - 480*360_15_320: The output stream is 360p, the frame rate is 15 FPS, and the bitrate is 320 kbit/s.
  --mix_param.room_id
    required    string    body    Room ID.
  --mix_param.background_image
    optional    string    body    Address of the canvas background image. To use the background image function, you need to upload the image to OBS first. The format is s3://bucket/object, where bucket and object indicate the bucket and path where the image is located, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg. By default, proportional scaling and cropping is used to ensure full display.
  --mix_param.default_user_background_image
    optional    string    body    Address of the default user background image. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg. By default, proportional scaling and cropping is used to ensure full display.
  --mix_param.layout_panes.[N].crop_mode
    optional    string    body    Tailoring mode. Set this parameter in custom layout scenarios. Two modes are supported:
      - KEEP_RATIO_PADDING: padding at a fixed ratio
      - KEEP_RATIO_CROP: cropping at a fixed ratio
  --mix_param.layout_panes.[N].filling_policy
    optional    string    body    Filling policy. This parameter is mandatory only in screen sharing templates (including screen_share_right and screen_share_left). The options are as follows:
      - FIXED_USER: This field is filled for fixed users.
      - SHARED_SCREEN: Fill in the shared screen.
  --mix_param.layout_panes.[N].height
    optional    number    body    Pane height (normalized percentage). The decimal value range is within float. Set this parameter in custom layout scenarios.
  --mix_param.layout_panes.[N].id
    optional    integer    body    Window ID, which starts from 1.
  --mix_param.layout_panes.[N].user_id
    optional    string    body    ID of the user who joins the room.
  --mix_param.layout_panes.[N].video_type
    optional    string    body    Video stream type, which can be camera stream or screen sharing stream.
    
    - CAMERASTREAM: camera video stream
    - SCREENSTREAM: screen sharing video stream
    
    The default value is CAMERASTREAM.
  --mix_param.layout_panes.[N].width
    optional    number    body    Pane width (normalized percentage). The decimal value range is within float. Set this parameter in custom layout scenarios.
  --mix_param.layout_panes.[N].x
    optional    number    body    X coordinate (normalized percentage), which is a relative value of the horizontal coordinate at the upper left corner of an image on the canvas. The value range is [0.0,1.0]. Left-to-right layout. 0.0 is at the leftmost and 1.0 is at the rightmost. The decimal value range is within float. Set this parameter in custom layout scenarios.
  --mix_param.layout_panes.[N].y
    optional    number    body    Y coordinate (normalized percentage), which is a relative value of the vertical coordinate at the upper left corner of an image on the canvas. The value range is [0.0,1.0]. Top-to-bottom layout. 0.0 is at the top and 1.0 is at the bottom. The decimal value range is within float. Set this parameter in custom layout scenarios.
  --mix_param.layout_panes.[N].zorder
    optional    integer    body    Stacking sequence. A maximum of 25 floors are supported, with 0 at the bottom. Set this parameter in custom layout scenarios.
  --mix_param.layout_template
    optional    string    body    Video layout template ID. If mixed video is not required, this parameter does not need to be transferred.
    - nine_grids_view: adaptive gallery view template.
    - screen_share_left: adaptive screen sharing templates with the main screen on the left
    - screen_share_right: adaptive screen sharing templates with the main screen on the right
    - custom: customized layout
  --mix_param.max_idle_time
    optional    integer    body    Maximum duration of an idle channel.
    
    The value ranges from 5 to 43200. The default value is 30.
    
    Unit: second
    
    If the channel is not connected for a period longer than the value of this parameter, the recording program automatically exits. If the start request is called again after the exit, a new recording task is generated.
    
    The co-host refers to a joiner or publisher.
  --mix_param.screen_background_image
    optional    string    body    Address of the background image of the shared screen. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg.
    
    In the one-large-multiple-small layout scenario, this parameter is used to specify the background image regardless of whether the large window displays the desktop of a non-specified user (desktop sharer) or the shared desktop of a specified user.
  --mix_param.user_background_images.[N].image_uri
    optional    string    body    You need to set the address of the default user background image. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg.
  --mix_param.user_background_images.[N].user_id
    optional    string    body    ID of the user for whom the background image needs to be configured.
  --record_param.record_rule_id
    optional    string    body    Recording rule ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC CreateMixJob/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC CreateMixJob/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "mix_param": {
      "background_image": "string",
      "default_user_background_image": "string",
      "encode_template": "1920*1080_30_4620",
      "layout_panes": [
        {
          "crop_mode": "KEEP_RATIO_PADDING",
          "filling_policy": "FIXED_USER",
          "height": 0,
          "id": 0,
          "user_id": "string",
          "video_type": "CAMERASTREAM",
          "width": 0,
          "x": 0,
          "y": 0,
          "zorder": 0
        }
      ],
      "layout_template": "string",
      "max_idle_time": 0,
      "room_id": "string",
      "screen_background_image": "string",
      "user_background_images": [
        {
          "image_uri": "string",
          "user_id": "string"
        }
      ]
    },
    "record_param": {
      "record_rule_id": "string"
    }
  },
  "path": {
    "app_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC CreateMixJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    Job ID, which can be used to modify, view, and stop a mixed stream recording job.
  stream_name
    string    Stream name.
  app_id
    string    Application ID.
  room_id
    string    Room ID.
  mix_param.room_id
    string    Room ID.
  mix_param.encode_template
    string    Name of the encoding template.
    - 1920*1080_30_4620: The output stream is 1080p, the frame rate is 30 FPS, and the bitrate is 4.62 Mbit/s.
    - 1920*1080_30_3150: The output stream is 1080p, the frame rate is 30 FPS, and the bitrate is 3.15 Mbit/s.
    - 1920*1080_15_3460: The output stream is 1080p, the frame rate is 15 FPS, and the bitrate is 3.46 Mbit/s.
    - 1920*1080_15_2080: The output stream is 1080p, the frame rate is 15 FPS, and the bitrate is 2.08 Mbit/s.
    - 1280*720_30_3420: The output stream is 720p, the frame rate is 30 FPS, and the bitrate is 3.42 Mbit/s.
    - 1280*720_30_1710: The output stream is 720p, the frame rate is 30 FPS, and the bitrate is 1.71 Mbit/s.
    - 1280*720_15_2260: The output stream is 720p, the frame rate is 15 FPS, and the bitrate is 2.26 Mbit/s.
    - 1280*720_15_1130: The output stream is 720p, the frame rate is 15 FPS, and the bitrate is 1.13 Mbit/s.
    - 640*480_30_1500: The output stream is 480p, the frame rate is 30 FPS, and the bitrate is 1.50 Mbit/s.
    - 640*480_15_500: The output stream is 480p, the frame rate is 15 FPS, and the bitrate is 500 kbit/s.
    - 480*360_30_490: The output stream is 360p, the frame rate is 30 FPS, and the bitrate is 490 kbit/s.
    - 480*360_15_320: The output stream is 360p, the frame rate is 15 FPS, and the bitrate is 320 kbit/s.
  mix_param.max_idle_time
    integer    Maximum duration of an idle channel.
    
    The value ranges from 5 to 43200. The default value is 30.
    
    Unit: second
    
    If the channel is not connected for a period longer than the value of this parameter, the recording program automatically exits. If the start request is called again after the exit, a new recording task is generated.
    
    The co-host refers to a joiner or publisher.
  mix_param.layout_template
    string    Video layout template ID. If mixed video is not required, this parameter does not need to be transferred.
    - nine_grids_view: adaptive gallery view template.
    - screen_share_left: adaptive screen sharing templates with the main screen on the left
    - screen_share_right: adaptive screen sharing templates with the main screen on the right
    - custom: customized layout
  mix_param.default_user_background_image
    string    Address of the default user background image. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg. By default, proportional scaling and cropping is used to ensure full display.
  mix_param.screen_background_image
    string    Address of the background image of the shared screen. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg.
    
    In the one-large-multiple-small layout scenario, this parameter is used to specify the background image regardless of whether the large window displays the desktop of a non-specified user (desktop sharer) or the shared desktop of a specified user.
  mix_param.background_image
    string    Address of the canvas background image. To use the background image function, you need to upload the image to OBS first. The format is s3://bucket/object, where bucket and object indicate the bucket and path where the image is located, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg. By default, proportional scaling and cropping is used to ensure full display.
  mix_param.layout_panes.[N].id
    integer    Window ID, which starts from 1.
  mix_param.layout_panes.[N].user_id
    string    ID of the user who joins the room.
  mix_param.layout_panes.[N].video_type
    string    Video stream type, which can be camera stream or screen sharing stream.
    
    - CAMERASTREAM: camera video stream
    - SCREENSTREAM: screen sharing video stream
    
    The default value is CAMERASTREAM.
  mix_param.layout_panes.[N].x
    number    X coordinate (normalized percentage), which is a relative value of the horizontal coordinate at the upper left corner of an image on the canvas. The value range is [0.0,1.0]. Left-to-right layout. 0.0 is at the leftmost and 1.0 is at the rightmost. The decimal value range is within float. Set this parameter in custom layout scenarios.
  mix_param.layout_panes.[N].y
    number    Y coordinate (normalized percentage), which is a relative value of the vertical coordinate at the upper left corner of an image on the canvas. The value range is [0.0,1.0]. Top-to-bottom layout. 0.0 is at the top and 1.0 is at the bottom. The decimal value range is within float. Set this parameter in custom layout scenarios.
  mix_param.layout_panes.[N].width
    number    Pane width (normalized percentage). The decimal value range is within float. Set this parameter in custom layout scenarios.
  mix_param.layout_panes.[N].height
    number    Pane height (normalized percentage). The decimal value range is within float. Set this parameter in custom layout scenarios.
  mix_param.layout_panes.[N].zorder
    integer    Stacking sequence. A maximum of 25 floors are supported, with 0 at the bottom. Set this parameter in custom layout scenarios.
  mix_param.layout_panes.[N].crop_mode
    string    Tailoring mode. Set this parameter in custom layout scenarios. Two modes are supported:
      - KEEP_RATIO_PADDING: padding at a fixed ratio
      - KEEP_RATIO_CROP: cropping at a fixed ratio
  mix_param.layout_panes.[N].filling_policy
    string    Filling policy. This parameter is mandatory only in screen sharing templates (including screen_share_right and screen_share_left). The options are as follows:
      - FIXED_USER: This field is filled for fixed users.
      - SHARED_SCREEN: Fill in the shared screen.
  mix_param.user_background_images.[N].user_id
    string    ID of the user for whom the background image needs to be configured.
  mix_param.user_background_images.[N].image_uri
    string    You need to set the address of the default user background image. Upload the image to OBS first. The format is s3://bucket/object, for example, s3://rtc-bucket-cn-north-4/img/testImg.jpg.
  record_param.record_rule_id
    string    Recording rule ID.
  create_time
    string    Time when a job is created, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  update_time
    string    Time when the layout of a job is updated, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  state
    string    Job status.
    
    - INIT: The job is being initialized.
    - RUNNING: The job is running.
    - STOPPED: The job has been stopped.
  stop_reason
    string    Job termination cause.
  description
    string    Status description, which is the supplementary description of the state field and can be used for manual query.
  start_time
    string    Time when a job starts, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  stop_time
    string    Time when a job ends, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "123456789abcdefghijklmno",
  "create_time": "2021-04-16T16:22:44Z",
  "job_id": "607824b4fa163e19fe301cc817dda855",
  "mix_param": {
    "encode_template": "1920x1080_30_4620",
    "layout_template": "nine_grids_view",
    "max_idle_time": 0,
    "room_id": "gigu"
  },
  "record_param": {
    "record_rule_id": "5f5e172b9016ed5b0961a43"
  },
  "room_id": "gigu",
  "start_time": "2021-04-16T16:22:44Z",
  "state": "INIT",
  "stop_time": "0001-01-01T00:00:00Z",
  "stream_name": "m_607824b4fa163e19fe301cc817dda855_gigu",
  "update_time": "2021-04-16T16:22:44Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
