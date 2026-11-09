# CreateTakeOverTask

Synchronizes audio/video files stored in OBS buckets to VOD through inventory hosting

OBS hosting can be incremental or inventory hosting. Incremental hosting can be configured only on the VOD console. After it is configured, new audio/video files added to OBS will be automatically synchronized to VOD. For details, see [Incremental Hosting](https://support.huaweicloud.com/en-us/usermanual-vod/vod010032.html). You need to authorize VOD to access the target OBS bucket for incremental or inventory hosting. For details, see [Bucket Authorization](https://support.huaweicloud.com/en-us/usermanual-vod/vod010031.html).

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/obs/host/stock/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --bucket
    required    string    body    Source bucket name
  --object
    required    string    body    Source directory name or source file name
  --host_type
    optional    integer    body    Type of the location where media files generated after audio/video processing are stored
    
    Possible values:
    - 0: Files are stored in a VOD bucket.
    - 1: Files are stored in a tenant bucket.
    - 2: Files are stored in a tenant bucket and the storage path is the same as that of the source file.
  --output_bucket
    optional    string    body    Output bucket name. This parameter is mandatory when **host_type** is set to 1.
  --output_path
    optional    string    body    Output path name. This parameter is mandatory when **host_type** is set to 1.
  --suffix.[N]
    optional    array<string>    body    File name extension list for batch hosting. If this parameter is not specified or is left empty, all audio/video files are hosted and file name extensions are not filtered out.
  --template_group_name
    optional    string    body    Transcoding template group name
    
    If this parameter is specified, the specified transcoding template is used to transcode the uploaded audio/video. You can configure a transcoding template on the VOD console. For details, see Transcoding Settings.
    
    >
    If both **template_group_name** and **workflow_name** are specified, **template_group_name** takes effect.
  --workflow_name
    optional    string    body    Workflow name
    
    If this parameter is specified, the specified workflow is used to process the uploaded audio/video. You can configure a workflow on the VOD console. For details, see [Workflow Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010041.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateTakeOverTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateTakeOverTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket": "string",
    "host_type": 0,
    "object": "string",
    "output_bucket": "string",
    "output_path": "string",
    "suffix": [
      {}
    ],
    "template_group_name": "string",
    "workflow_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreateTakeOverTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "456"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
