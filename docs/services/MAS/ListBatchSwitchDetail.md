# ListBatchSwitchDetail

查询详细应用级切换任务

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/applications/{{application_id}}/switch/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    -
  --instance_id
    required    string    path    -
  --job_id
    required    string    path    -
  --page
    optional    integer    query    -
  --size
    optional    integer    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MAS ListBatchSwitchDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS ListBatchSwitchDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_id": "value",
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MAS ListBatchSwitchDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  data.[N].created_date
    string    -
  data.[N].detail
    string    -
  data.[N].id
    string    -
  data.[N].job_id
    string    -
  data.[N].monitor_id
    string    -
  data.[N].monitor_name
    string    -
  data.[N].status
    string    -
  data.[N].updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data": [
    {
      "created_date": "string",
      "detail": "string",
      "id": "string",
      "job_id": "string",
      "monitor_id": "string",
      "monitor_name": "string",
      "status": "string",
      "updated_date": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
