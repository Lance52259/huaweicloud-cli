# ShowPermanentAccessKey

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the specified permanent access key of an IAM user or used by an IAM user to query one of their own permanent access keys.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-CREDENTIAL/credentials/{{access_key}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access_key
    required    string    path    AK of the access key to be queried.
```

## Examples

```bash
hcloud IAM ShowPermanentAccessKey/v3 --cli-profile=profileName --access_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  credential.user_id
    string    IAM user ID.
  credential.access
    string    AK.
  credential.status
    string    Status of the access key.
  credential.create_time
    string    Time when the access key was created.
  credential.last_use_time
    string    Time when the access key was last used.
  credential.description
    string    Description of the access key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "credential": {
    "access": "LOSZM4YRVLKOY9E8XYE1",
    "create_time": "2020-01-08T06:26:08.123059Z",
    "description": "",
    "last_use_time": "2020-01-08T06:26:08.123059Z",
    "status": "active",
    "user_id": "07609fb9358010e21f7bc003751c7c32"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
