# BatchBindMigrationResourceToWorkspace

批量关联或取消关联数据集成资源到工作空间，通过workspaces中的action字段区分操作类型。action为band表示关联，action为remove表示取消关联。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/migration/batch-bind-workspace`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --banding_resource_list.[N].resource_id
    required    string    body    资源ID。
  --banding_resource_list.[N].resource_name
    required    string    body    资源名称。
  --banding_resource_list.[N].workspaces.[N].action
    required    string    body    操作类型，band表示关联资源到工作空间，remove表示取消关联。
  --banding_resource_list.[N].workspaces.[N].id
    required    string    body    工作空间ID。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "banding_resource_list": [
      {
        "resource_id": "value",
        "resource_name": "value",
        "workspaces": [
          {
            "action": "value",
            "id": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
