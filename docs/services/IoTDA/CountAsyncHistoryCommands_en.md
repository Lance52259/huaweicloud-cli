# CountAsyncHistoryCommands

Collects statistics on the total number of historical commands of a device.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands-history/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, which is provided only for the IoT Stage service.
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the command is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --command_name
    optional    string    query    **Parameter description**: command name.
  --end_time
    optional    string    query    **Parameter description**: records of command delivered before **endTime** are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --start_time
    optional    string    query    **Parameter description**: records of command delivered after **startTime** are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --status
    optional    string    query    **Parameter description**: command status.
```

## Examples

1. Run `hcloud IoTDA CountAsyncHistoryCommands --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CountAsyncHistoryCommands --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  },
  "query": {
    "command_name": "value",
    "end_time": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud IoTDA CountAsyncHistoryCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records that meet the filter criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
