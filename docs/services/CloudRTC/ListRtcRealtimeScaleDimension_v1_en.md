# ListRtcRealtimeScaleDimension

This API is used to query the statistics on scale-related indicators in a specified dimension. Scale-related data can be ranked based on the number of online users in a specified dimension.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/realtime/scale/dimension`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app
    required    string    query    Application identifier.
  --dimension
    required    string    query    Dimension type.
    - region: province
    - access_net: network type
    - platform: system platform
    - sdk: SDK version
  --metric
    required    string    query    Data type:
     OnlineUsers: number of online users
  --time
    required    string    query    Query time. UTC time in the format of YYYY-MM-DDThh:mm:ssZ.
  --room_id
    optional    string    query    Room ID.
```

## Examples

1. Run `hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "dimension": "value",
    "metric": "value",
    "room_id": "value",
    "time": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].dimension
    string    Dimension value. For example, if the query dimension is region, the value of this parameter may be GD.
  dimensions.[N].online_users
    integer    Number of online users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dimensions": [
    {
      "dimension": "GD",
      "online_users": 10
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
