# UpdateShareFolderAssignment

批量添加或者移除共享目录成员。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/assign-share-folder`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --storage_claim_id
    required    string    body    WKS存储目录声明ID。
  --add_items.[N].attach
    optional    string    body    目标。
  --add_items.[N].attach_type
    optional    string    body    关联对象类型：
    * `USER` -  用户
    * `USER_GROUP` - 用户组
  --add_items.[N].policy_statement_id
    optional    string    body    策略ID。
  --del_items.[N].attach
    optional    string    body    目标。
  --del_items.[N].attach_type
    optional    string    body    关联对象类型：
    * `USER` -  用户
    * `USER_GROUP` - 用户组
```

## 请求示例

1. 执行 `hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_items": [
      {
        "attach": "value",
        "attach_type": "value",
        "policy_statement_id": "value"
      }
    ],
    "del_items": [
      {
        "attach": "value",
        "attach_type": "value"
      }
    ],
    "storage_claim_id": "value"
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
