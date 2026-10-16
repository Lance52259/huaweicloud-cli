# CreateAssetReviewTask

Reviews the uploaded media file. You can call the API for [Querying File Details](https://support.huaweicloud.com/en-us/api-vod/vod_04_0202.html) to view the review result.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/review`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Media file ID
  --review.interval
    optional    integer    body    Snapshots are captured by interval, Value range: [1,100], only exist in respone parameter.
  --review.politics
    optional    integer    body    The label indicates the information about a political figure, Value range: [1,100], only exist in respone parameter.
  --review.porn
    optional    integer    body    The label indicates the pornographic information, Value range: [1,100], only exist in respone parameter.
  --review.template_id
    optional    string    body    Review template ID. You can obtain the review template after configuring it on the VOD console. For details, see [Review Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0057.html).
  --review.terrorism
    optional    integer    body    The label indicates the terrorism-related information, such as guns, knives, and fire, Value range: [1,100], only exist in respone parameter.
```

## Examples

1. Run `hcloud VOD CreateAssetReviewTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateAssetReviewTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asset_id": "value",
    "review": {
      "interval": 1,
      "politics": 1,
      "porn": 1,
      "template_id": "value",
      "terrorism": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateAssetReviewTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID
  review.template_id
    string    Review template ID. You can obtain the review template after configuring it on the VOD console. For details, see [Review Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0057.html).
  review.interval
    integer    Snapshots are captured by interval, Value range: [1,100], only exist in respone parameter.
  review.politics
    integer    The label indicates the information about a political figure, Value range: [1,100], only exist in respone parameter.
  review.terrorism
    integer    The label indicates the terrorism-related information, such as guns, knives, and fire, Value range: [1,100], only exist in respone parameter.
  review.porn
    integer    The label indicates the pornographic information, Value range: [1,100], only exist in respone parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "ede1391f8be15b4bcf99099c8d437c00",
  "review": {
    "interval": 5,
    "politics": 0,
    "porn": 1,
    "terrorism": 0
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
