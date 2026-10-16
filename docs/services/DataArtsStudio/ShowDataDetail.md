# ShowDataDetail

资产详情接口，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/entities/guid/{{guid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --guid
    required    string    path    资产guid
  --ignore_relationships
    optional    boolean    query    是否忽略关联资产 缺省值：false
```

## 请求示例

```bash
hcloud DataArtsStudio ShowDataDetail --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  entity.version
    number    数据版本
  entity.relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  entity.super_type_names.[N]
    array<string>    父类资产类型
  entity.business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  entity.multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  entity.privilege_info.privileges.[N]
    array<string>    特权列表
  entity.privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  entity.extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  entity.guid
    string    资产guid
  entity.type_name
    string    资产类型名称
  entity.type_display_name
    string    类型展示名称
  entity.display_text
    string    展示名称
  entity.attributes
    object    资产属性，Map<String, Object>
  entity.updated_attributes.[N]
    array<string>    修改属性列表
  entity.project_id
    string    项目id
  entity.domain_id
    string    主账号id
  entity.instance_id.[N]
    array<string>    实例化id
  entity.workspace_id.[N]
    array<string>    空间id列表
  entity.status
    string    状态
  entity.created_by
    string    创建人
  entity.updated_by
    string    修改人
  entity.create_time
    string    创建时间
  entity.update_time
    string    修改时间
  referred_entities
    object    关联资产信息，结构体Map<String, Entity>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entity": {
    "attributes": {
      "baseType": "Source",
      "catalogId": "",
      "click_through": 10,
      "clusterId": "",
      "createTime": "2022-12-09T01:59:42.319+00:00",
      "description": "This temp entity was generated from DLF lineage service",
      "favorites_count": 0,
      "host": "",
      "id": "f9338475eb8c4cbda61b85c05908a432",
      "is_favorite": 0,
      "name": "dws_4autotest1_nomodify",
      "owner": "username",
      "path": "",
      "port": 8000,
      "projectId": "",
      "qualifiedName": "dws@a96be22c-77f3-46ea-96ab-c8913052ec7d",
      "sourceType": "dws",
      "workspaceVsId": {}
    },
    "business_attributes": {
      "businessName": {
        "confidence": 1,
        "confirmed": true,
        "name": "dws0505"
      }
    },
    "create_time": "2023-05-17T06:32:00.511+00:00",
    "display_text": "dws0505",
    "domain_id": 123456,
    "extended_attributes": {},
    "guid": "a14d047e-3d67-4f71-90f0-53b6759a7fa5",
    "instance_id": [
      "123456"
    ],
    "multi_attributes": {
      "tags": [
        {
          "confidence": 1,
          "confirmed": false,
          "name": "个人数据误删"
        }
      ]
    },
    "privilege_info": {
      "inherit_privileges": [],
      "privileges": []
    },
    "project_id": 123456,
    "status": "ACTIVE",
    "super_type_names": [
      "base.Asset",
      "base.Infrastructure"
    ],
    "type_display_name": "数据源",
    "type_name": "dataasset.Source",
    "update_time": "2023-05-17T06:32:00.511+00:00",
    "updated_by": "username",
    "version": 0,
    "workspace_id": [
      "123456"
    ]
  },
  "referred_entities": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
