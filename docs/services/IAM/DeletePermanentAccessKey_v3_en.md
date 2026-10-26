# DeletePermanentAccessKey

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to delete the specified permanent access key of an IAM user or used by an IAM user to delete one of their own permanent access keys.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `DELETE /v3.0/OS-CREDENTIAL/credentials/{{access_key}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_key
    required    string    path    AK to be deleted.
```

## Examples

```bash
hcloud IAM DeletePermanentAccessKey/v3 --cli-profile=profileName --access_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
