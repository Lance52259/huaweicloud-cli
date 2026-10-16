# BatchDeleteServerGroupMember

将弹性云服务器移出云服务器组。移出后，该云服务器与云服务器组中的成员不再遵从反亲和策略。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/os-server-groups/{{server_group_id}}/remove_members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    -
  --server_ids.[N]
    required    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud ECS BatchDeleteServerGroupMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS BatchDeleteServerGroupMember --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

```bash
hcloud ECS BatchDeleteServerGroupMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    -
  servers.[N].status
    string    -
  servers.[N].server_id
    string    -
  servers.[N].fail_reason
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "fail_reason": "string",
      "server_id": "string",
      "status": "string"
    }
  ],
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
