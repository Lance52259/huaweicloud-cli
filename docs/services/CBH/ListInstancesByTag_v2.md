# ListInstancesByTag

使用标签过滤实例。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cbs/instance/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    header    查询记录数（action为count时无此参数）如果action为filter默认为1000，limit最多为1000,不能为负数，最小值为1。
  --offset
    optional    string    header    索引位置，偏移量（action为count时无此参数）从第一条数据偏移offset条数据后开始查询，如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数。
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name,后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符 。不校验字符集范。。
  --not_tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --not_tags_any.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --sys_tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --tags_any.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源。
    
    此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
```

## 请求示例

1. 执行 `hcloud CBH ListInstancesByTag/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH ListInstancesByTag/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH ListInstancesByTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    实例ID。
  resources.[N].resource_detail.name
    string    云堡垒机实例名称。
  resources.[N].resource_detail.server_id
    string    云堡垒机服务器id。
  resources.[N].resource_detail.instance_id
    string    云堡垒机实例id。
  resources.[N].resource_detail.alter_permit
    boolean    云堡垒机实例是否可以扩容。
    - true：是
    - false：否
  resources.[N].resource_detail.enterprise_project_id
    string    项目ID。
  resources.[N].resource_detail.period_num
    string    云堡垒机实例订购周期数。
  resources.[N].resource_detail.start_time
    string    云堡垒机实例开始时间，使用时间戳格式表示。
  resources.[N].resource_detail.end_time
    string    云堡垒机实例结束时间，使用时间戳格式表示。
  resources.[N].resource_detail.created_time
    string    云堡垒机实例创建时间，使用UTC时间表示。
  resources.[N].resource_detail.upgrade_time
    integer    云堡垒机实例升级定时时间，使用时间戳格式表示。
  resources.[N].resource_detail.update
    string    云堡垒机实例是否可以升级。
    - OLD：当前已是最新版本
    - NEW：可以升级小版本
    - CROSS_OS：可以跨版本升级
    - ROLLBACK：可以回滚
  resources.[N].resource_detail.bastion_version
    string    云堡垒机实例当前版本。
  resources.[N].resource_detail.az_info.region
    string    云堡垒机实例所在可用区ID。
  resources.[N].resource_detail.az_info.zone
    string    云堡垒机实例所在可用分区ID。(实例为主备模式时作为主机实例所在可用分区)
  resources.[N].resource_detail.az_info.availability_zone_display
    string    云堡垒机实例所在可用分区中文名称。(实例为主备模式时作为主机实例所在可用分区中文名称)
  resources.[N].resource_detail.az_info.slave_zone
    string    云堡垒机备机实例所在可用区。
  resources.[N].resource_detail.az_info.slave_zone_display
    string    云堡垒机备机实例所在可用区中文名称。
  resources.[N].resource_detail.status_info.status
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
  resources.[N].resource_detail.status_info.task_status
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
  resources.[N].resource_detail.status_info.create_instance_status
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
  resources.[N].resource_detail.status_info.instance_status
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
  resources.[N].resource_detail.status_info.instance_description
    string    云堡垒机实例信息描述。
  resources.[N].resource_detail.status_info.fail_reason
    string    云堡垒机实例创建实例失败原因。
  resources.[N].resource_detail.resource_info.specification
    string    云堡垒机实例规格。
  resources.[N].resource_detail.resource_info.order_id
    string    订单id。
  resources.[N].resource_detail.resource_info.resource_id
    string    云堡垒机实例的资源id，UUID格式显示。
  resources.[N].resource_detail.resource_info.data_disk_size
    number    云堡垒机实例数据盘大小，单位TB。
  resources.[N].resource_detail.resource_info.disk_resource_id.[N]
    array<string>    云堡垒机实例数据盘资源ID。
  resources.[N].resource_detail.network.vip
    string    云堡垒机实例浮动ip。(实例为主备模式时返回对应的值)
  resources.[N].resource_detail.network.web_port
    string    云堡垒机实例WEB界面访问的端口号。
  resources.[N].resource_detail.network.public_ip
    string    云堡垒机实例弹性公网IP。
  resources.[N].resource_detail.network.public_id
    string    云堡垒机实例绑定公网的弹性IP的ID，UUID格式表示。
  resources.[N].resource_detail.network.private_ip
    string    云堡垒机实例私有ip。
  resources.[N].resource_detail.network.vpc_id
    string    云堡垒机实例所在虚拟私有云ID。
  resources.[N].resource_detail.network.subnet_id
    string    云堡垒机实例所在子网ID。
  resources.[N].resource_detail.network.security_group_id
    string    云堡垒机实例所属的安全组ID。
  resources.[N].resource_detail.ha_info.ha_id
    string    主备ID。
  resources.[N].resource_detail.ha_info.instance_type
    string    实例类型。
    - master：主
    - slave：备
  resources.[N].tags.[N].key
    string    键。最大长度128个字符。
  resources.[N].tags.[N].value
    string    值。每个值最大长度255个字符。
  resources.[N].sys_tags.[N].key
    string    键。最大长度128个字符。
  resources.[N].sys_tags.[N].value
    string    值。每个值最大长度255个字符。
  resources.[N].resource_name
    string    资源名称。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "5aa119a8-xxxx-45a7-xxxx-88e12788xxxx"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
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
