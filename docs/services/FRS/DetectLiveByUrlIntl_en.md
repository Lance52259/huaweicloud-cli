# DetectLiveByUrlIntl

Action LiveDetect determines whether a person in a video is alive by checking whether the person's actions in the video are consistent with those in the input action list. If multiple faces appear, the largest face is selected.

- Service: FRS (FRS)
- API Version: v2
- Request: `POST 02 /v2/{{project_id}}/live-detect`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The FRS can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS). Currently, only the pay-per-use billing mode is supported.
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-2#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Description:
    After an enterprise project is created, parameters are transferred in the following scenarios:
    
    - If a correct enterprise project ID is carried and the FRS service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the FRS service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the FRS service can still be used properly, the bills will be categorized under the default enterprise project.
  --actions
    required    string    body    Action code sequence list. Actions are separated by commas (,). A single action per video is recommended. Currently, the following actions are supported: 
    • 1: Turning the face to the left. 
    • 2: Turning the face to the right. 
    • 3: Head nodding. 
    • 4: Mouth movement. 
    • 5: Blink.
  --video_url
    required    string    body    Video URL. Currently, only the URL of an OBS bucket on HUAWEI CLOUD is supported and FRS must have the permission to read data in the OBS bucket. For details about how to obtain the read permission, see [Service Authorization](https://support.huaweicloud.com/intl/en-us/api-face/face_02_0006.html). 
    • The Base64-encoded vide cannot exceed 8 MB. 
    • The video duration must be 1 to 15 seconds. The recommended frame rate is 10 to 30 fps. 
    • The compress format must be mp4, avi, flv, webm, asf or mov. 
    • The encoding format must be h261, h263, h264, hevc, vc1, vp8, vp9 or WMV3.
  --action_time
    optional    string    body    String of the action time array. The length of the array is the same as the number of actions. Each item contains the start time and end time of the action in the corresponding sequence. The unit is the milliseconds from the video start time.
  --nod_threshold
    optional    number    body    Threshold for determining the amplitude of a nod action, in degrees. The value ranges from 1 to 90. The default value is 10. A larger value indicates more difficulties in determining whether an action is a nod.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FRS DetectLiveByUrlIntl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FRS DetectLiveByUrlIntl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_time": "string",
    "actions": "string",
    "nod_threshold": 0,
    "video_url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FRS DetectLiveByUrlIntl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  video-result.alive
    boolean    Whether a live object is detected
  video-result.actions.[N].confidence
    number    Confidence score. The value ranges from 0 to 1.
  video-result.actions.[N].action
    integer    Action ID. The value range is [1,2,3,4,5]. 
    • 1: Turning the face to the left 
    • 2: Turning the face to the right 
    • 3: Head nodding 
    • 4: Mouth movement. 
    • 5: Blink.
  video-result.picture
    string    Base64-encoded image in which the maximum face is detected
  warning-list.[N].warningCode
    integer    Warning ID
  warning-list.[N].warningMsg
    string    Alarm messages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "video-result": {
    "actions": [
      {
        "action": 1,
        "confidence": 0.823
      },
      {
        "action": 3,
        "confidence": 0.823
      },
      {
        "action": 2,
        "confidence": 0.823
      }
    ],
    "alive": true,
    "picture": "/9j/4AAQSkZJRgABAQEAYABgAAD/2w..."
  },
  "warning-list": []
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0701",
  "error_msg": "Parse video data failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
