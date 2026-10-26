# CreateMpeCallBack

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/mpe/notification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --complete_ratio
    optional    integer    body    -
  --description
    optional    string    body    -
  --meta_data.audio_bit_rate
    optional    integer    body    -
  --meta_data.audio_codec_name
    optional    string    body    -
  --meta_data.bit_rate
    optional    integer    body    -
  --meta_data.channels
    optional    integer    body    -
  --meta_data.codec_name
    optional    string    body    -
  --meta_data.duration
    optional    number    body    -
  --meta_data.frame_rate
    optional    integer    body    -
  --meta_data.height
    optional    integer    body    -
  --meta_data.is_audio
    optional    boolean    body    -
  --meta_data.pack_type
    optional    string    body    -
  --meta_data.sample
    optional    integer    body    -
  --meta_data.video_size
    optional    integer    body    -
  --meta_data.width
    optional    integer    body    -
  --status
    optional    string    body    -
  --task_id
    optional    string    body    -
  --task_type
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateMpeCallBack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateMpeCallBack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "complete_ratio": 1,
    "description": "value",
    "meta_data": {
      "audio_bit_rate": 1,
      "audio_codec_name": "value",
      "bit_rate": 1,
      "channels": 1,
      "codec_name": "value",
      "duration": 1,
      "frame_rate": 1,
      "height": 1,
      "is_audio": true,
      "pack_type": "value",
      "sample": 1,
      "video_size": 1,
      "width": 1
    },
    "status": "value",
    "task_id": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateMpeCallBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
