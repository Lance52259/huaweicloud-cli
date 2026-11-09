# UpdateAppId

Default enterprise administrator modifies enterprise applications.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v2/usg/acs/corp/app/{{app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --app_id
    required    string    path    The app id of enterprise application.
  --app_name
    optional    string    body    Enterprise application name
  --description
    optional    string    body    The description of enterprise application.
  --status
    optional    integer    body    The status of enterprise application 
    * 0：正常 
    * 1：停用
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateAppId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateAppId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "test enterprise application",
    "description": "test enterprise application",
    "status": 0
  },
  "path": {
    "app_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateAppId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "app_name": "Test modifying application",
  "create_time": "2024-06-28 19:13:07",
  "description": "Test modifying application",
  "last_update_time": "2024-06-28 20:13:07",
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
