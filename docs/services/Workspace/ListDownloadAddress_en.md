# ListDownloadAddress

Queries download addresses.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/screen-records/download-address`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_ids.[N]
    optional    array<string>    body    UUID of a screen recording record.
```

## Examples

1. Run `hcloud Workspace ListDownloadAddress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDownloadAddress --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "record_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ListDownloadAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  address.[N].id
    string    UUID of a screen recording record (file).
  address.[N].download_url
    string    Download address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "address": [
    {
      "download_url": "https://xxx.obs.cn-north-7.ulanqab.huawei.com/video_089b2f9a3dxxxx062f24c00ca4ed6los_wanghanhan_xxxxx.mp4",
      "id": "8ac225c2781f230a01781f29b2e7xxxx"
    },
    {
      "download_url": "https://xxx.obs.cn-north-7.ulanqab.huawei.com/video_089b2f9a3dxxxx062f24c00ca4ed6los_lihanhan_xxxxx.mp4",
      "id": "8ac225c2781edb0d01781edde3f4xxxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
