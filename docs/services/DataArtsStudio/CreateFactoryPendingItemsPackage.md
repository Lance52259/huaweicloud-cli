# CreateFactoryPendingItemsPackage

待发布包发布

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/pending-items/package`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --apply_user_id
    required    string    body    发包人id，可从 查询待发布包列表接口 获取。
  --approver_ids.[N]
    required    array<string>    body    审批人id，可通过管理中心-> 查询空间用户信息 接口 获取，且具有管理员或者部署者权限。
  --package_name
    required    string    body    发布包名称
  --pending_item_list.[N]
    required    array<string>    body    待发布包id，可从 查询待发布包列表接口 获取。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateFactoryPendingItemsPackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateFactoryPendingItemsPackage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_user_id": "value",
    "approver_ids": [
      {}
    ],
    "package_name": "value",
    "pending_item_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateFactoryPendingItemsPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  package_name
    string    发布包名称
  release_package_id
    string    发布包ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "package_name": "job_0948_20250513112100444444",
  "release_package_id": "13"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
