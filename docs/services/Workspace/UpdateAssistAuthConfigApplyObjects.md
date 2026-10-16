# UpdateAssistAuthConfigApplyObjects

更新辅助认证应用对象列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/assist-auth-config/apply-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --add.[N].object_id
    optional    string    body    用户/用户组id。
  --add.[N].object_name
    optional    string    body    用户/用户组名称。
  --add.[N].object_type
    optional    string    body    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
  --delete.[N].object_id
    optional    string    body    用户/用户组id。
  --delete.[N].object_name
    optional    string    body    用户/用户组名称。
  --delete.[N].object_type
    optional    string    body    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
```

## 请求示例

1. 执行 `hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ],
    "delete": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
