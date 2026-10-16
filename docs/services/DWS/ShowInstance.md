# ShowInstance

查询单个实例信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration_status
    string    **参数解释**：
    配置状态。
    **取值范围**：
    - In-Sync：应用完成。
    - Applying：应用中。
    - Pending-Reboot：待重启生效。
    - Sync-Failure：修改失败。
  params_group_id
    string    **参数解释**：
    参数组ID。
    **取值范围**：
    不涉及。
  type
    string    **参数解释**：
    类型。
    **取值范围**：
    - dws-cn：cn节点。
    - dws：dn节点。
    - cms：cms节点。
    - gtm：gtm节点。
    - vw：vw节点。
  subnet_id
    string    **参数解释**：
    子网ID。
    **取值范围**：
    不涉及。
  role
    string    **参数解释**：
    角色。
    **取值范围**：
    不涉及。
  internal_subnet_id
    string    **参数解释**：
    内部子网ID。
    **取值范围**：
    不涉及。
  group
    string    **参数解释**：
    分组信息。
    **取值范围**：
    不涉及。
  secure_group
    string    **参数解释**：
    安全组。
    **取值范围**：
    不涉及。
  vpc
    string    **参数解释**：
    VPC ID。
    **取值范围**：
    不涉及。
  azcode
    string    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  region
    string    **参数解释**：
    局点编码。
    **取值范围**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  created
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  updated
    string    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    状态。
    **取值范围**：
    - BUILD：创建中
    - ACTIVE：可用
    - FAILED：不可用
    - DELETED：已删除
    - REBOOTING：重启中
    - ERROR：创建失败
    - SHUTDOWN：关机
  name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  links.[N].rel
    string    **参数解释**：
    关联信息。
    **取值范围**：
    不涉及。
  links.[N].href
    string    **参数解释**：
    链接信息。
    **取值范围**：
    不涉及。
  id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  flavor.id
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  flavor.links.[N].rel
    string    **参数解释**：
    关联信息。
    **取值范围**：
    不涉及。
  flavor.links.[N].href
    string    **参数解释**：
    链接信息。
    **取值范围**：
    不涉及。
  volume.type
    string    **参数解释**：
    磁盘类型。
    **取值范围**：
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - ESSD：极速型SSD
    - GPSSD：通用型SSD
  volume.used
    number    **参数解释**：
    已使用空间。
    **取值范围**：
    不涉及。
  volume.size
    integer    **参数解释**：
    总大小。
    **取值范围**：
    不涉及。
  datastore.type
    string    **参数解释**：
    数据库类型。
    **取值范围**：
    - dws：云数仓
    - hybrid：实时数仓
  datastore.version
    string    **参数解释**：
    版本。
    **取值范围**：
    不涉及。
  fault.message
    string    **参数解释**：
    信息。
    **取值范围**：
    不涉及。
  fault.created
    string    **参数解释**：
    创建者。
    **取值范围**：
    不涉及。
  fault.details
    string    **参数解释**：
    详细内容。
    **取值范围**：
    不涉及。
  configuration.id
    string    **参数解释**：
    参数组ID。
    **取值范围**：
    不涉及。
  configuration.name
    string    **参数解释**：
    参数组名称。
    **取值范围**：
    不涉及。
  configuration.links.[N].rel
    string    **参数解释**：
    关联信息。
    **取值范围**：
    不涉及。
  configuration.links.[N].href
    string    **参数解释**：
    链接信息。
    **取值范围**：
    不涉及。
  locality
    string    **参数解释**：
    废弃字段，无实际含义。
    **取值范围**：
    不涉及。
  replicas.[N].id
    string    **参数解释**：
    ID。
    **取值范围**：
    不涉及。
  replicas.[N].name
    string    **参数解释**：
    名称。
    **取值范围**：
    不涉及。
  replicas.[N].links.[N].rel
    string    **参数解释**：
    关联信息。
    **取值范围**：
    不涉及。
  replicas.[N].links.[N].href
    string    **参数解释**：
    链接信息。
    **取值范围**：
    不涉及。
  db_user
    string    **参数解释**：
    数据库用户。
    **取值范围**：
    不涉及。
  storage_engine
    string    **参数解释**：
    存储引擎。
    **取值范围**：
    不涉及。
  pay_model
    integer    **参数解释**：
    付款方式。
    **取值范围**：
    不涉及。
  public_ip
    string    **参数解释**：
    公网IP。
    **取值范围**：
    不涉及。
  traffic_ip
    string    **参数解释**：
    流量IP。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "azcode": "cn-north-7c",
  "cluster_id": "bcdfb00c-a5e3-4896-83c7-3c397ed99f28",
  "configuration": {
    "id": "1fd0a140-c487-4b95-bf9a-243fe3d7468a",
    "links": [
      {
        "href": "",
        "rel": "self"
      },
      {
        "href": "",
        "rel": "bookmark"
      }
    ],
    "name": null
  },
  "configuration_status": "In-Sync",
  "created": "2025-05-11T10:07:06",
  "datastore": {
    "type": "dws",
    "version": "9.1.0.215"
  },
  "db_user": "dbadmin",
  "fault": null,
  "flavor": {
    "id": "3228254e-81c6-4975-bb45-5d8365ab5f25",
    "links": [
      {
        "href": "",
        "rel": "self"
      },
      {
        "href": "",
        "rel": "bookmark"
      }
    ]
  },
  "group": "cn-1",
  "id": "a83ed6f4-8062-427f-81bc-1dd0546acb43",
  "internal_subnet_id": "b37dceca-dec6-4128-8d57-abd0b6ce0cbe",
  "links": [
    {
      "href": "",
      "rel": "self"
    },
    {
      "href": "",
      "rel": "bookmark"
    }
  ],
  "locality": null,
  "name": "dws-apie-dws-cn-cn-1-1",
  "params_group_id": "1fd0a140-c487-4b95-bf9a-243fe3d7468a",
  "pay_model": 0,
  "public_ip": null,
  "region": "cn-north-7",
  "replicas": null,
  "role": "Standalone",
  "secure_group": "cd15fdcd-c7d5-4660-bb78-30e701e80775",
  "status": "ACTIVE",
  "storage_engine": null,
  "subnet_id": "b530bb2b-724b-477e-bd55-b4428ae91fdf",
  "traffic_ip": "192.200.132.176",
  "type": "dws-cn",
  "updated": "2025-05-11T10:07:06",
  "volume": null,
  "vpc": "28e65e71-0b08-4f04-a05f-1603f869cd1f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
