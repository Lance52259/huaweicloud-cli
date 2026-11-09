# ShowTaskLogs

查询部署记录的执行日志。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{app_id}}/records/{{record_id}}/logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --app_id
    required    string    path    应用id
  --record_id
    required    string    path    部署记录id
  --end_offset
    required    string    query    结束位置，开始为0；长度1-19
  --offset
    required    string    query    起始位置，默认0；长度1-19
  --step_id
    optional    string    query    步骤id；如果传，则按step查询日志；长度1-60
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ShowTaskLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ShowTaskLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "app_id": "value",
    "record_id": "value"
  },
  "query": {
    "end_offset": "value",
    "offset": "value",
    "step_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ShowTaskLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.has_more
    boolean    是否有更多日志信息
  result.text
    string    日志信息
  result.offset
    string    日志起始偏移量
  result.end_offset
    string    日志末位偏移量，与offset参数配合使用
  status
    string    查询部署日志状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "end_offset": 36280,
      "has_more": false,
      "offset": 21594,
      "text": "[2023/10/29 14:42:37.380 GMT+08:00] [INFO]..."
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
