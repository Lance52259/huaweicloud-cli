# UpdateConnection

更新操作连接

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/assetcredentials/{{asset_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    操作连接ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --component_id
    required    string    body    操作连接所属的插件id
  --component_version_id
    required    string    body    操作连接所属的插件版本id
  --config
    required    string    body    具体的操作连接配置字符串，根据插件的操作连接schema配置对应字段值
  --name
    required    string    body    操作连接的名称
  --description
    optional    string    body    操作连接的描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateConnection/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateConnection/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "component_version_id": "33fd1b37-1f39-4230-86c6-2d119e9f4fac",
    "config": "{\"password\":\"******\",\"kafkaAddr\":\"aaa\",\"keyStorePassword\":\"******\",\"userName\":\"bbb\"}",
    "description": "demo_description",
    "name": "demo_create"
  },
  "path": {
    "asset_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateConnection/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  asset.id
    string    操作连接ID
  asset.project_id
    string    项目ID
  asset.workspace_id
    string    空间ID
  asset.name
    string    操作连接名称
  asset.component_id
    string    操作连接所属的插件id
  asset.component_name
    string    操作连接所属的插件id名称
  asset.component_version_id
    string    插件版本ID
  asset.type
    string    操作连接类型
  asset.status
    string    操作连接状态（SUCCESS/FAILED）
  asset.config
    string    具体的操作连接配置字符串，根据插件的操作连接schema配置对应字段值
  asset.description
    string    操作连接描述
  asset.enabled
    boolean    是否启用
  asset.create_time
    string    创建时间
  asset.creator_id
    string    创建者ID
  asset.creator_name
    string    创建者名称
  asset.update_time
    string    更新时间
  asset.modifier_id
    string    更新者ID
  asset.modifier_name
    string    更新者名称
  asset.defense_type
    string    下发应急策略时的所属的防线分类
  asset.target_project_id
    string    下发应急策略时的IAM项目ID
  asset.target_project_name
    string    下发应急策略时的IAM项目名称
  asset.target_enterprise_id
    string    下发应急策略时的企业项目ID
  asset.target_enterprise_name
    string    下发应急策略时的企业项目名称
  asset.region_id
    string    下发应急策略时的区域ID
  asset.region_name
    string    下发应急策略时的区域名称
  asset.can_be_deleted
    boolean    是否可删除，操作连接有流程在使用时，返回false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset": {
    "can_be_deleted": true,
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "component_name": "KafkaPlugIn",
    "component_version_id": "33fd1b37-1f39-4230-86c6-2d119e9f4fac",
    "config": "{\"password\":\"******\",\"kafkaAddr\":\"aaa\",\"keyStorePassword\":\"******\",\"userName\":\"bbb\"}",
    "create_time": "2022-06-16T10:37:50Z+0800",
    "creator_id": "demo_user",
    "creator_name": "demo_user",
    "defense_type": "CFW",
    "description": "demo_description",
    "enabled": true,
    "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "modifier_id": "demo_user,",
    "modifier_name": "demo_user",
    "name": "demo_create",
    "project_id": "4185bbd2-9d18-4362-92cb-46df0b24fe4e",
    "region_id": "demo_region",
    "region_name": "demo_region",
    "status": "success",
    "target_enterprise_id": "0,",
    "target_enterprise_name": "default",
    "target_project_id": "0996e7468d80f2672fa5c01432f1550b",
    "target_project_name": "demo_project",
    "type": "datasource",
    "update_time": "2022-06-16T10:37:50Z+0800",
    "workspace_id": "ce7bed87-a3eb-4ff9-8bd0-b23ab3ef7b19"
  },
  "code": "00000000",
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
