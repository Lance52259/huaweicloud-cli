# CheckMd5Duplication

Checks whether the media file has been stored in VOD

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/duplication`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --md5
    required    string    query    MD5 value of the file
    
    You are advised to generate the MD5 value by referring to [Generating an MD5 Value](https://support.huaweicloud.com/en-us/api-vod/vod_04_0212.html#vod_04_0212__section575102165412).
  --size
    required    integer    query    File size
```

## Examples

```bash
hcloud VOD CheckMd5Duplication --cli-profile=profileName --project_id=value --md5=value --size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_duplicated
    integer    Whether media file IDs are duplicate
    
    Possible values:
    - 0: not duplicate
    - 1: duplicate
  asset_ids.[N]
    array<string>    Duplicate media file IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_ids": [
    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
  ],
  "is_duplicated": 1
}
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
