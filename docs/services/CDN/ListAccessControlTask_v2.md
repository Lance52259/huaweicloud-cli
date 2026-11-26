# ListAccessControlTask

查询封禁/解禁URL任务，如需使用本接口，请提交工单申请。
- 单租户调用频率：30次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/content/access-control-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --end_time
    optional    integer    query    查询结束时间戳（毫秒），不传默认3天前，需与开始时间戳同时指定，时间跨度不能超过7天。
  --limit
    optional    integer    query    单次查询数据条数，上限为10000，默认为10。
  --offset
    optional    integer    query    偏移量：特定数据字段与起始数据字段位置的距离，默认为0。
  --start_time
    optional    integer    query    查询起始时间戳（毫秒），不传默认为当前时间，需与结束时间戳同时指定，时间跨度不能超过7天。
  --status
    optional    string    query    任务状态，状态类型：processing：处理中；succeed：完成；failed：失败。
  --task_id
    optional    string    query    **参数解释：**
    封禁/解禁任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ListAccessControlTask/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListAccessControlTask/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ListAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  access_control_tasks.[N].id
    string    任务id。
  access_control_tasks.[N].urls.[N]
    array<string>    url列表。
  access_control_tasks.[N].status
    string    任务状态，状态类型：processing：处理中；succeed：完成；failed：失败。
  access_control_tasks.[N].action
    string    任务类型，unban：解禁任务；ban：封禁任务。
  access_control_tasks.[N].create_time
    integer    创建时间戳（毫秒）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_control_tasks": [
    {
      "action": "unban",
      "create_time": 1652325740318,
      "id": "71xxxxxxxxxxxxxxxxxxxxxxxxxxxxff",
      "status": "succeed",
      "urls": [
        "https://www.example.com/1.txt",
        "http://www.example.com/2.txt"
      ]
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
