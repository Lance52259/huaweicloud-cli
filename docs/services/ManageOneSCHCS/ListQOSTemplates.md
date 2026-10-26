# ListQOSTemplates

查询QoS规格列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/qostemplates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListQOSTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListQOSTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListQOSTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
