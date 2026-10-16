# ListCollectorChannelGroup

列出采集通道分组

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --name
    optional    string    query    名称
```

## 请求示例

```bash
hcloud SecMaster ListCollectorChannelGroup/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].group_id
    string    UUID
  [N].name
    string    所属租户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "group_id": "72ce1e35-af50-4bfc-8761-7781b75431ae",
    "name": "111"
  },
  {
    "group_id": "cfbb9194-8cd9-484e-8142-d68d221396f4",
    "name": "test"
  },
  {
    "group_id": "0c56f1bd-68fd-4d1f-b2f4-310b72b12dcd",
    "name": "POC"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
