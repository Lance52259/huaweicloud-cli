# CreatePermanentAccessKey

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to create a permanent access key for an IAM user or used by an IAM user to create a permanent access key.

 Access keys are identity credentials for using development tools (APIs, CLI, and SDKs) to access HUAWEI CLOUD. Access keys cannot be used to log in to the console. AK is used in conjunction with an SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct. For details about how to create an access key on the console, see [Access Keys](https://support.huaweicloud.com/en-us/usermanual-ca/en-us_topic_0046606340.html).


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-CREDENTIAL/credentials`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --credential.user_id
    required    string    body    ID of the IAM user who is requesting to create an access key. For details about how to obtain the user ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --credential.description
    optional    string    body    Description of the access key.
```

## Examples

```bash
hcloud IAM CreatePermanentAccessKey/v3 --cli-profile=profileName --credential.user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  credential.create_time
    string    Time when the access key was created.
  credential.access
    string    AK.
  credential.secret
    string    SK.
  credential.status
    string    Status of the access key.
  credential.user_id
    string    IAM user ID.
  credential.description
    string    Description of the access key.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "credential": {
    "access": "P83EVBZJMXCYTMUII6IS",
    "create_time": "2020-01-08T06:25:19.014028Z",
    "description": "IAMDescription",
    "secret": "TTqAHPbhWorg9ozx8Dv9MUyzYnOKDppxzHto5g82",
    "status": "active",
    "user_id": "07609fb9358010e21f7bc003751c7c32"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": 400,
    "message": "akSkNumExceed",
    "title": "Bad Request"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
