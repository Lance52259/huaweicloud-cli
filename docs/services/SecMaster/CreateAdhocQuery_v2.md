# CreateAdhocQuery

创建adhoc查询

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries`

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
    optional    integer    body    起始范围
  --query
    optional    string    body    具体查询
  --query_type
    optional    string    body    查询类型
  --script_params.[N].key
    optional    string    body    键
  --script_params.[N].value
    optional    string    body    值
  --session_id
    optional    string    body    UUID
  --source_page
    optional    string    body    源页
  --sql_render_from
    optional    integer    body    起始范围
  --sql_render_to
    optional    integer    body    终止范围
  --time_zone
    optional    string    body    时区
  --to
    optional    integer    body    终止范围
```

## 请求示例

1. 执行 `hcloud SecMaster CreateAdhocQuery/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAdhocQuery/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "from": 1,
    "query": "value",
    "query_type": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "session_id": "value",
    "source_page": "value",
    "sql_render_from": 1,
    "sql_render_to": 1,
    "time_zone": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateAdhocQuery/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operate_id
    string    操作ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate_id": "208915df-7150-47d9-a6f9-4aa575efd142"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
