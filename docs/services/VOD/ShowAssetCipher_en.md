# ShowAssetCipher

When a device plays an encrypted HLS video, the device requests a key from the tenant management system, which checks whether there are keys cached locally. If not, this API is called to query the key from VOD. For details about where this API is applied, see [Protecting Videos with HLS Encryption](https://support.huaweicloud.com/en-us/bestpractice-vod/vod_10_0004.html).

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/ciphers`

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
    required    string    query    Media file ID
```

## Examples

```bash
hcloud VOD ShowAssetCipher --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID.
  edk
    string    Key ciphertext
  dk
    string    Key plaintext
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "06da0367af8f297ea3efc791e8b27157",
  "dk": "4Q9KYgKbUChxocNYbteP3A==",
  "edk": "02009800f00446c3aa6ad610bb121a602fa3091daca7a544ded4f514cae2c233cf51f3d88de64712242a8468042db19b4282e0d7196a8d4df6150169debb5d077527fad983e14174f1ab5430958ca4903187321f0a3406284bf938b64de95ddd3db438df9ddae98d347058969fd39be5049a0a5830396432303366352d313235362d346265322d626539642d38313164333363336630353200000000f9776c60d33706c68195bc64934f94ee28fbfdf03e5fbb65c5450599d6aa4807"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10101",
  "error_msg": "Unable to get the key because there is no encryption."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
