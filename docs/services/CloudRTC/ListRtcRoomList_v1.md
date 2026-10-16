# ListRtcRoomList

指定事件范围查询这段期间创建的房间列表。

最大查询跨度90天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/rooms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息，与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app
    required    string    query    应用标识
  --end_time
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T07:00:00Z，不写默认为当前时间。
  --limit
    optional    integer    query    查询结果条数
  --offset
    optional    integer    query    查询偏移量
  --room_id
    optional    string    query    房间id
  --start_time
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不写默认读取过去1小时数据数据。
  --state
    optional    string    query    房间状态，取值如下：
    - RUNNING：开启中
    - CLOSED：已关闭
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcRoomList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcRoomList/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "room_id": "value",
    "start_time": "value",
    "state": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcRoomList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  limit
    integer    查询结果限制
  offset
    integer    查询偏移量
  room_info_list.[N].domain
    string    域名
  room_info_list.[N].app
    string    应用标识
  room_info_list.[N].room_id
    string    房间ID
  room_info_list.[N].state
    string    房间状态，取值如下：
     - RUNNING：开启中
     - CLOSED：已关闭
  room_info_list.[N].duration
    integer    房间持续时长
  room_info_list.[N].start_time
    string    房间开始时间，即第一个用户加入房间时间，UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T07:00:00Z
  room_info_list.[N].end_time
    string    房间关闭时间，即最后一个room_uuid关闭的时间，UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T07:00:00Z，若房间未关闭，则返回 “-”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 2,
  "offset": 0,
  "room_info_list": [
    {
      "app": "603f71bdfa163e500aff1106c8xxxxxx",
      "domain": "603f71bdfa163e500aff1106c8xxxxxx.sparkrtc.myhuaweicloud.com",
      "end_time": "-",
      "room_id": "ac146d0f2779916191716070xxxxxx",
      "start_time": "2021-04-23T09:55:30Z",
      "state": "RUNNING"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
