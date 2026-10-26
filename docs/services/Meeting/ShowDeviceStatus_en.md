# ShowDeviceStatus

This API is used to query the status of a hard terminal.The hard terminal and the account that initiates the query request must belong to the same enterprise. Otherwise, the authentication fails.


- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/ap/userstatus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ShowDeviceStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ShowDeviceStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json

```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ShowDeviceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].Number
    string    Terminal number.
  [N].RegStatus
    string    Registration status.
    * 0: registered.
    * 1: not registered.
  [N].CallStatus
    string    Call status.
    * 0: offline.
    * 1: idle.
    * 2: in use.
    * 3: invalid value for non-meeting hard terminals.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "CallStatus": "1",
    "Number": "80001236",
    "RegStatus": "0"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
