# ShowTimeline

指定不同的任务ID可以展示当前任务创建时间、启动时间、重试、重置等操作的时间轴信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/timelines`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ShowTimeline/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowTimeline/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ShowTimeline/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  timelines.[N].name
    string    时间轴名称。
  timelines.[N].status
    string    状态。
    取值：success, failed
  timelines.[N].operation_time
    string    操作时间。
  timelines.[N].user_name
    string    用户名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "timelines": [
    {
      "name": "CONFIG_SPEED",
      "operation_time": "2024-12-19T03:44:36Z",
      "status": "success",
      "user_name": "user_name1"
    },
    {
      "name": "CREATE_JOB",
      "operation_time": "2024-12-19T03:39:18Z",
      "status": "success",
      "user_name": "user_name1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
