# RunCreateAudioStreamModerationJob

This API is used to create an audio stream moderation job. After the job is created, the job ID is returned.

- Service: Moderation (Moderation)
- API Version: v3
- Request: `POST /v3/{{project_id}}/moderation/audio-stream/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --callback
    required    string    body    HTTP callback. The service notifies the user of the moderation result based on this field. For details about the moderation result parameters, see the parameter description.
  --categories.[N]
    required    array<string>    body    Types of risks to be detected. The list cannot be empty. The following values are available:
    **porn**
    **politics**
    **abuse**
    **ad**
    **moan**
  --data.url
    required    string    body    Audio stream URL. Mainstream protocols such as RTMP, RTMPS, HLS, HTTP, and HTTPS are supported.
  --event_type
    required    string    body    Event type. The options are as follows:
    **default**: default event
    **audiobook**: audio book
    **education**: educational audio
    **game**: game voice room
    **live**: livestream fashion show
    **ecommerce**: livestream e-commerce
    **voiceroom**: dating voice room
    **private**: private voice chat
  --data.language
    optional    string    body    Language of the audio stream. The value can be **zh** (Chinese) or **en** (English). The default value is **zh**.
  --data.return_all_results
    optional    boolean    body    Policy for returning the audio clip moderation result. The following values are available:
    **false**: Audio clips whose risk level is not pass are returned.
    **true**: Audio clips of all risk levels are returned.
    Note: The default value is false. The audio stream moderation result is returned every 10 seconds.
  --seed
    optional    string    body    Used to verify the requests initiated by Huawei Cloud content security service during callback notifications. You can customize it. The value is a random string that contains a maximum of 64 characters, including letters, digits, and underscores (_).
    Note: If **seed** is not empty, **headers** contains the **X-Auth-Signature** field. The field value is generated using the HMAC-SHA256 algorithm. The string to be encrypted is composed of **create_time**, **job_id**, **request_id**, and **seed** in sequence. The key is **seed**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Moderation RunCreateAudioStreamModerationJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Moderation RunCreateAudioStreamModerationJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "callback": "string",
    "categories": [
      {}
    ],
    "data": {
      "language": "string",
      "return_all_results": true,
      "url": "string"
    },
    "event_type": "string",
    "seed": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Moderation RunCreateAudioStreamModerationJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique ID of the request, which is used for troubleshooting. You are advised to save the ID.
  job_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "01661356800_7c0fe871f80543358917e4faebca4a48",
  "request_id": "07490f57ac5e034c077ab25b5f9e1da5"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0401",
  "error_msg": "The input parameter event_type is incorrect."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
