# RunActionsOnGroup

操作用户组，如添加用户、删除用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{group_id}}/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    桌面用户组ID。
  --op_type
    required    string    body    操作类型。
    * ADD： 添加
    * DELETE： 删除
  --user_ids.[N]
    required    array<string>    body    要添加或移除的用户Id列表。
```

## 请求示例

1. 执行 `hcloud Workspace RunActionsOnGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace RunActionsOnGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "op_type": "value",
    "user_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace RunActionsOnGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
