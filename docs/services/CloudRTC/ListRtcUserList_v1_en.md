# ListRtcUserList

Lists users who joined a room within a specified period.

The maximum query time span is 90 days.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/users`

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
    required    string    query    Application ID.
  --end_time
    optional    string    query    Time when the query ends. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z. If this parameter is not specified, the current time is used by default.
  --isp
    optional    array<string>    query    ISP to which the user belongs.
  --limit
    optional    integer    query    Number of records in the query result.
  --nickname
    optional    string    query    Nickname of the user.
  --offset
    optional    integer    query    Query offset.
  --region
    optional    array<string>    query    Province where the user is located. The value can be the full name or abbreviation of a province, for example, Guangdong or GD.
  --room_id
    optional    string    query    Room ID.
  --start_time
    optional    string    query    Time when the query starts. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z. If this parameter is not specified, data of the last hour is read by default.
  --state
    optional    array<string>    query    User status. The options are as follows:
    - FAIL: The user fails to join a room.
    - ONLINE: The user is in the room.
    - OFFLINE: The user has left the room.
  --type
    optional    string    query    Query mode. The options are as follows:
    - detail: session level
    - summary: subscriber level (default)
  --uid
    optional    string    query    User ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcUserList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcUserList/v1 --skeleton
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
    "end_time": "value",
    "isp": [
      "value1"
    ],
    "limit": 1,
    "nickname": "value",
    "offset": 1,
    "region": [
      "value1"
    ],
    "room_id": "value",
    "start_time": "value",
    "state": [
      "value1"
    ],
    "type": "value",
    "uid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcUserList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  limit
    integer    Number of records in the query result.
  offset
    integer    Query offset.
  users.[N].domain
    string    Domain name.
  users.[N].app
    string    Application identifier.
  users.[N].room_id
    string    Room ID.
  users.[N].uid
    string    User ID.
  users.[N].session
    string    Session ID.
  users.[N].state
    string    User Status
      - FAIL: The user fails to join a room.
      - ONLINE: The user is in the room.
      - OFFLINE: The user has left the room.
  users.[N].nick_name
    string    Nickname of the user.
  users.[N].ip
    string    User IP address.
  users.[N].region
    string    Province where the user IP address is located.
  users.[N].isp
    string    ISP to which the user IP address belongs.
  users.[N].device_model
    string    User device model.
  users.[N].platform
    string    User device platform.
  users.[N].sdk
    string    User SDK version.
  users.[N].join_time
    string    Time when the user joins a room. The format is YYYY-MM-DDThh:mm:ssZ.
  users.[N].leave_time
    string    Time when the user leaves a room. The format is YYYY-MM-DDThh:mm:ssZ. If the user does not leave a room, a hyphen (-) is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": "10,",
  "offset": 0,
  "total": "1,",
  "users": [
    {
      "app": "603f71bdfa163e500aff1106c8xxxxx",
      "device_model": "iphone",
      "domain": "603f71bdfa163e500aff1106c8bxxxxx.sparkrtc.myhuaweicloud.com",
      "ip": "113.140.81.xx",
      "isp": "CTCC",
      "join_time": "2021-04-23T09:55:32Z",
      "leave_time": "-",
      "nick_name": "xxxxx",
      "platform": "web-Mac10_15_4",
      "region": "Shaanxi",
      "room_id": "ac146d0f27799161917160702xxxxx",
      "sdk": "1.4.0",
      "session": "0afa1af5a41a11eb802b7d4bc77xxxxx",
      "state": "ONLINE",
      "uid": "xxxxx"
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
