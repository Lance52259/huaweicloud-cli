# CreateOrUpdateEntities

创建或修改资产，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/datamap/entities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)
  --entity.attributes
    optional    object    body    资产属性，Map<String, Object>
  --entity.business_attributes
    optional    object    body    业务属性，数据类型Map<String, Map<String, Object>>
  --entity.create_time
    optional    string    body    创建时间
  --entity.created_by
    optional    string    body    创建人
  --entity.display_text
    optional    string    body    展示名称
  --entity.domain_id
    optional    string    body    主账号id
  --entity.extended_attributes
    optional    object    body    拓展属性，数据结构Map<String, Object>
  --entity.guid
    optional    string    body    资产guid
  --entity.instance_id.[N]
    optional    array<string>    body    实例化id
  --entity.multi_attributes
    optional    object    body    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  --entity.privilege_info.inherit_privileges.[N]
    optional    array<string>    body    继承特权列表
  --entity.privilege_info.privileges.[N]
    optional    array<string>    body    特权列表
  --entity.project_id
    optional    string    body    项目id
  --entity.relationship_attributes
    optional    object    body    关联关系属性，数据类型Map<String, Object>
  --entity.status
    optional    string    body    状态
  --entity.super_type_names.[N]
    optional    array<string>    body    父类资产类型
  --entity.type_display_name
    optional    string    body    类型展示名称
  --entity.type_name
    optional    string    body    资产类型名称
  --entity.update_time
    optional    string    body    修改时间
  --entity.updated_attributes.[N]
    optional    array<string>    body    修改属性列表
  --entity.updated_by
    optional    string    body    修改人
  --entity.version
    optional    number    body    数据版本
  --entity.workspace_id.[N]
    optional    array<string>    body    空间id列表
  --referred_entities
    optional    object    body    关联资产信息，结构体Map<String, Entity>
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateOrUpdateEntities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateOrUpdateEntities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "entity": {
      "attributes": "value",
      "business_attributes": "value",
      "create_time": "value",
      "created_by": "value",
      "display_text": "value",
      "domain_id": "value",
      "extended_attributes": "value",
      "guid": "value",
      "instance_id": [
        {}
      ],
      "multi_attributes": "value",
      "privilege_info": {
        "inherit_privileges": [
          {}
        ],
        "privileges": [
          {}
        ]
      },
      "project_id": "value",
      "relationship_attributes": "value",
      "status": "value",
      "super_type_names": [
        {}
      ],
      "type_display_name": "value",
      "type_name": "value",
      "update_time": "value",
      "updated_attributes": [
        {}
      ],
      "updated_by": "value",
      "version": 1,
      "workspace_id": [
        {}
      ]
    },
    "referred_entities": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateOrUpdateEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
