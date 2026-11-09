# BatchBindMigrationResourceToWorkspace

批量关联或取消关联数据集成资源到工作空间，通过workspaces中的action字段区分操作类型。action为band表示关联，action为remove表示取消关联。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/migration/batch-bind-workspace`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "banding_resource_list": [
      {
        "resource_id": "b1bb2f10-705b-4124-91b7-b890450cc094",
        "resource_name": "migration_60071039_0618",
        "workspaces": [
          {
            "action": "band",
            "id": "48a90d06914342709b3d7e24ae17de6f"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
