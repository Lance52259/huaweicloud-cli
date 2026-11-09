# CheckUrlSourceListFileFormat

Check whether the format of the URL source list file is valid.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/objectstorage/buckets/url-source-list-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ak
    required    string    body    AK of the destination bucket (maximum length 100 characters).
  --list_file_key
    required    string    body    Object name in the object list file or URL list file.
  --obs_bucket
    required    string    body    Name of the OBS bucket where the object list file is stored.
    Ensure that the destination bucket is in the same region as the source bucket. Otherwise, the task will fail to be created.
  --region
    required    string    body    The region where the bucket is located.
  --sk
    required    string    body    SK of the destination bucket (maximum length 100 characters).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS CheckUrlSourceListFileFormat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS CheckUrlSourceListFileFormat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ak": "9NV6VOXXX...",
    "list_file_key": "object_list_file.txt",
    "obs_bucket": "a",
    "region": "cn-north-1",
    "sk": "HTqVahv2cBXXXXXX..."
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS CheckUrlSourceListFileFormat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
