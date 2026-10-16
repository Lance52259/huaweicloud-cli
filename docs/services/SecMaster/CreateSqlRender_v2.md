# CreateSqlRender

Adhoc sql参数渲染

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries/sql-render`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster CreateSqlRender/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateSqlRender/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "from": 1,
    "inter_active_params": [
      {
        "key": "value",
        "operator": "value",
        "value": "value"
      }
    ],
    "query": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "session_id": "value",
    "time_zone": "value",
    "to": 1,
    "transform_query": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateSqlRender/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
