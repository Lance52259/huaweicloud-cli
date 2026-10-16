# ListHosts

该接口用于查询输入集群的主机列表详情。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --currentPage
    optional    string    query    当前查询页码。默认值为1。
  --pageSize
    optional    string    query    分页查询每页返回的最大集群数量。
    取值范围：[1～2147483646]
    默认值为10。
```

## 请求示例

```bash
hcloud MRS ListHosts/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hosts.[N].id
    string    虚拟机ID
  hosts.[N].name
    string    虚拟机名称
  hosts.[N].ip
    string    虚拟机IP地址
  hosts.[N].availability_zone_id
    string    可用区域
  hosts.[N].tags.[N].key
    string    键。标签的key值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  hosts.[N].tags.[N].value
    string    值。标签的value值不能包含“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  hosts.[N].status
    string    虚拟机当前状态
  hosts.[N].resource_id
    string    节点资源ID
  hosts.[N].flavor
    string    虚拟机规格ID
  hosts.[N].type
    string    虚拟机类型，当前支持MasterNode，CoreNode，TaskNode
  hosts.[N].mem
    string    内存
  hosts.[N].cpu
    string    CPU核数
  hosts.[N].root_volume_size
    string    操作系统盘容量
  hosts.[N].data_volume_type
    string    数据盘类型
  hosts.[N].data_volume_size
    integer    数据盘容量
  hosts.[N].data_volume_count
    integer    数据盘个数
  hosts.[N].node_group_name
    string    节点组名称
  total
    integer    主机列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hosts": [
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "063d1d47-ae91-4a48-840c-b3cfe4efbcf0",
      "ip": "192.168.0.169",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_IQhiC",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "16",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.4xlarge.linux.mrs",
      "id": "dc5c6208-faa2-4727-a65a-2b1ce235d350",
      "ip": "192.168.0.156",
      "mem": "32768",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_master1_ASzkl",
      "node_group_name": "master_node_default_group",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Master"
    },
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "c0ce793d-848b-448a-835b-ea0cac534b09",
      "ip": "192.168.0.243",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_ANnRN",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "95c23e43-ef6e-4732-b6ed-a5f1c7779fae",
      "ip": "192.168.0.126",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_uRRiA",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "16",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.4xlarge.linux.mrs",
      "id": "63bdbf75-1133-4a94-8c27-1fa12c8b9e70",
      "ip": "192.168.0.22",
      "mem": "32768",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_master2_StqFu",
      "node_group_name": "master_node_default_group",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Master"
    }
  ],
  "total": "5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
