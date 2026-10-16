# ListQOSTemplates

查询QoS规格列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/qostemplates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --limit
    optional    string    query    每页显示的条目数量，取值必须是正整数。
  --name
    optional    string    query    QoS规格名称。
  --priority
    optional    string    query    优先级。
  --start
    optional    string    query    查询起始位置，取值必须是非负整数。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListQOSTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListQOSTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "priority": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListQOSTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qos_templates": [
    {
      "accept_average_bandwidth": 4000,
      "accept_burst_size": 4000,
      "accept_max_bandwidth": 4000,
      "id": "0",
      "name": "qos-default",
      "priority": 2,
      "send_average_bandwidth": 4000,
      "send_burst_size": 4000,
      "send_max_bandwidth": 4000
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
