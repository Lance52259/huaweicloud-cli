# ListCbhInstance

获取当前租户下的云堡垒机实例列表。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cbs/instance/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CBH ListCbhInstance/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    云堡垒机实例总数。
  quotaDetail.zh_cn
    string    中文配额描述。
  quotaDetail.en_us
    string    英文配额描述。
  quotaDetail.remaining
    integer    租户剩余配额数量。
  instance.[N].publicip
    string    云堡垒机实例弹性公网IP，返回默认值null
  instance.[N].expTime
    string    云堡垒机实例过期时间。
  instance.[N].startTime
    string    云堡垒机实例开始时间，使用时间戳格式表示。
  instance.[N].endTime
    string    云堡垒机实例结束时间，使用时间戳格式表示。
  instance.[N].releaseTime
    string    云堡垒机释放时间，使用时间戳格式表示。
  instance.[N].name
    string    云堡垒机实例名称。
  instance.[N].instanceId
    string    云堡垒机实例ID，UUID格式。
  instance.[N].privateIp
    string    云堡垒机实例私有ip。
  instance.[N].taskStatus
    string    云堡垒机实例当前的任务状态。
    - powering-on 开启
    - powering-off 关闭
    - rebooting 重启
    - delete_wait 删除
    - frozen 冻结
    - NO_TASK 运行
    - unfrozen 解冻
    - alter 变更
    - updating 升级中
    - configuring-ha 配置HA
  instance.[N].status
    string    云堡垒机实例状态。
    - SHUTOFF 已关闭
    - ACTIVE 运行中
    - DELETING 删除中
    - BUILD 创建中
    - DELETED 已删除
    - ERROR 故障
    - HAWAIT 等待备机创建成功
    - FROZEN 已冻结
    - UPGRADING 升级中
    - UNPAID 待支付
    - RESIZE 规格变更中
    - DILATATION 扩容中
    - HA 配置HA中
  instance.[N].created
    string    云堡垒机实例创建时间，使用UTC时间表示。
  instance.[N].region
    string    云堡垒机实例所在局点。
  instance.[N].zone
    string    云堡垒机实例所在可用区。
  instance.[N].availability_zone_display
    string    云堡垒机实例所在可用区中文名称。
  instance.[N].vpcId
    string    云堡垒机实例所在虚拟私有云的VPC ID。
  instance.[N].subnetId
    string    云堡垒机实例所在子网的ID。
  instance.[N].securityGroupId
    string    云堡垒机实例所属的安全组的ID。
  instance.[N].specification
    string    云堡垒机实例规格。
  instance.[N].update
    string    云堡垒机实例是否可以升级。
    - NEW，可以升级
    - OLD，不能升级
  instance.[N].createinstanceStatus
    string    云堡垒机实例在创建实例过程中的过程状态信息。
    - Waiting for payment，等待支付
    - creating-network，创建网络
    - creating-server，创建服务
    - tranfering-horizontal-network，网络打通
    - adding-policy-route，添加路由策略
    - configing-dns，配置DNS
    - starting-cbs-service，服务运行中
    - setting-init-conf，初始化
    - buying-EIP，购买弹性公网IP
  instance.[N].failReason
    string    云堡垒机实例创建实例失败原因。
  instance.[N].instanceKey
    string    云堡垒机实例key。
  instance.[N].orderId
    string    订单ID。
  instance.[N].periodNum
    string    云堡垒机实例订购周期数。
  instance.[N].resourceId
    string    云堡垒机实例的资源id,UUID格式显示。
  instance.[N].bastion_type
    string    云堡垒机实例堡垒机类型。
    - OEM
  instance.[N].alterPermit
    string    云堡垒机实例是否可以扩容。
    - 1 开启扩容
    - 0 关闭扩容
  instance.[N].publicId
    string    云堡垒机实例绑定公网的弹性IP的ID，UUID格式表示。
  instance.[N].bastionVersion
    string    云堡垒机实例当前版本。
  instance.[N].newBastionVersion
    string    云堡垒机实例可以升级的版本。
  instance.[N].instanceStatus
    string    云堡垒机实例状态。
    - building  创建中
    - deleting  删除中
    - deleted 删除了
    - unpaid  未支付
    - upgrading 升级中
    - resizing  扩容中
    - abnormal  异常
    - error 故障
    - ok  正常
  instance.[N].instanceDescription
    string    云堡垒机实例状态描述。
  instance.[N].slaveZone
    string    备可用分区，默认返回null。
  instance.[N].enterpriseProjectId
    string    云堡垒机实例所属企业项目ID。
  instance.[N].instanceType
    string    云堡垒机实例类型。
    - null  单机默认返回null
    - master  HA时返回主机
    - slave HA时返回备机
  instance.[N].haId
    string    云堡垒机实例主备ID。
    - 单机堡垒机实例默认返回null
    - HA堡垒机实例返回主机HAID
  instance.[N].slaveZoneDisplay
    string    云堡垒机实例备机可用分区名称。
    单机堡垒机实例和备机堡垒机实例返回null，HA堡垒机实例主机返回备机所在可用区名称。
  instance.[N].webPort
    string    云堡垒机实例WEB界面访问的端口号。
  instance.[N].vip
    string    云堡垒机实例浮动ip。返回默认值null
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": [
    {
      "alterPermit": "1",
      "availability_zone_display": "可用区3",
      "bastionVersion": "3.3.41.0",
      "bastion_type": "OEM",
      "created": "2022-12-02 00:04:42.0",
      "createinstanceStatus": "starting-cbs-service",
      "endTime": "1672675199000",
      "enterpriseProjectId": "0",
      "expTime": "14",
      "failReason": "No FailReason Now",
      "haId": null,
      "instanceDescription": "LoadBalance service error!,2022-12-19 17:14:30,{\"d_usage\":\"0.80\",\"m_usage\":\"30.04\",\"c_usage\":\"0.62\",\"session_count\":\"0\"",
      "instanceId": "f7854c8d-9bbc-4970-8b7d-6ed8280f6bfe",
      "instanceKey": "6771",
      "instanceStatus": "error",
      "instanceType": null,
      "name": "CBH-8a80",
      "newBastionVersion": "3.3.40.1",
      "orderId": "CS22120200031TOLA",
      "periodNum": "1,2",
      "privateIp": "192.168.0.67",
      "publicId": "",
      "publicip": "null",
      "region": "cn-north-4",
      "releaseTime": "1675267199000",
      "resourceId": "01903dfb-11fc-4ae4-8bff-bca51d11ad92",
      "securityGroupId": "c5564ac2-bdcf-4e45-b892-92c2ae79ecd9",
      "slaveZone": null,
      "slaveZoneDisplay": null,
      "specification": "cbh.basic.50",
      "startTime": "1669911490000",
      "status": "SHUTOFF",
      "subnetId": "a86217e6-a96d-4803-ae5c-b57da6811249",
      "taskStatus": "NO_TASK",
      "update": "OLD",
      "vip": null,
      "vpcId": "279e8217-4a8a-4d83-8fd9-b8f14d47170b",
      "webPort": "443",
      "zone": "cn-north-4c"
    }
  ],
  "quotaDetail": null,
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
