# ListPushChannels

查询推送通道列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/push-channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页记录数，取值范围为非负整数，默认值为10
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud IoTEdge ListPushChannels/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
  channels.[N].channel_id
    string    规则ID
  channels.[N].name
    string    规则名称
  channels.[N].channel
    string    通道
  channels.[N].endpoint
    string    推送地址信息
  channels.[N].description
    string    规则描述
  channels.[N].create_time
    string    创建时间
  channels.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channels": [
    {
      "channel": "MQTT",
      "channel_id": "123456",
      "create_time": "2020-05-28T11:31:29.740Z",
      "description": "将注塑机数据推送至broker",
      "endpoint": "ssl://192.168.1.1:8883",
      "name": "注塑机",
      "update_time": "2020-05-28T11:31:29.740Z"
    }
  ],
  "count": 15,
  "page_info": {
    "limit": 10,
    "offset": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
