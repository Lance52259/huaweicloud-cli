# ModifySubtitle

Packages multiple subtitles in HLS VTT or HLS SRT format

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/asset/subtitles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Media asset ID assigned by VOD. This parameter can only be queried but cannot be modified.
  --add_subtitles.[N].language
    optional    string    body    Subtitle language
  --add_subtitles.[N].obs_info.bucket
    optional    string    body    OBS bucket name
  --add_subtitles.[N].obs_info.object
    optional    string    body    OBS object path
  --add_subtitles.[N].obs_info.region
    optional    string    body    Region where an OBS bucket is located.
  --add_subtitles.[N].type
    optional    string    body    Subtitle type. Currently, VTT and SRT subtitle files can be packaged.
  --default_language
    optional    string    body    Default subtitle language (The subtitle must exist)
  --delete_mode
    optional    string    body    Deletion mode. If this parameter is not specified, the default value **0** is used.
    
    Options:
    -**0**: Deleting the subtitle will also clear the subtitle information contained in the historical output.
    -**1**: Deleting the subtitle will not clear the subtitle information contained in the historical output.
  --delete_subtitles.[N].language
    optional    string    body    Subtitle language
  --delete_subtitles.[N].type
    optional    string    body    Subtitle type. Currently, VTT and SRT subtitle files can be packaged.
  --repackage_mode
    optional    string    body    External mode. If this parameter is not specified, the default value **0** is used.
    
    Options:
    -**0**: The subtitle will be inserted into the historical output.
    -**1**: The subtitle will not be inserted into the historical output.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ModifySubtitle --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ModifySubtitle --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_subtitles": [
      {
        "language": "value",
        "obs_info": {
          "bucket": "value",
          "object": "value",
          "region": "value"
        },
        "type": "value"
      }
    ],
    "asset_id": "value",
    "default_language": "value",
    "delete_mode": "value",
    "delete_subtitles": [
      {
        "language": "value",
        "type": "value"
      }
    ],
    "repackage_mode": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ModifySubtitle --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  asset_id
    string    Media file ID.
  thumbnail_task_id
    string    Snapshot task ID. This parameter is returned only in the multi-snapshot scenario.
```

## Output Examples

### Successful response example (HTTP 202)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
