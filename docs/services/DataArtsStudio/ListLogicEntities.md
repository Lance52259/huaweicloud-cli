# ListLogicEntities

获取主题目录下逻辑实体。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/datamap/logicentitys/guid/{{guid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --guid
    required    string    path    主题目录资产guid，获取方法请参见[数据资产guid](dataartsstudio_02_0351.xml)。
```

## 请求示例

```bash
hcloud DataArtsStudio ListLogicEntities --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].version
    number    数据版本
  [N].relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  [N].super_type_names.[N]
    array<string>    父类资产类型
  [N].business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  [N].multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  [N].privilege_info.privileges.[N]
    array<string>    特权列表
  [N].privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  [N].extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  [N].guid
    string    资产guid
  [N].type_name
    string    资产类型名称
  [N].type_display_name
    string    类型展示名称
  [N].display_text
    string    展示名称
  [N].attributes
    object    资产属性，Map<String, Object>
  [N].updated_attributes.[N]
    array<string>    修改属性列表
  [N].project_id
    string    项目id
  [N].domain_id
    string    主账号id
  [N].instance_id.[N]
    array<string>    实例化id
  [N].workspace_id.[N]
    array<string>    空间id列表
  [N].status
    string    状态
  [N].created_by
    string    创建人
  [N].updated_by
    string    修改人
  [N].create_time
    string    创建时间
  [N].update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "attributes": {
      "alias": "",
      "approvalOwner": "",
      "baseType": "LogicEntity",
      "businessOwner": "",
      "catalogId": "catalog@cn-north-7",
      "code": "test12",
      "createBy": "",
      "createTime": "2025-02-26T09:15:46.094+00:00",
      "description": "无",
      "id": "",
      "isHidden": false,
      "name": "test12",
      "nameEng": "",
      "owner": "",
      "path": "171abda634d44255961998b067bd2c40/slf_test1",
      "publishStatus": "",
      "qualifiedName": "slf_test1.test12@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "selfDefinedFields": "",
      "updateBy": "",
      "updateTime": "2025-02-26T09:15:46.094+00:00"
    },
    "business_attributes": {
      "businessName": {
        "confidence": 1,
        "confirmed": true,
        "name": "test12"
      },
      "category": {
        "confidence": 1,
        "confirmed": true,
        "path": "171abda634d44255961998b067bd2c40/slf_test1"
      }
    },
    "create_time": "2025-02-26T09:15:46.463+00:00",
    "created_by": "username",
    "display_text": "test12",
    "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
    "extended_attributes": {},
    "guid": "3ec2aee915ba8f9c2cad41344333f398",
    "instance_id": [
      "dd97167b873d4a79b2aad54d4370a3bc"
    ],
    "multi_attributes": {
      "classifications": [],
      "tags": []
    },
    "project_id": "0833a5737480d53b2f25c010dc1a7b88",
    "status": "ACTIVE",
    "super_type_names": [
      "base.Asset",
      "base.GovernanceAsset"
    ],
    "type_display_name": "逻辑实体",
    "type_name": "datamgt.LogicEntity",
    "update_time": "2025-03-10T01:57:43.234+00:00",
    "updated_by": "username",
    "version": 1,
    "workspace_id": [
      "171abda634d44255961998b067bd2c40"
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
