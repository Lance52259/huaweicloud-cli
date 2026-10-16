# ListRtcUserList

指定事件范围查询这段期间加入房间的用户列表。

最大查询跨度90天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/users`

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
    required    string    query    应用id
  --end_time
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不写默认为当前时间。
  --isp
    optional    array<string>    query    用户接入运营商
  --limit
    optional    integer    query    查询结果限制
  --nickname
    optional    string    query    用户昵称
  --offset
    optional    integer    query    查询偏移量
  --region
    optional    array<string>    query    用户省份，支持省份名或缩写，如广东或者GD
  --room_id
    optional    string    query    房间id
  --start_time
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不写默认读取过去1小时数据数据。
  --state
    optional    array<string>    query    用户状态，取值如下：
    - FAIL：加入失败
    - ONLINE：在线
    - OFFLINE：离开
  --type
    optional    string    query    查询模式，取值如下：
    - detail：会话级
    - summary：用户级（默认）
  --uid
    optional    string    query    用户id
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcUserList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcUserList/v1 --skeleton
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

```bash
hcloud CloudRTC ListRtcUserList/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  users.[N].domain
    string    域名
  users.[N].app
    string    应用标识
  users.[N].room_id
    string    房间ID
  users.[N].uid
    string    用户id
  users.[N].session
    string    会话id
  users.[N].state
    string    用户状态
      - FAIL： 加入失败
      - ONLINE：在线
      - OFFLINE：离开
  users.[N].nick_name
    string    用户昵称
  users.[N].ip
    string    用户接入IP
  users.[N].region
    string    用户接入IP所在省份
  users.[N].isp
    string    用户接入IP所在运营商
  users.[N].device_model
    string    用户设备型号
  users.[N].platform
    string    用户设备平台
  users.[N].sdk
    string    用户sdk版本
  users.[N].join_time
    string    用户加入房间时间。格式为：YYYY-MM-DDThh:mm:ssZ
  users.[N].leave_time
    string    用户离开房间时间。格式为：YYYY-MM-DDThh:mm:ssZ，若用户未离开，则返回 “-”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": "1,",
  "users": [
    {
      "app": "603f71bdfa163e500aff1106c8xxxxx",
      "device_model": "iphone",
      "domain": "603f71bdfa163e500aff1106c8bxxxxx.sparkrtc.myhuaweicloud.com",
      "end_time": "-",
      "ip": "113.140.81.xx",
      "isp": "CTCC",
      "nick_name": "xxxxx",
      "platform": "web-Mac10_15_4",
      "region": "陕西",
      "room_id": "ac146d0f27799161917160702xxxxx",
      "sdk": "1.4.0",
      "session": "0afa1af5a41a11eb802b7d4bc77xxxxx",
      "start_time": "2021-04-23T09:55:32Z",
      "state": "ONLINE",
      "uid": "xxxxx"
    }
  ]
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
