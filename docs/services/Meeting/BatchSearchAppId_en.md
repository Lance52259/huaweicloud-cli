# BatchSearchAppId

Enterprise default administrator paging query enterprise applications

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v2/usg/acs/corp/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
```

## Examples

```bash
hcloud Meeting BatchSearchAppId --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Number of the query start page. The value starts from 0.
  limit
    integer    Number of records displayed per page.
    Default value: 10.
  count
    integer    Total number of records.
  data.[N].app_name
    string    Enterprise application name
  data.[N].app_id
    string    The id of enterprise application.
  data.[N].app_key
    string    The key of enterprise application.
  data.[N].description
    string    The description of enterprise application.
  data.[N].create_time
    string    The create time of enterprise application.
  data.[N].last_update_time
    string    The last update time of enterprise application.
  data.[N].status
    integer    The status of enterprise application 
    * 0：正常 
    * 1：停用
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "app_id": "130436e5b34d4859a87f667a2d626a83",
      "app_name": "Test getting application",
      "create_time": "2024-06-28 19:13:07",
      "description": "Test getting application",
      "last_update_time": "2024-06-28 19:13:07",
      "status": 0
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
