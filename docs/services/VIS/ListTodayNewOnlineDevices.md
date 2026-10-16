# ListTodayNewOnlineDevices

获取当前project下，最新上线（即之前没有上线记录）的GB/T28181设备列表。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/operation/todayNewOnlineDeviceList`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --device_id
    optional    string    query    按照设备ID过滤。支持模糊查询。
  --limit
    optional    integer    query    返回结果的最大条目数，取值范围为1～1000，必须与offset一起使用。与offset同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。
  --offset
    optional    integer    query    查询的开始位置，取值范围为1～100000，必须与limit一起使用。与limit同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。如果offset超过数据总条数，则结果返回空列表。
  --order_by
    optional    string    query    排序的字段，取值范围。
    - username：用户名。
    - device_id：设备Id。
    - created_at：视频流创建时间。
    - updated_at：最后更新时间。
    
    默认值为created_at，即按照创建时间排序。需要配置offset和limit参数，order_by参数才会生效。
  --sort
    optional    string    query    返回结果的排序规则。
    - ASC：表示升序。
    - DESC：表示降序。
    
    默认为ASC，需要有offset和limit参数，sort参数才会生效。
  --state
    optional    string    query    按照设备状态过滤，取值范围。
    - UNREGISTERED：未注册。
    - ONLINE：未邀约。
    - OFFLINE：已下线。
    
    不区分大小写。
  --type
    optional    string    query    按照设备类型过滤。可选参数为IPC。
```

## 请求示例

1. 执行 `hcloud VIS ListTodayNewOnlineDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListTodayNewOnlineDevices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "device_id": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value",
    "state": "value",
    "type": "value"
  }
}
```

```bash
hcloud VIS ListTodayNewOnlineDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  channels_query
    string    设备通道更新状态。
  device_id
    string    设备ID。
  state
    string    设备状态。
  type
    string    设备类型。
  username
    string    设备注册时所使用的GB/T28181用户名。
  suffix
    string    视频流名称后缀。
  channels.[N].channel_id
    string    通道ID。
  channels.[N].device_id
    string    设备ID。
  channels.[N].access_strategy.random_strategy
    string    接入类型。包括如下。
    - RANDOM：随机接入。
    - CONSECUTIVE：连续接入。
  channels.[N].access_strategy.start_time
    string    接入策略开始时间。
  channels.[N].access_strategy.end_time
    string    接入策略结束时间。
  channels.[N].access_strategy.total_length
    string    接入总时长。单位：分钟。
  channels.[N].access_strategy.periodicity
    string    接入周期型。取值范围如下。
    - ONCE：执行一次。
    - DAY：每天执行。
  channels.[N].access_strategy.state
    string    前接入策略启用状态。可选值如下。
    - STOPPED：停用。
    - STARTED：启用。
  channels.[N].stream_id
    string    通道关联的视频流ID。
  channels.[N].stream_name
    string    通道关联的视频流名称。
  channels.[N].suffix
    string    视频流名称后缀。
  channels.[N].invitation_status
    string    邀约状态如下。
    - UNREGISTERED：未注册。
    - ONLINE：未邀约。
    - INVITING：正在邀约。
    - INVITE_SUCCESS：邀约成功。
    - CANCELING：正在取消。
    - TEMPORARY_OFFLINE：暂时掉线。
    - OFFLINE：已下线。
  channels.[N].tcp_priority
    string    是否配置通道优先选择TCP协议传输。取值范围如下。
    - TRUE：是。
    - FALSE：否。
    
    默认值FALSE。
  channels.[N].tcp_support
    string    通道是否支持TCP协议传输。取值范围如下。
    - TRUE：是。
    - FALSE：否。
    
    默认值FALSE。
  channels.[N].created_at
    string    通道注册时间，格式为：YYYY-MM-DDTHH:MM:SSZ（UTC时间）。
  channels.[N].updated_at
    string    通道更新时间，格式为：YYYY-MM-DDTHH:MM:SSZ（UTC时间）。
  description
    string    描述信息。
  created_at
    string    创建时间。格式为：YYYY-MM-DDTHH:MM:SSZ(UTC时间)。
  updated_at
    string    更新时间。格式为：YYYY-MM-DDTHH:MM:SSZ(UTC时间)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "channels": [
      {
        "access_strategy": {
          "end_time": "12:00",
          "periodicity": "DAY",
          "random_strategy": "RANDOM",
          "start_time": "10:40",
          "state": "STOPPED",
          "total_length": "10"
        },
        "channel_id": "3402000000**********",
        "created_at": "2019-04-16T01:43:11Z",
        "device_id": "2388252780**********",
        "invitation_status": "OFFLINE",
        "stream_id": "stream-0P5g9fQ2",
        "stream_name": "channel_2388252780**********_3402000000**********_xc",
        "suffix": "xc",
        "tcp_priority": "FALSE",
        "tcp_support": "FALSE",
        "updated_at": "2019-04-17T12:26:24Z"
      }
    ],
    "channels_query": "QUERIED",
    "created_at": "2019-04-15T09:37:58Z",
    "description": null,
    "device_id": "2388252780**********",
    "state": "OFFLINE",
    "suffix": null,
    "type": "NVR",
    "updated_at": "2019-04-17T14:30:02Z",
    "username": "2388252780**********"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, offset should be in range [0, 100000]."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
