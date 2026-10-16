# ShowDataServiceInstance

查询集群详情信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --instance_id
    required    string    path    集群ID。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowDataServiceInstance --cli-profile=profileName --project_id=value --workspace=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    集群ID。
  name
    string    集群名称。
  description
    string    集群描述信息。
  external_address
    string    公网IP地址。
  intranet_address
    string    内网IPv4地址。
  intranet_address_ipv6
    string    内网IPv6地址。
  public_zone_id
    string    公网域名ID。
  public_zone_name
    string    公网域名名称。
  private_zone_id
    string    内网域名ID。
  private_zone_name
    string    内网域名名称。
  enterprise_project_id
    string    企业项目ID。
  create_time
    integer    创建时间。
  create_user
    string    创建人。
  current_namespace_publish_api_num
    integer    当前工作空间已发布的API数量。
  all_namespace_publish_api_num
    integer    所有工作空间已发布的API数量。
  api_publishable_num
    integer    集群API总配额。
  deletable
    boolean    集群是否可以删除。
  charge_status
    string    集群计费状态，NO_CHARGE：未计费、CHARGED：已计费，GRACE：宽限期、RETENTION：保留期。
  order_id
    string    订单ID。
  order_type
    string    订单类型，PERIOD：包周期、ON_DEMAND：按需。
  period_type
    string    集群订购周期类型。
  instance_status
    string    集群状态。
  node_num
    integer    节点数量。
  flavor.id
    string    规格ID。
  flavor.name
    string    规格名称。
  flavor.disk
    integer    磁盘大小。
  flavor.cpu
    integer    CPU大小。
  flavor.mem
    integer    内存大小。
  gateway_version
    string    集群版本号。
  availability_zone
    string    集群所在可用区编码。
  availability_zone_name
    string    集群所在可用区名称。
  vpc_id
    string    集群所在虚拟私有云ID。
  subnet_id
    string    集群所在子网ID。
  security_group_id
    string    集群所在安全组ID。
  nodes.[N].id
    string    节点ID。
  nodes.[N].name
    string    节点名称。
  nodes.[N].private_ip
    string    节点IP地址。
  nodes.[N].status
    string    节点状态。
  nodes.[N].create_user
    string    节点创建人。
  nodes.[N].create_time
    string    节点创建时间。
  nodes.[N].gateway_version
    string    节点版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_namespace_publish_api_num": null,
  "api_publishable_num": null,
  "availability_zone": "cn-north-7c",
  "availability_zone_name": "可用区3",
  "charge_status": "CHARGED",
  "create_time": 1708400912000,
  "create_user": "ei_dayu_y00321344_01",
  "current_namespace_publish_api_num": null,
  "deletable": true,
  "description": "",
  "enterprise_project_id": "0",
  "expire_time": null,
  "external_address": "100.85.122.140",
  "flavor": {
    "cpu": 8,
    "disk": 120,
    "id": "95d4e992-6e3c-11ea-8e90-fa163e35",
    "mem": 16,
    "name": "测试专用小规格(X86)"
  },
  "gateway_version": "3.0.5",
  "id": "c830776ec23fdffe237a44845f871180",
  "instance_status": "RUNNING",
  "intranet_address": "192.168.0.157",
  "intranet_address_ipv6": "2407:c080:11f0:535:8b8f:1825:a0d8:669",
  "name": "dlm_HCS_20240205",
  "node_num": 1,
  "nodes": [
    {
      "action_progress": null,
      "create_time": "2024-02-20T03:59:25Z",
      "create_user": "ei_dayu_y00321344_01",
      "gateway_version": "3.0.5",
      "id": "49fdf486-af68-4967-8d96-2aca93dc2dbb",
      "name": "dlm_HCS_20240205-dayu_dlm-instance-1-1",
      "private_ip": "192.168.0.130",
      "status": "RUNNING"
    }
  ],
  "order_id": null,
  "order_type": "ON_DEMAND",
  "period_type": "ABSOLUTE",
  "private_zone_id": null,
  "private_zone_name": null,
  "public_zone_id": null,
  "public_zone_name": null,
  "security_group_id": "e7527b7f-03d2-49b8-9e78-f4fc3886e792",
  "subnet_id": "43de865d-e4ce-48c3-8c92-f4972026f4c4",
  "subscribtion_id": null,
  "vpc_id": "791a1ee9-aacf-477a-b00e-dfb18aa364eb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
