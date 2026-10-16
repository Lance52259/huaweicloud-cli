# ListProtectedInstances

查询当前租户下的所有保护实例列表。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/protected-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    保护实例所在的保护组的当前生产站点可用区。
  --limit
    optional    integer    query    每次请求返回结果个数限制，取值范围为[0,1000]的正整数，默认值为1000。
  --name
    optional    string    query    保护实例的名称。支持模糊查询。
  --offset
    optional    integer    query    每次请求开始的下标，即偏移量，默认值为0。offset必须为数字，不能为负数。
  --protected_instance_ids
    optional    string    query    保护实例的ID列表，格式为protected_instance_ids=['protected_instance_id1','protected_instance_id2',...,'protected_instance_idx']，请使用URL编码进行转换。返回“protected_instance_ids”中有效protected_instance_id的所有保护实例列表，无效的protected_instance_id会被忽略。支持查询最多30个protected_instance_id对应的所有保护实例列表。如果“server_group_id”或者“server_group_ids”查询参数存在时，“protected_instance_ids”会被忽略。
  --query_type
    optional    string    query    查询场景类型。status_abnormal：表示查询异常状态的保护实例列表。general或空时：该参数不生效。
  --server_group_id
    optional    string    query    保护组的ID，表示查询该保护组下的所有保护实例列表。
  --server_group_ids
    optional    string    query    保护组的ID列表，格式为server_group_ids=['server_group_id1','server_group_id2',...,'server_group_idx']，请使用URL编码进行转换。返回“server_group_ids”中有效server_group_id的所有保护实例列表，无效的server_group_id会被忽略。支持查询最多30个server_group_id对应的所有保护实例列表。如果“server_group_id”和“server_group_ids”查询参数同时存在，“server_group_id”会被忽略。
  --status
    optional    string    query    保护实例状态。
```

## 请求示例

1. 执行 `hcloud SDRS ListProtectedInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListProtectedInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "protected_instance_ids": "value",
    "query_type": "value",
    "server_group_id": "value",
    "server_group_ids": "value",
    "status": "value"
  }
}
```

```bash
hcloud SDRS ListProtectedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protected_instances.[N].id
    string    保护实例的ID。
  protected_instances.[N].name
    string    保护实例的名称。
  protected_instances.[N].description
    string    保护实例的描述。
  protected_instances.[N].status
    string    保护实例的状态。
  protected_instances.[N].source_server
    string    生产站点云服务器ID。
  protected_instances.[N].target_server
    string    容灾站点云服务器ID。
  protected_instances.[N].server_group_id
    string    保护组的ID。
  protected_instances.[N].created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  protected_instances.[N].updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  protected_instances.[N].metadata.__system__frozen
    string    保护实例元数据中资源冻结的字段。
    true：表示资源被冻结。
    空：表示资源没有被冻结。
  protected_instances.[N].attachment.[N].replication
    string    复制对ID。
  protected_instances.[N].attachment.[N].device
    string    挂载点。
  protected_instances.[N].tags.[N].key
    string    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  protected_instances.[N].tags.[N].value
    string    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  protected_instances.[N].progress
    integer    保护实例的同步进度。单位：百分比（%）。
  protected_instances.[N].priority_station
    string    标识保护实例所在保护组的当前生产站点可用区。source：表示当前生产站点可用区为保护组source_availability_zone的值。target：表示当前生产站点可用区为保护组的target_availability_zone的值。
  count
    integer    列表中包含的保护实例个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "protected_instances": [
    {
      "attachment": [
        {
          "device": "/dev/vdb",
          "replication": "08d6b5a0-9a12-4263-a468-30d71d10498c"
        },
        {
          "device": "/dev/vda",
          "replication": "4c332757-dc77-458d-9883-03d701cde2f2"
        }
      ],
      "created_at": "2018-11-06 11:09:25.861",
      "description": "protected_instance_xff",
      "id": "67a2cc7e-fb87-41a8-ba28-9c032abcaee1",
      "metadata": {},
      "name": "protected_instance_xff",
      "priority_station": "source",
      "progress": 0,
      "server_group_id": "21d65fa4-430e-4761-b9ad-4e27364f874c",
      "source_server": "d1e8e8a7-ae6f-4f40-bead-20093976961e",
      "status": "available",
      "tags": [
        {
          "key": "aaaaaaa",
          "value": "01234567889"
        },
        {
          "key": "ffffff",
          "value": "dddd"
        }
      ],
      "target_server": "9bad52b9-ca5a-4274-ba9e-3c8ca9843fa1",
      "updated_at": "2018-11-06 11:12:11.716"
    },
    {
      "attachment": [
        {
          "device": "/dev/vda",
          "replication": "6568f7c4-0510-4f39-929d-8ffccbd4fd47"
        }
      ],
      "created_at": "2018-11-06 09:27:52.258",
      "description": "1111",
      "id": "50f5091e-9e9e-473c-a932-2a2cbcbeb1ff",
      "metadata": {},
      "name": "ecs_sdrs_test",
      "priority_station": "target",
      "progress": 100,
      "server_group_id": "943c7d15-0371-4b89-b1a6-db1ef35c9263",
      "source_server": "5fb92d6c-b0cb-46c9-824b-b90ec5500ae6",
      "status": "protected",
      "tags": [
        {
          "key": "aaaaaaa",
          "value": "01234567889"
        },
        {
          "key": "ffffff",
          "value": "dddd"
        }
      ],
      "target_server": "c6c0ff54-fa1f-43ef-9ccc-1774e40c8745",
      "updated_at": "2018-11-06 09:44:59.853"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
