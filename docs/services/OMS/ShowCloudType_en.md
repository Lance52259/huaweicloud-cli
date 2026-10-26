# ShowCloudType

This API is used to query supported cloud vendors.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/objectstorage/cloud-type`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    The connection end type. The value can be src (souce) or dst (destination).
```

## Examples

```bash
hcloud OMS ShowCloudType --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n[\n    \"AWS\",\n    \"Aliyun\",\n    \"Qiniu\",\n    \"QingCloud\",\n    \"Tencent\",\n    \"Baidu\",\n    \"KingsoftCloud\",\n    \"Azure\",\n    \"UCloud\",\n    \"HuaweiCloud\",\n    \"URLSource\",\n    \"Google\"\n]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
