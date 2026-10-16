# ListRtcRealtimeScaleDimension

对规模相关的数据，根据指定维度按在线用户数排名，获取规模相关的指标在指定维度下的统计数据

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/realtime/scale/dimension`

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
  --dimension
    required    string    query    维度类型:
    region:省份
    access_net:网络类型
    platform:系统平台
    sdk:SDK版本
  --metric
    required    string    query    查询的数据类型
     OnlineUsers:在线用户数
  --time
    required    string    query    查询时刻。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ
  --room_id
    optional    string    query    房间ID
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcRealtimeScaleDimension/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].dimension
    string    维度值，如查询维度为region，则此处取值可能为GD
  dimensions.[N].online_users
    integer    在线观众数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dimensions": [
    {
      "dimension": "GD",
      "value": 10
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
