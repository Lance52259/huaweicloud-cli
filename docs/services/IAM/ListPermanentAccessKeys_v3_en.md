# ListPermanentAccessKeys

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query all permanent access keys of an IAM user or used by an IAM user to query all of their own permanent access keys.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-CREDENTIAL/credentials`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    optional    string    query    User ID.
```

## Examples

```bash
hcloud IAM ListPermanentAccessKeys/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  credentials.[N].user_id
    string    IAM user ID.
  credentials.[N].access
    string    AK.
  credentials.[N].status
    string    Status of the access key.
  credentials.[N].create_time
    string    Time when the access key was created.
  credentials.[N].description
    string    Description of the access key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "credentials": [
    {
      "access": "LOSZM4YRVLKOY9E8XYE1",
      "create_time": "2020-01-08T06:26:08.123059Z",
      "description": "",
      "status": "active",
      "user_id": "07609fb9358010e21f7bc003751c7c32"
    },
    {
      "access": "P83EVBZJMXCYTMUII6IS",
      "create_time": "2020-01-08T06:25:19.014028Z",
      "description": "",
      "status": "active",
      "user_id": "07609fb9358010e21f7bc003751c7c32"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
