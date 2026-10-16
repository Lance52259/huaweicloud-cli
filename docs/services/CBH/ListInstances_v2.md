# ListInstances

获取当前租户下的堡垒机实例列表。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/instance/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    integer    query    云堡垒机实例ID。（非必传，需要查询单个实例详情时传入）
  --limit
    optional    string    query    查询返回的记录数量上限，默认值 1000，即一次最多返回 1000 条实例记录。最小值为1，最大值为1000。
  --offset
    optional    string    query    查询的起始偏移量（索引位置），默认值 0，即从第 0 条记录开始查。最小值为0。
```

## 请求示例

```bash
hcloud CBH ListInstances/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    云堡垒机实例总数。
  instance.[N].name
    string    云堡垒机实例名称。
  instance.[N].server_id
    string    云堡垒机服务器id。
  instance.[N].instance_id
    string    云堡垒机实例id。
  instance.[N].alter_permit
    boolean    云堡垒机实例是否可以扩容。
    - true：是
    - false：否
  instance.[N].enterprise_project_id
    string    项目ID。
  instance.[N].period_num
    string    云堡垒机实例订购周期数。
  instance.[N].start_time
    string    云堡垒机实例开始时间，使用时间戳格式表示。
  instance.[N].end_time
    string    云堡垒机实例结束时间，使用时间戳格式表示。
  instance.[N].created_time
    string    云堡垒机实例创建时间，使用UTC时间表示。
  instance.[N].upgrade_time
    integer    云堡垒机实例升级定时时间，使用时间戳格式表示。
  instance.[N].update
    string    云堡垒机实例是否可以升级。
    - OLD：当前已是最新版本
    - NEW：可以升级小版本
    - CROSS_OS：可以跨版本升级
    - ROLLBACK：可以回滚
  instance.[N].bastion_version
    string    云堡垒机实例当前版本。
  instance.[N].az_info.region
    string    云堡垒机实例所在可用区ID。
  instance.[N].az_info.zone
    string    云堡垒机实例所在可用分区ID。(实例为主备模式时作为主机实例所在可用分区)
  instance.[N].az_info.availability_zone_display
    string    云堡垒机实例所在可用分区中文名称。(实例为主备模式时作为主机实例所在可用分区中文名称)
  instance.[N].az_info.slave_zone
    string    云堡垒机备机实例所在可用区。
  instance.[N].az_info.slave_zone_display
    string    云堡垒机备机实例所在可用区中文名称。
  instance.[N].status_info.status
    string    云堡垒机实例状态。
    - SHUTOFF：已关闭
    - ACTIVE：运行中
    - DELETING：删除中
    - BUILD：创建中
    - DELETED：已删除
    - ERROR：故障
    - HAWAIT：等待备机创建成功
    - FROZEN：已冻结
    - UPGRADING：升级中
    - UNPAID：待支付
    - RESIZE：规格变更中
    - DILATATION：扩容中
    - HA：配置HA中
  instance.[N].status_info.task_status
    string    云堡垒机实例当前的任务状态。
    - powering-on：开启
    - powering-off：关闭
    - rebooting：重启
    - delete_wait：删除
    - frozen：冻结
    - NO_TASK：运行
    - unfrozen：解冻
    - alter：变更
    - updating：升级中
    - configuring-ha：配置HA
    - data-migrating：数据迁移中
    - rollback：版本回滚中
    - traffic-switchover：流量切换中
  instance.[N].status_info.create_instance_status
    string    云堡垒机实例在创建实例过程中的状态信息。
    - Waiting for payment：等待支付
    - creating-network：创建网络
    - creating-server：创建服务
    - tranfering-horizontal-network：网络打通
    - adding-policy-route：添加路由策略
    - configing-dns：配置DNS
    - starting-cbs-service：服务运行中
    - setting-init-conf：初始化
    - buying-EIP：购买弹性公网IP
  instance.[N].status_info.instance_status
    string    云堡垒机实例状态。
    - building：创建中
    - deleting：删除中
    - deleted：删除了
    - unpaid：未支付
    - upgrading：升级中
    - resizing：扩容中
    - abnormal：异常
    - error：故障
    - ok：正常
  instance.[N].status_info.instance_description
    string    云堡垒机实例信息描述。
  instance.[N].status_info.fail_reason
    string    云堡垒机实例创建实例失败原因。
  instance.[N].resource_info.specification
    string    云堡垒机实例规格。
  instance.[N].resource_info.order_id
    string    订单id。
  instance.[N].resource_info.resource_id
    string    云堡垒机实例的资源id，UUID格式显示。
  instance.[N].resource_info.data_disk_size
    number    云堡垒机实例数据盘大小，单位TB。
  instance.[N].resource_info.disk_resource_id.[N]
    array<string>    云堡垒机实例数据盘资源ID。
  instance.[N].network.vip
    string    云堡垒机实例浮动ip。(实例为主备模式时返回对应的值)
  instance.[N].network.web_port
    string    云堡垒机实例WEB界面访问的端口号。
  instance.[N].network.public_ip
    string    云堡垒机实例弹性公网IP。
  instance.[N].network.public_id
    string    云堡垒机实例绑定公网的弹性IP的ID，UUID格式表示。
  instance.[N].network.private_ip
    string    云堡垒机实例私有ip。
  instance.[N].network.vpc_id
    string    云堡垒机实例所在虚拟私有云ID。
  instance.[N].network.subnet_id
    string    云堡垒机实例所在子网ID。
  instance.[N].network.security_group_id
    string    云堡垒机实例所属的安全组ID。
  instance.[N].ha_info.ha_id
    string    主备ID。
  instance.[N].ha_info.instance_type
    string    实例类型。
    - master：主
    - slave：备
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": [
    {
      "alter_permit": false,
      "az_info": {
        "availability_zone_display": "可用区1",
        "region": "cn-north-7",
        "slave_zone": "cn-north-7b",
        "slave_zone_display": "可用区2",
        "zone": "cn-north-7a"
      },
      "bastion_version": "3.3.49.0",
      "created_time": "2023-08-17 12:05:02.0",
      "end_time": 1694966399000,
      "enterprise_project_id": "0",
      "ha_info": {
        "ha_id": "332",
        "instance_type": "master"
      },
      "instance_id": "5473",
      "name": "CBH-e2b4",
      "network": {
        "private_ip": "192.168.0.190",
        "public_id": "56220ed7-0f75-4d42-85c4-013d5414c81c",
        "public_ip": "100.xx.xx.1",
        "security_group_id": "02dcf62d-b84d-4a14-aad3-c310f2ceea55",
        "subnet_id": "dd08a6a9-ced7-484b-ace6-1b821854a772",
        "vip": "192.168.0.228",
        "vpc_id": "03211ecf-697e-4306-a7a0-6e939bf948de",
        "web_port": "443"
      },
      "period_num": "1,2",
      "resource_info": {
        "data_disk_size": 200,
        "disk_resource_id": [],
        "order_id": "CS2308171141G8C14",
        "resource_id": "c7a07a7f-e5ee-49cf-8355-aee46c5a4fcf",
        "specification": "cbh.basic.5"
      },
      "server_id": "760aeee4-9916-436a-8854-837a9ae94b2b",
      "start_time": 1692245215000,
      "status_info": {
        "create_instance_status": "NO_TASK",
        "fail_reason": "No FailReason Now",
        "instance_description": ",2023-08-21 15:19:07,{\"d_usage\":\"0.30\",\"m_usage\":\"43.66\",\"c_usage\":\"1.00\",\"session_count\":\"0\"",
        "instance_status": "ok",
        "status": "ACTIVE",
        "task_status": "NO_TASK"
      },
      "update": false
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
