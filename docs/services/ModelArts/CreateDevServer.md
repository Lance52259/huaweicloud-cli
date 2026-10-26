# CreateDevServer

创建Lite Server接口用于创建LiteServer弹性云服务器、裸金属服务器及超节点服务器。该接口适用于以下场景：用户需要根据业务需求快速部署和配置不同类型的服务器资源。使用该接口的前提条件是用户已登录且具有创建Lite Server的权限，并且需要提供服务器类型、规格、网络配置等必要参数。创建操作完成后，系统将返回新创建的Lite Server实例信息，包括实例ID、状态等。若用户无权限、参数配置错误或资源不足，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    body    **参数解释**：服务器镜像ID。
    **约束限制**：不涉及。
    **取值范围**：长度为36个字符，符合UUID格式。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：服务器名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1至64个字符，只能包含字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --network.security_group_id
    required    string    body    **参数解释**：服务器所在的安全组ID。表示服务器所属的安全组ID。
    **约束限制**：不涉及。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --network.subnet_id
    required    string    body    **参数解释**：服务器所在子网ID。表示服务器所属的子网ID。
    **约束限制**：不涉及。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --network.vpc_id
    required    string    body    **参数解释**：服务器所在虚拟私有云ID。表示服务器所属的虚拟私有云ID。
    **约束限制**：不涉及。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --admin_pass
    optional    string    body    **参数解释**：用于登录服务器的密码。admin_pass和key_pair_name必须二选一。密码规则：
    - 长度为8至26个字符
    - 至少包含大写字母、小写字母、数字及特殊符号(!@%-_=+[{}]:,./?)中的3种
    - 不能与用户名或倒序的用户名相同
    - 不能包含root或administrator及其逆序
    **约束限制**：admin_pass和key_pair_name不能同时存在。
    **取值范围**：长度为8至26个字符，满足上述密码规则。
    **默认取值**：不涉及。
  --arch
    optional    string    body    **参数解释**：服务器规格架构类型。
    **约束限制**：不涉及。
    **取值范围**：
    - X86：CPU架构为X86
    - ARM：CPU架构为ARM
    **默认取值**：不涉及。
  --availability_zone
    optional    string    body    **参数解释**：服务器所在的可用区。
    **约束限制**：不涉及。
    **取值范围**：长度为1至256个字符，只能包含字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --charging_info.charging_mode
    optional    string    body    **参数解释**：付费类型。表示服务器的计费模式。
    **约束限制**：不涉及。
    **取值范围**：
    - COMMON：同时支持包周期和按需
    - POST_PAID：后付费
    - PRE_PAID：预付费
    **默认取值**：不涉及。
  --charging_info.is_auto_pay
    optional    boolean    body    **参数解释**：是否自动支付。表示是否开启自动支付功能。
    **约束限制**：不涉及。
    **取值范围**：
    - true：自动支付
    - false：不自动支付
    **默认取值**：不涉及。
  --charging_info.is_auto_renew
    optional    boolean    body    **参数解释**：是否自动续订。表示是否开启自动续订功能。
    **约束限制**：不涉及。
    **取值范围**：
    - true：自动续订
    - false：不自动续订
    **默认取值**：不涉及。
  --charging_info.period_num
    optional    integer    body    **参数解释**：订购周期数量。表示订购周期的数量。
    **约束限制**：不涉及。
    **取值范围**：1 - 11
    **默认取值**：不涉及。
  --charging_info.period_type
    optional    string    body    **参数解释**：订购周期类型。表示订购周期的时间单位。
    **约束限制**：不涉及。
    **取值范围**：
    - ABSOLUTE
    - DAY：天
    - HOUR：小时
    - MONTH：月
    - WEEK：周
    - YEAR：年
    **默认取值**：不涉及。
  --count
    optional    integer    body    **参数解释**：单次购买的服务器数量。
    **约束限制**：不支持超节点。
    **取值范围**：1至10。
    **默认取值**：不涉及。
  --data_volume.count
    optional    integer    body    **参数解释**：数据盘个数。表示为实例分配的数据盘数量。
    **约束限制**：不涉及。
    **取值范围**：1 - 8
    **默认取值**：不涉及。
  --data_volume.size
    optional    integer    body    **参数解释**：数据盘大小。表示分配给数据盘的存储空间大小。
    **约束限制**：不涉及。
    **取值范围**：100 - 32768 GB
    **默认取值**：不涉及。
  --data_volume.type
    optional    string    body    **参数解释**：系统盘类型。表示数据盘的存储类型。
    **约束限制**：不涉及。
    **取值范围**：
    - ESSD：极速型SSD云硬盘
    - GPSSD：通用型SSD云硬盘
    - SAS：高IO云硬盘
    - SATA：普通IO云硬盘
    - SSD：超高IO云硬盘
    **默认取值**：不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：企业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1至36个字符，只能包含字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --flavor
    optional    string    body    **参数解释**：服务器规格名称。
    **约束限制**：flavor和resource_flavor二选一。
    **取值范围**：长度为1至128个字符。
    **默认取值**：不涉及。
  --hps_cluster_id
    optional    string    body    **参数解释**：超节点集群网络信息。仅在创建超节点时需要该参数。
    **约束限制**：仅用于创建HPS类型的服务器。
    **取值范围**：长度为36个字符，符合UUID格式。
    **默认取值**：不涉及。
  --key_pair_name
    optional    string    body    **参数解释**：服务器登录密钥对名称。admin_pass和key_pair_name必须二选一。注意超节点仅支持使用密钥对创建。
    **约束限制**：admin_pass和key_pair_name不能同时存在。
    **取值范围**：长度为1至64个字符，只能包含字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --network.allowed_address_pairs.[N].ip_address
    optional    string    body    **参数解释：**
    IP地址。
    **约束限制：**
    - 不支持0.0.0.0/0。
    - 如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --network.allowed_address_pairs.[N].mac_address
    optional    string    body    **参数解释：**
    MAC地址。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --network.hyper_cluster.hyper_cluster_subnet_id
    optional    string    body    参数解释：HyperCluster的子网id。
    约束限制：不涉及。
    取值范围：不涉及。
    默认取值：不涉及。
  --network.hyper_cluster.id
    optional    string    body    参数解释：HyperCluster的id。
    约束限制：不涉及。
    取值范围：不涉及。
    默认取值：不涉及。
  --network.hyper_group.id
    optional    string    body    **参数解释**：超节点组id，对于A5超节点为必填字段。
    **约束限制**：不涉及。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --network.ipv6_enable
    optional    boolean    body    **参数解释**：创建服务器是否启用IPv6。表示在创建服务器时是否启用IPv6支持。
    **约束限制**：不涉及。
    **取值范围**：
    - true：启用IPv6
    - false：不启用IPv6
    **默认取值**：不涉及。
  --network.roce_id
    optional    string    body    **参数解释**：服务器RoCE网络ID。表示服务器的RoCE网络ID。
    **约束限制**：不涉及。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --resource_flavor
    optional    string    body    **参数解释**：服务器资源规格名称。
    **约束限制**：flavor和resource_flavor二选一。
    **取值范围**：长度为1至256个字符，只能包含字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --root_volume.size
    optional    integer    body    **参数解释**：系统盘大小。表示分配给系统盘的存储空间大小。
    **约束限制**：不涉及。
    **取值范围**：100 - 1024 GB
    **默认取值**：不涉及。
  --root_volume.type
    optional    string    body    **参数解释**：系统盘类型。表示系统盘的存储类型。
    **约束限制**：不涉及。
    **取值范围**：
    - ESSD：极速型SSD云硬盘
    - GPSSD：通用型SSD云硬盘
    - SAS：高IO云硬盘
    - SATA：普通IO云硬盘
    - SSD：超高IO云硬盘
    **默认取值**：不涉及。
  --server_type
    optional    string    body    **参数解释**：服务器类型。
    **约束限制**：不涉及。
    **取值范围**：
    - BMS：裸金属服务
    - ECS：弹性云服务
    - HPS：超节点服务
    **默认取值**：不涉及。
  --user_data
    optional    string    body    **参数解释**：
    创建云服务器过程中待注入实例自定义数据。支持注入文本、文本文件。
    示例：
    base64编码前：
    * Linux服务器：
    ```bash
    #!/bin/bash
    echo user_test > /home/user.txt
    ```
    base64编码后：
    * Linux服务器：
    ```bash
    IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA==
    ```
    了解更多实例自定义数据注入请参考[[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)](tag:hc)[[用户数据注入](https://support.huaweicloud.com/intl/zh-cn/usermanual-ecs/zh-cn_topic_0032380449.html)](tag:hk)[ECS服务“通过实例自定义数据配置ECS实例”章节](tag:fcs,hcso)。
    用户需明确user_data的使用效果，可能产生的影响和风险由用户自行承担。
    **约束限制**：
    - user_data的值为base64编码之后的内容。
    - 注入内容（编码之前的内容）最大长度为32K。
    
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateDevServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateDevServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "admin_pass": "value",
    "arch": "value",
    "availability_zone": "value",
    "charging_info": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "count": 1,
    "data_volume": {
      "count": 1,
      "size": 1,
      "type": "value"
    },
    "enterprise_project_id": "value",
    "flavor": "value",
    "hps_cluster_id": "value",
    "image_id": "value",
    "key_pair_name": "value",
    "name": "value",
    "network": {
      "allowed_address_pairs": [
        {
          "ip_address": "value",
          "mac_address": "value"
        }
      ],
      "hyper_cluster": {
        "hyper_cluster_subnet_id": "value",
        "id": "value"
      },
      "hyper_group": {
        "id": "value"
      },
      "ipv6_enable": true,
      "roce_id": "value",
      "security_group_id": "value",
      "subnet_id": "value",
      "vpc_id": "value"
    },
    "resource_flavor": "value",
    "root_volume": {
      "size": 1,
      "type": "value"
    },
    "server_type": "value",
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateDevServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    integer    **参数解释**：创建时间。
    **取值范围**：不涉及。
  update_at
    integer    **参数解释**：更新时间。
    **取值范围**：不涉及。
  charging_mode
    string    **参数解释**：计费模式。
    **取值范围**：
    - [COMMON：同时支持包周期和按需](tag:hws,hws_hk)
    - POST_PAID：按需模式
    - [PRE_PAID：包周期](tag:hws,hws_hk)
  cloud_server.id
    string    **参数解释**：服务器资源id，或超节点子节点id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  cloud_server.type
    string    **参数解释**：Lite Server服务器类型。
    **取值范围**：
    - BMS：裸金属服务器
    - ECS：弹性云服务器
    - HPS：超节点服务器
  cloud_server.hps_id
    string    **参数解释**：服务器所属的超节点资源id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  cloud_server.hps_ecs_id
    string    **参数解释**：超节点子节点对应服务器资源id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  endpoints_response.[N].dev_service
    string    **参数解释**：支持的服务。
    **取值范围**：
    - NOTEBOOK：可以通过https协议访问Notebook
    - SSH：可以通过SSH协议远程连接Notebook
  endpoints_response.[N].extensions.{*}
    string    **参数解释**：通过应用专属URL直接打开应用进入远程开发模式。包含应用的各种扩展配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  endpoints_response.[N].ssh_keys.[N]
    array<string>    **参数解释**：SSH密钥对名称列表。允许设置多个密钥对实现同时对SSH实例的访问。
    **约束限制**：不涉及。
    **取值范围**：0 - 1024个密钥对
    **默认取值**：不涉及。
  flavor
    string    **参数解释**：实例规格名称。
    **取值范围**：^.{1,128}$。
  id
    string    **参数解释**：实例ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  key_pair_name
    string    **参数解释**：密钥对名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  name
    string    **参数解释**：实例名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  order_id
    string    **参数解释**：订单ID。
    **取值范围**：^[a-zA-Z0-9]{1,64}$。
  status
    string    **参数解释**：实例状态。表示实例的当前运行状态，用于监控实例的生命周期和健康状况。
    **取值范围**：
    - CREATE_FAILED: 创建失败
    - CREATING: 创建中
    - DELETED: 已删除
    - DELETE_FAILED: 删除失败
    - DELETING: 删除中
    - ERROR: 错误
    - RUNNING: 运行中
    - STARTING: 启动中
    - START_FAILED: 启动失败
    - STOPPED: 已停止
    - STOPPING: 停止中
    - STOP_FAILED: 停止失败
    - REBOOTING: 重启中
    - REBOOT_FAILED: 重启失败
    - CHANGINGOS: 切换操作系统中
    - CHANGINGOS_FAILED: 切换操作系统失败
    - REINSTALLINGOS: 重装操作系统中
    - REINSTALLINGOS_FAILED: 重装操作系统失败
  vpc_id
    string    **参数解释**：实例所在虚拟私有云ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  endpoints.[N].dev_service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  endpoints.[N].service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  endpoints.[N].uri
    string    **参数解释**：实例私有IP地址。
    **取值范围**：不涉及。
  endpoints.[N].key_pair_names.[N]
    array<string>    **参数解释**：SSH密钥对名称列表，允许设置多个密钥对实现同时对SSH实例的访问。
    **取值范围**：不涉及。
  volumes.[N].size
    integer    **参数解释**：EVS盘大小。表示分配给系统盘的存储空间大小。
    **约束限制**：不涉及。
    **取值范围**：100 - 1024 GB
    **默认取值**：不涉及。
  volumes.[N].type
    string    **参数解释**：存储类型。表示系统盘或数据盘。
    **约束限制**：不涉及。
    **取值范围**：
    - ROOT：系统盘
    - DATA：数据盘
    
    **默认取值**：不涉及。
  volumes.[N].evs_type
    string    **参数解释**：EVS盘类型。表示EVS盘的存储类型。
    **约束限制**：不涉及。
    **取值范围**：
    - ESSD：极速型SSD云硬盘
    - GPSSD：通用型SSD云硬盘
    - SAS：高IO云硬盘
    - SATA：普通IO云硬盘
    - SSD：超高IO云硬盘
    
    **默认取值**：不涉及。
  volumes.[N].evs_id
    string    **参数解释**：EVS盘的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  image.arch
    string    **参数解释**：服务器镜像架构类型。
    **取值范围**：
    - ARM
    - X86
  image.image_id
    string    **参数解释**：服务器镜像ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  image.name
    string    **参数解释**：服务器镜像名称。表示服务器镜像的名称。
    **约束限制**：不涉及。
    **取值范围**：1 - 256字符
    **默认取值**：不涉及。
  image.server_type
    string    **参数解释**：服务器类型。
    **取值范围**：
    - BMS：裸金属服务器
    - ECS：弹性云服务器
    - HPS：超节点服务器
  image.status
    string    **参数解释**：服务器镜像状态。
    **取值范围**：
    - ACTIVE
    - INACTIVE
  category
    string    **参数解释**：服务器归属类型。
    **取值范围**：
    - [HPS：超节点服务器](tag:hws,hws_hk)
    - [SPOD：整柜服务器](tag:hws,hws_hk)
    - [SERVER：单台服务器](tag:hws,hws_hk)
  server_hps.id
    string    **参数解释**：Lite Server超节点实例id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  server_hps.name
    string    **参数解释**：Lite Server超节点名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  subnet_id
    string    **参数解释**：实例所在子网的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charging_mode": "PRE_PAID",
  "cloud_server": {
    "type": "ECS"
  },
  "create_at": 1699348284990,
  "flavor": "Si2.large.4",
  "id": "62383738-e52a-450a-9f84-f9e705402be8",
  "image": {
    "arch": "X86",
    "image_id": "c90fb553-2cdb-4b81-b56a-ef68812c6cf7",
    "name": "Ubuntu18.04_x86_64_CPU",
    "server_type": "ECS"
  },
  "name": "EI-evs-1107",
  "status": "CREATING",
  "update_at": 1699348285077
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
