# CreateSqlRender

Adhoc sql参数渲染

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries/sql-render`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --from
    optional    integer    body    起始
  --inter_active_params.[N].key
    optional    string    body    键
  --inter_active_params.[N].operator
    optional    string    body    查询操作
  --inter_active_params.[N].value
    optional    string    body    值
  --query
    optional    string    body    查询语句
  --script_params.[N].key
    optional    string    body    键
  --script_params.[N].value
    optional    string    body    值
  --session_id
    optional    string    body    Console会话ID
  --time_zone
    optional    string    body    时区
  --to
    optional    integer    body    终止
  --transform_query
    optional    string    body    查询语句
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateSqlRender/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateSqlRender/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "from": 0,
    "inter_active_params": [
      {
        "key": "string",
        "operator": "string",
        "value": "string"
      }
    ],
    "query": "string",
    "script_params": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "session_id": "string",
    "time_zone": "string",
    "to": 0,
    "transform_query": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateSqlRender/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operate_id
    string    Flink SQL Gateway操作ID，用于后续查询数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate_id": "ae4f9fb0-efcb-41cf-9be3-e99c825d6e60"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
