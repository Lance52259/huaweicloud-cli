# ScaleUpHyperinstance

扩容Lite Server超节点接口用于增加Lite Server超节点的资源容量。该接口适用于以下场景：当用户需要提升Lite Server超节点的性能，以支持更多的负载或更大的数据处理需求时，可以通过此接口进行扩容。使用该接口的前提条件是用户已登录并具有扩容超节点的权限，且指定的超节点已存在且处于运行状态。扩容操作完成后，超节点的资源容量将根据指定的规格进行调整，用户可以立即使用增加的资源。若用户无权限操作、指定的超节点不存在、超节点已处于最大容量或指定的扩容规格无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/live-scale-up`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server超节点ID。
    **约束限制**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --flavor
    required    string    body    **参数解释**：服务器规格名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1至128个字符，只能包含字母和数字及点。
    **默认取值**：不涉及。
  --image_id
    required    string    body    **参数解释**：服务器镜像ID。
    **约束限制**：不涉及。
    **取值范围**：长度为36个字符，符合UUID格式。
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
  --key_pair_name
    optional    string    body    **参数解释**：服务器登录密钥对名称。admin_pass和key_pair_name必须二选一。注意超节点扩容仅支持使用密钥对创建。
    **约束限制**：admin_pass和key_pair_name不能同时存在。
    **取值范围**：长度为1至64个字符，只能包含字母、数字、中划线、下划线和点。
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
  --userdata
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
    了解更多实例自定义数据注入请参考[[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)](tag:hc)[[用户数据注入](https://support.huaweicloud.com/intl/zh-cn/usermanual-ecs/zh-cn_topic_0032380449.html)][ECS服务“通过实例自定义数据配置ECS实例”章节](tag:fcs,hcso)。
    用户需明确user_data的使用效果，可能产生的影响和风险由用户自行承担。
    **约束限制**：
    - user_data的值为base64编码之后的内容。
    - 注入内容（编码之前的内容）最大长度为32K。
    
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ScaleUpHyperinstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ScaleUpHyperinstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_volume": {
      "count": 1,
      "size": 1,
      "type": "value"
    },
    "flavor": "value",
    "image_id": "value",
    "key_pair_name": "value",
    "root_volume": {
      "size": 1,
      "type": "value"
    },
    "userdata": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ScaleUpHyperinstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    integer    **参数解释**：创建时间。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  hps_cluster_id
    string    **参数解释**：超节点集群网络ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
  hps_id
    string    **参数解释**：超节点ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
  id
    string    **参数解释**：Lite Server超节点ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
  name
    string    **参数解释**：实例名称。
    **约束限制**：不涉及。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
    **默认取值**：不涉及。
  order_id
    string    **参数解释**：订单ID。
    **约束限制**：不涉及。
    **取值范围**：^[a-zA-Z0-9]{1,64}$。
    **默认取值**：不涉及。
  status
    string    **参数解释**：超节点实例状态。
    **约束限制**：不涉及。
    **取值范围**：
    - PROVISIONING：超节点的创建请求已被接受，但是仍在创建过程中；
    - ACTIVE：超节点处于活动状态，其资源可被使用；
    - ERROR：超节点创建失败；
    - REIMAGING：超节点切换操作系统中；
    - TERMINATING：资源释放中；
    - TERMINATED：超节点资源已经被释放，其资源不再可用。
    **默认取值**：不涉及。
  servers.[N].create_at
    integer    **参数解释**：创建时间。
    **取值范围**：不涉及。
  servers.[N].update_at
    integer    **参数解释**：更新时间。
    **取值范围**：不涉及。
  servers.[N].charging_mode
    string    **参数解释**：计费模式。
    **取值范围**：
    - [COMMON：同时支持包周期和按需](tag:hws,hws_hk)
    - POST_PAID：按需模式
    - [PRE_PAID：包周期](tag:hws,hws_hk)
  servers.[N].cloud_server.id
    string    **参数解释**：服务器资源id，或超节点子节点id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].cloud_server.type
    string    **参数解释**：Lite Server服务器类型。
    **取值范围**：
    - BMS：裸金属服务器
    - ECS：弹性云服务器
    - HPS：超节点服务器
  servers.[N].cloud_server.hps_id
    string    **参数解释**：服务器所属的超节点资源id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].cloud_server.hps_ecs_id
    string    **参数解释**：超节点子节点对应服务器资源id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].endpoints_response.[N].dev_service
    string    **参数解释**：支持的服务。
    **取值范围**：
    - NOTEBOOK：可以通过https协议访问Notebook
    - SSH：可以通过SSH协议远程连接Notebook
  servers.[N].endpoints_response.[N].extensions.{*}
    string    **参数解释**：通过应用专属URL直接打开应用进入远程开发模式。包含应用的各种扩展配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  servers.[N].endpoints_response.[N].ssh_keys.[N]
    array<string>    **参数解释**：SSH密钥对名称列表。允许设置多个密钥对实现同时对SSH实例的访问。
    **约束限制**：不涉及。
    **取值范围**：0 - 1024个密钥对
    **默认取值**：不涉及。
  servers.[N].flavor
    string    **参数解释**：实例规格名称。
    **取值范围**：^.{1,128}$。
  servers.[N].id
    string    **参数解释**：实例ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].key_pair_name
    string    **参数解释**：密钥对名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  servers.[N].name
    string    **参数解释**：实例名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  servers.[N].order_id
    string    **参数解释**：订单ID。
    **取值范围**：^[a-zA-Z0-9]{1,64}$。
  servers.[N].status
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
  servers.[N].vpc_id
    string    **参数解释**：实例所在虚拟私有云ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].endpoints.[N].dev_service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  servers.[N].endpoints.[N].service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  servers.[N].endpoints.[N].uri
    string    **参数解释**：实例私有IP地址。
    **取值范围**：不涉及。
  servers.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **参数解释**：SSH密钥对名称列表，允许设置多个密钥对实现同时对SSH实例的访问。
    **取值范围**：不涉及。
  servers.[N].volumes.[N].size
    integer    **参数解释**：EVS盘大小。表示分配给系统盘的存储空间大小。
    **约束限制**：不涉及。
    **取值范围**：100 - 1024 GB
    **默认取值**：不涉及。
  servers.[N].volumes.[N].type
    string    **参数解释**：存储类型。表示系统盘或数据盘。
    **约束限制**：不涉及。
    **取值范围**：
    - ROOT：系统盘
    - DATA：数据盘
    
    **默认取值**：不涉及。
  servers.[N].volumes.[N].evs_type
    string    **参数解释**：EVS盘类型。表示EVS盘的存储类型。
    **约束限制**：不涉及。
    **取值范围**：
    - ESSD：极速型SSD云硬盘
    - GPSSD：通用型SSD云硬盘
    - SAS：高IO云硬盘
    - SATA：普通IO云硬盘
    - SSD：超高IO云硬盘
    
    **默认取值**：不涉及。
  servers.[N].volumes.[N].evs_id
    string    **参数解释**：EVS盘的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].image.arch
    string    **参数解释**：服务器镜像架构类型。
    **取值范围**：
    - ARM
    - X86
  servers.[N].image.image_id
    string    **参数解释**：服务器镜像ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].image.name
    string    **参数解释**：服务器镜像名称。表示服务器镜像的名称。
    **约束限制**：不涉及。
    **取值范围**：1 - 256字符
    **默认取值**：不涉及。
  servers.[N].image.server_type
    string    **参数解释**：服务器类型。
    **取值范围**：
    - BMS：裸金属服务器
    - ECS：弹性云服务器
    - HPS：超节点服务器
  servers.[N].image.status
    string    **参数解释**：服务器镜像状态。
    **取值范围**：
    - ACTIVE
    - INACTIVE
  servers.[N].category
    string    **参数解释**：服务器归属类型。
    **取值范围**：
    - [HPS：超节点服务器](tag:hws,hws_hk)
    - [SPOD：整柜服务器](tag:hws,hws_hk)
    - [SERVER：单台服务器](tag:hws,hws_hk)
  servers.[N].server_hps.id
    string    **参数解释**：Lite Server超节点实例id。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  servers.[N].server_hps.name
    string    **参数解释**：Lite Server超节点名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  servers.[N].subnet_id
    string    **参数解释**：实例所在子网的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  update_at
    integer    **参数解释**：创建时间。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1731055875839,
  "hps_cluster_id": "42669b79-da2f-4482-ad40-22f50442c9e7",
  "hps_id": "33806b62-1c7b-4781-8d2c-411a042b86b8",
  "id": "b4beacb6-4380-448c-a218-daa82cf03f5d",
  "name": "lite server-hps",
  "order_id": "CS2411081650G9B6Z",
  "servers": [
    {
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "hps_id": "33806b62-1c7b-4781-8d2c-411a042b86b8",
        "id": "50208d41-749e-4bce-95a9-47a850925d4e",
        "type": "HPS"
      },
      "create_at": 1731055875840,
      "endpoints": [
        {
          "service": "SSH",
          "uri": "10.1.0.98"
        }
      ],
      "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
      "id": "278d70a9-2049-450a-bf6d-db02fe9f6634",
      "image": {
        "image_id": "86496e41-87c4-4779-9007-4f8f5c2a208f"
      },
      "key_pair_name": "KeyPair-hps",
      "name": "lite server-hps-1",
      "order_id": "CS2411081650G9B6Z",
      "server_hps": {
        "id": "b4beacb6-4380-448c-a218-daa82cf03f5d",
        "name": "lite server-hps"
      },
      "status": "RUNNING",
      "update_at": 1731209918651,
      "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
    }
  ],
  "status": "ACTIVE",
  "update_at": 1731209918651
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
