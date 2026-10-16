# ResetAppKey

Default enterprise administrator resets appKey Of enterprise application.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v2/usg/acs/corp/app/{{app_id}}/reset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --app_id
    required    string    path    The app id of enterprise application.
```

## Examples

```bash
hcloud Meeting ResetAppKey --cli-profile=profileName --X-Access-Token=value --app_id=value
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
  "app_key": "4654sdfgs2343214sdfhgsftjty8rt66jf5h4rg43fasdrf5g4se8d9r4tbq4s5d",
  "app_name": "test resetting application",
  "create_time": "2024-06-28 23:13:07",
  "description": "test resetting application",
  "last_update_time": "2024-06-28 23:13:07",
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
