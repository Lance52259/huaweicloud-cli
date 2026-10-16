# AddAppId

Enterprise default administrator adds enterprise applications. You need record the return information after adding the application info. Then you can use the appKey and appId to [[invoke appAuth](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[invoke appAuth](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk) to get access token.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v2/usg/acs/corp/app`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --app_name
    required    string    body    Enterprise application name
  --description
    optional    string    body    The description of enterprise application.
```

## Examples

```bash
hcloud Meeting AddAppId --cli-profile=profileName --X-Access-Token=value --app_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_name
    string    Enterprise application name
  app_id
    string    The id of enterprise application.
  app_key
    string    The key of enterprise application.
  description
    string    The description of enterprise application.
  create_time
    string    The create time of enterprise application.
  last_update_time
    string    The last update time of enterprise application.
  status
    integer    The status of enterprise application 
    * 0：正常 
    * 1：停用
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "130436e5b34d4859a87f667a2d626a83",
  "app_key": "123asdkfieijfaidsjfandadifjadifjifsdghajusdiwewea123344o4adfdkf0",
  "app_name": "add enterprise application",
  "create_time": "2024-06-28 19:13:07",
  "description": "add enterprise application",
  "last_update_time": "2024-06-28 19:13:07",
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
