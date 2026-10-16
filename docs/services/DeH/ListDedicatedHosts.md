# ListDedicatedHosts

通过该接口查询专属主机列表。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    专属主机所属AZ。
  --changes-since
    optional    string    query    当专属主机更新了状态时，按日期和时间戳过滤响应。为了便于记录更改，还可能返回最近删除的专属主机。
    
    日期和时间戳的格式为ISO 8601：CCYY-MM-DDThh:mm:ss±hh:mm
    
    如果包含“hh:mm”值，则将时区作为UTC的偏移量返回。例如，“2015-08-27T09:49:58-05:00”。如果您省略时区，则假定为UTC时区。
  --dedicated_host_id
    optional    string    query    专属主机ID。
  --flavor
    optional    string    query    规格ID。
  --host_type
    optional    string    query    专属主机类型。
  --host_type_name
    optional    string    query    专属主机类型的名称。
  --instance_uuid
    optional    string    query    专属主机上的云服务器ID。
  --limit
    optional    integer    query    每个页面上显示的条目数。
  --marker
    optional    string    query    该值是上一页最后一条记录的ID。
    
    如果“marker”取值无效，将会返回“400”错误码。
  --name
    optional    string    query    专属主机名称。
  --released_at
    optional    string    query    专属主机的释放时间。
  --state
    optional    string    query    专属主机状态。
    
    取值范围：“available”、“fault”或“released”。
  --tags
    optional    string    query    专属主机标签。
  --tenant
    optional    string    query    取值范围：租户ID或“all”。
    
    只有管理员可以指定该参数。
```

## 请求示例

1. 执行 `hcloud DeH ListDedicatedHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH ListDedicatedHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes-since": "value",
    "dedicated_host_id": "value",
    "flavor": "value",
    "host_type": "value",
    "host_type_name": "value",
    "instance_uuid": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "released_at": "value",
    "state": "value",
    "tags": "value",
    "tenant": "value"
  }
}
```

```bash
hcloud DeH ListDedicatedHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_hosts.[N].dedicated_host_id
    string    专属主机ID。
  dedicated_hosts.[N].name
    string    专属主机的名称。
    
    长度限制在255个字符以内，并且不能以空格开头或结尾。
  dedicated_hosts.[N].auto_placement
    string    在创建云服务器时（未指定专属主机ID），是否允许云服务器自动分配在一台可用的专属主机上。
  dedicated_hosts.[N].availability_zone
    string    专属主机所属的可用区。
  dedicated_hosts.[N].project_id
    string    专属主机所属的租户ID。
  dedicated_hosts.[N].host_properties.host_type
    string    专属主机类型。
  dedicated_hosts.[N].host_properties.host_type_name
    string    专属主机类型的名称。
  dedicated_hosts.[N].host_properties.vcpus
    integer    专属主机的vCPUs个数。
  dedicated_hosts.[N].host_properties.cores
    integer    专属主机的物理核数。
  dedicated_hosts.[N].host_properties.sockets
    integer    专属主机的物理套接字数量。
  dedicated_hosts.[N].host_properties.memory
    integer    专属主机的物理内存大小。
  dedicated_hosts.[N].host_properties.available_instance_capacities.[N].flavor
    string    支持创建的云服务器规格。
  dedicated_hosts.[N].state
    string    专属主机状态。
  dedicated_hosts.[N].available_vcpus
    integer    专属主机可用的vCPU核数。
  dedicated_hosts.[N].available_memory
    integer    专属主机可用的内存大小。
  dedicated_hosts.[N].allocated_at
    string    专属主机的分配时间。
  dedicated_hosts.[N].released_at
    string    专属主机的释放时间。
  dedicated_hosts.[N].instance_total
    integer    专属主机上的实例总数。
  dedicated_hosts.[N].instance_uuids.[N]
    array<string>    专属主机上的实例UUID。
    
    查询专属主机列表接口不显示此参数。
  dedicated_hosts.[N].tags
    object    专属主机标签。
  dedicated_hosts.[N].sys_tags
    object    专属主机系统标签。
  total
    integer    满足查询条件的专属主机数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dedicated_hosts": [
    {
      "allocated_at": "2019-06-29T07:50:54Z",
      "auto_placement": "on",
      "availability_zone": "az2.dc2",
      "available_memory": 335360,
      "available_vcpus": 71,
      "dedicated_host_id": "5e296a59-7128-403e-a9c6-50bb82f67525",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "s1.xlagre"
          },
          {
            "flavor": "m1.medium"
          },
          {
            "flavor": "m1.small"
          },
          {
            "flavor": "m1.large"
          },
          {
            "flavor": "m1.tiny"
          },
          {
            "flavor": "test"
          },
          {
            "flavor": "m1.xlarge"
          }
        ],
        "cores": 12,
        "host_type": "general",
        "host_type_name": "General computing",
        "memory": 335872,
        "sockets": 2,
        "vcpus": 72
      },
      "instance_total": 1,
      "instance_uuids": [
        "18035957-0009-400a-bd76-2b43b496fe39"
      ],
      "lock": false,
      "metadata": {},
      "name": "test",
      "project_id": "5662d7fb3f2a4e2694d7161163a7ffa8",
      "released_at": "",
      "state": "available",
      "sys_tags": {
        "sys_enterprise_project_id": "0"
      },
      "tags": {}
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
