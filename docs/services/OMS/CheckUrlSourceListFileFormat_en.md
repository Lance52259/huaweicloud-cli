# CheckUrlSourceListFileFormat

Check whether the format of the URL source list file is valid.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/objectstorage/buckets/url-source-list-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud OMS CheckUrlSourceListFileFormat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS CheckUrlSourceListFileFormat --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ak": "value",
    "list_file_key": "value",
    "obs_bucket": "value",
    "region": "value",
    "sk": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OMS CheckUrlSourceListFileFormat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
