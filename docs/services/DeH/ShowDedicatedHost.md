# ShowDedicatedHost

查询某一台专属主机的详情。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-hosts/{{dedicated_host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dedicated_host_id
    required    string    path    专属主机ID。
    
    可以从专属主机控制台查询，或者通过调用查询专属主机列表API获取。
```

## 请求示例

```bash
hcloud DeH ShowDedicatedHost --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dedicated_host.dedicated_host_id
    string    专属主机ID。
  dedicated_host.name
    string    专属主机的名称。
    
    长度限制在255个字符以内，并且不能以空格开头或结尾。
  dedicated_host.auto_placement
    string    在创建云服务器时（未指定专属主机ID），是否允许云服务器自动分配在一台可用的专属主机上。
  dedicated_host.availability_zone
    string    专属主机所属的可用区。
  dedicated_host.project_id
    string    专属主机所属的租户ID。
  dedicated_host.host_properties.host_type
    string    专属主机类型。
  dedicated_host.host_properties.host_type_name
    string    专属主机类型的名称。
  dedicated_host.host_properties.vcpus
    integer    专属主机的vCPUs个数。
  dedicated_host.host_properties.cores
    integer    专属主机的物理核数。
  dedicated_host.host_properties.sockets
    integer    专属主机的物理套接字数量。
  dedicated_host.host_properties.memory
    integer    专属主机的物理内存大小。
  dedicated_host.host_properties.available_instance_capacities.[N].flavor
    string    支持创建的云服务器规格。
  dedicated_host.state
    string    专属主机状态。
  dedicated_host.available_vcpus
    integer    专属主机可用的vCPU核数。
  dedicated_host.available_memory
    integer    专属主机可用的内存大小。
  dedicated_host.allocated_at
    string    专属主机的分配时间。
  dedicated_host.released_at
    string    专属主机的释放时间。
  dedicated_host.instance_total
    integer    专属主机上的实例总数。
  dedicated_host.instance_uuids.[N]
    array<string>    专属主机上的实例UUID。
    
    查询专属主机列表接口不显示此参数。
  dedicated_host.tags
    object    专属主机标签。
  dedicated_host.sys_tags
    object    专属主机系统标签。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dedicated_host": {
    "allocated_at": "2019-06-29T07:50:54Z",
    "auto_placement": "on",
    "availability_zone": "az2.dc2",
    "available_memory": 335360,
    "available_vcpus": 71,
    "csd_host": "6B4D83EA-8DBD-064F-863E-80A073AE259F",
    "csg_host": "az2.dc2",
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
