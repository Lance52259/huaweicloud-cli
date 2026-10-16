# ListConnections

操作连接列表查询接口

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/assetcredentials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --component_name
    optional    string    query    插件名称
  --create_end_time
    optional    string    query    创建结束时间
  --create_start_time
    optional    string    query    创建起始时间
  --creator_name
    optional    string    query    创建人
  --description
    optional    string    query    描述
  --is_defense_type
    optional    boolean    query    是否用于应急策略的操作连接
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --modifier_name
    optional    string    query    修改人
  --name
    optional    string    query    连接名称
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --update_end_time
    optional    string    query    修改结束时间
  --update_start_time
    optional    string    query    修改起始时间
```

## 请求示例

1. 执行 `hcloud SecMaster ListConnections/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListConnections/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "component_name": "value",
    "create_end_time": "value",
    "create_start_time": "value",
    "creator_name": "value",
    "description": "value",
    "is_defense_type": true,
    "limit": 1,
    "modifier_name": "value",
    "name": "value",
    "offset": 1,
    "update_end_time": "value",
    "update_start_time": "value"
  }
}
```

```bash
hcloud SecMaster ListConnections/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    数据总量
  asset.[N].id
    string    操作连接ID
  asset.[N].project_id
    string    项目ID
  asset.[N].workspace_id
    string    空间ID
  asset.[N].name
    string    操作连接名称
  asset.[N].component_id
    string    操作连接所属的插件id
  asset.[N].component_name
    string    操作连接所属的插件id名称
  asset.[N].component_version_id
    string    插件版本ID
  asset.[N].type
    string    操作连接类型
  asset.[N].status
    string    操作连接状态（SUCCESS/FAILED）
  asset.[N].config
    string    具体的操作连接配置字符串，根据插件的操作连接schema配置对应字段值
  asset.[N].description
    string    操作连接描述
  asset.[N].enabled
    boolean    是否启用
  asset.[N].create_time
    string    创建时间
  asset.[N].creator_id
    string    创建者ID
  asset.[N].creator_name
    string    创建者名称
  asset.[N].update_time
    string    更新时间
  asset.[N].modifier_id
    string    更新者ID
  asset.[N].modifier_name
    string    更新者名称
  asset.[N].defense_type
    string    下发应急策略时的所属的防线分类
  asset.[N].target_project_id
    string    下发应急策略时的IAM项目ID
  asset.[N].target_project_name
    string    下发应急策略时的IAM项目名称
  asset.[N].target_enterprise_id
    string    下发应急策略时的企业项目ID
  asset.[N].target_enterprise_name
    string    下发应急策略时的企业项目名称
  asset.[N].region_id
    string    下发应急策略时的区域ID
  asset.[N].region_name
    string    下发应急策略时的区域名称
  asset.[N].can_be_deleted
    boolean    是否可删除，操作连接有流程在使用时，返回false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset": [
    {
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
    }
  ],
  "code": "00000000",
  "message": "",
  "total": 1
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
