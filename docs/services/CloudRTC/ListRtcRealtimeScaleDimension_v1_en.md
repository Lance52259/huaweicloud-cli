# ListRtcRealtimeScaleDimension

This API is used to query the statistics on scale-related indicators in a specified dimension. Scale-related data can be ranked based on the number of online users in a specified dimension.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/realtime/scale/dimension`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
