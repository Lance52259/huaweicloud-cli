# RunQueryVideoModerationJob

This API is used to query the status and result of a video moderation job.

- Service: Moderation (Moderation)
- API Version: v3
- Request: `GET /v3/{{project_id}}/moderation/video/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID returned when a job is created
```

## Examples

```bash
hcloud Moderation RunQueryVideoModerationJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique ID of the request, which is used for troubleshooting. You are advised to save the ID.
  job_id
    string    Job ID
  status
    string    Job status. The options are as follows:
      - **running**: The job is running.
      - **succeeded**: The job runs successfully.
      - **failed**: The job fails.
  request_params.data.url
    string    Parameter **url** for creating a job
  request_params.data.frame_interval
    integer    Parameter **frame_interval** for creating a job. By default, a frame is captured every 5s.
  request_params.event_type
    string    Parameter **event_type** for creating a job
  request_params.image_categories.[N]
    array<string>    Parameter **image_categories** for creating a job
  request_params.audio_categories.[N]
    array<string>    Parameter **audio_categories** for creating a job
  request_params.callback
    string    Parameter **callback** for creating a job
  create_time
    string    Job creation time
  update_time
    string    Job update time
  result.suggestion
    string    Video moderation result
      - **block**: The video contains sensitive information and fails to pass the check.
      - **review**: A manual review is required.
      - **pass**: The video does not contain sensitive information and passes the check.
  result.image_detail.[N].suggestion
    string    Image moderation result
      - **block**: The image contains sensitive information and fails to pass the check.
      - **review**: A manual review is required.
  result.image_detail.[N].category
    string    Level-1 label of the detection result. The following categories are supported:
      - **politics**: political information
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **image_text**: image text
  result.image_detail.[N].ocr_text
    string    Detected text. This field is available only when **category** is set to **image_text** and text is detected.
  result.image_detail.[N].time
    number    Duration of the frame in the video file, in seconds
  result.image_detail.[N].detail.[N].confidence
    number    Confidence level. The value ranges from 0 to 1. A larger value indicates a higher confidence level.
  result.image_detail.[N].detail.[N].category
    string    Level-1 label of the detection result. The following categories are supported:
      - **politics**: political information
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **image_text**: image text
  result.image_detail.[N].detail.[N].suggestion
    string    Image detection result
      - **block**: The image contains sensitive information and fails to pass the check.
      - **review**: A manual review is required.
  result.image_detail.[N].detail.[N].label
    string    Detected label
  result.image_detail.[N].detail.[N].face_location.top_left_x
    integer    Horizontal coordinate of the upper left corner of detected face
  result.image_detail.[N].detail.[N].face_location.top_left_y
    integer    Vertical coordinate of the upper left corner of detected face
  result.image_detail.[N].detail.[N].face_location.bottom_right_x
    integer    Horizontal coordinate of the lower right corner of detected face
  result.image_detail.[N].detail.[N].face_location.bottom_right_y
    integer    Vertical coordinate of the lower right corner of detected face
  result.image_detail.[N].detail.[N].qr_location.top_left_x
    integer    Horizontal coordinate of the upper left corner of the detected QR code
  result.image_detail.[N].detail.[N].qr_location.top_left_y
    integer    Vertical coordinate of the upper left corner of the detected QR code
  result.image_detail.[N].detail.[N].qr_location.bottom_right_x
    integer    Horizontal coordinate of the lower right corner of the detected QR code
  result.image_detail.[N].detail.[N].qr_location.bottom_right_y
    integer    Vertical coordinate of the lower right corner of the detected QR code
  result.image_detail.[N].detail.[N].qr_content
    string    Link to the QR code in the image. This parameter is available when the value of request parameter **categories** contains **image_text**.
  result.image_detail.[N].detail.[N].segments.[N].segment
    string    Hit risk segment
  result.audio_detail.[N].suggestion
    string    Audio clip moderation result
      - **block**: The audio clip contains sensitive information and fails to pass the check.
      - **review**: A manual review is required.
  result.audio_detail.[N].label
    string    Audio clip detection label. Use the label with the highest confidence in **detail**. The options are as follows:
      - **politics**: political information
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **ad**: advertisements
      - **ad_law**: ad laws
      - **abuse**: abuse
      - **ban**: contraband
      - **meaningless**: meaningless information
      - **moan**: moan
  result.audio_detail.[N].audio_text
    string    Audio clip text
  result.audio_detail.[N].end_time
    number    End time of the audio clip
  result.audio_detail.[N].start_time
    number    Start time of the audio clip
  result.audio_detail.[N].detail.[N].confidence
    number    Confidence
  result.audio_detail.[N].detail.[N].label
    string    Label
  result.audio_detail.[N].detail.[N].suggestion
    string    Handling suggestion
      - **block**: The audio contains sensitive information and fails to pass the check.
      - **review**: A manual review is required.
  result.audio_detail.[N].detail.[N].segments.[N].segment
    string    Hit risk segment
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-07-30T08:57:11.011Z",
  "job_id": "xxx",
  "request_id": "xxxx",
  "request_params": {
    "audio_categories": [
      "porn",
      "ad",
      "politics",
      "moan",
      "abuse"
    ],
    "callback": "xxx",
    "data": {
      "frame_interval": 5,
      "url": "xxxx"
    },
    "event_type": "default",
    "image_categories": [
      "porn",
      "politics",
      "terrorism",
      "image_text"
    ]
  },
  "result": {
    "audio_detail": [
      {
        "audio_text": "xxxxx",
        "detail": [
          {
            "confidence": 0.999117187582349,
            "label": "politics",
            "segments": [
              {
                "segment": "xxx"
              }
            ],
            "suggestion": "block"
          },
          {
            "confidence": 0.885117187582349,
            "label": "porn",
            "suggestion": "block"
          }
        ],
        "end_time": 10,
        "label": "politics",
        "start_time": 0,
        "suggestion": "block"
      }
    ],
    "image_detail": [
      {
        "category": "porn",
        "detail": [
          {
            "category": "porn",
            "confidence": 0.676015138626099,
            "label": "pornography",
            "suggestion": "block"
          },
          {
            "category": "porn",
            "confidence": 0.666015138626099,
            "label": "sexy_female",
            "suggestion": "review"
          },
          {
            "category": "politics",
            "confidence": 0.666015138626099,
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "politics",
            "confidence": 0.691423773765564,
            "face_location": {
              "bottom_right_x": 200,
              "bottom_right_y": 240,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "politics",
            "confidence": 0.691423773765564,
            "face_location": {
              "bottom_right_x": 100,
              "bottom_right_y": 2000,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "label": "leader",
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "qr_code",
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "qr_code",
            "qr_content": "xxxxxxxxx",
            "qr_location": {
              "bottom_right_x": 100,
              "bottom_right_y": 2000,
              "top_left_x": 12,
              "top_left_y": 13
            },
            "suggestion": "block"
          },
          {
            "category": "image_text",
            "confidence": 0.891423773765564,
            "label": "politics",
            "segments": [
              {
                "segment": "xxx"
              },
              {
                "segment": "xx"
              }
            ],
            "suggestion": "block"
          }
        ],
        "ocr_text": "123",
        "suggestion": "block",
        "time": 0
      }
    ],
    "suggestion": "block"
  },
  "status": "succeeded",
  "update_time": "2022-07-30T08:57:14.014Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0030",
  "error_msg": "Job not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
