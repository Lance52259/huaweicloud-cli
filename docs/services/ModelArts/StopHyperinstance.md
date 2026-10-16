# StopHyperinstance

停止Lite Server超节点服务器接口用于停止正在运行的Lite Server超节点服务器。该接口适用于以下场景：当用户需要暂停使用Lite Server超节点服务器，以节省资源或进行维护时，可以通过此接口停止指定的超节点服务器。使用该接口的前提条件是Lite Server超节点服务器已创建且处于运行状态或者停止失败状态，用户具有停止超节点服务器的权限。停止操作完成后，超节点服务器将进入停止状态，不再提供服务。若Lite Server超节点服务器不存在、已处于停止状态或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server超节点ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts StopHyperinstance --cli-profile=profileName --project_id=value --id=value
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
  "create_at": 1737100086697,
  "hps_cluster_id": "6fba954e-0d5e-4abf-9d54-f344d1de4eaa",
  "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
  "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
  "name": "lite server-hps-60b2",
  "order_id": "CS2501171547LQEI9",
  "servers": [
    {
      "category": "HPS",
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
        "id": "5ed6f141-4872-481b-b917-16b6c7b9366c",
        "type": "HPS"
      },
      "create_at": 1737100086698,
      "endpoints": [
        {
          "uri": "10.1.0.76"
        }
      ],
      "flavor": "kat3ne-16.96xlarge.8.800t.matrix-kf",
      "id": "be6c8c8a-0322-4e90-9f51-f3639462aa87",
      "image": {
        "image_id": "59e58c02-8c52-42eb-87a9-3eb0a14d3343"
      },
      "key_pair_name": "KeyPair-de42",
      "name": "lite server-hps-60b2-2",
      "order_id": "CS2501171547LQEI9",
      "server_hps": {
        "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
        "name": "lite server-hps-60b2"
      },
      "status": "STOPPING",
      "subnet_id": "018a995b-29af-4140-b396-939d9c80a92b",
      "update_at": 1737342598459,
      "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
    },
    {
      "category": "HPS",
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
        "id": "cb8f5e9d-85b0-4cd7-ad30-cd06f05f5869",
        "type": "HPS"
      },
      "create_at": 1737100086697,
      "endpoints": [
        {
          "uri": "10.1.0.64"
        }
      ],
      "flavor": "kat3ne-16.96xlarge.8.800t.matrix-kf",
      "id": "24988d23-a7d9-4210-bba4-e945a4c2cf28",
      "image": {
        "image_id": "59e58c02-8c52-42eb-87a9-3eb0a14d3343"
      },
      "key_pair_name": "KeyPair-de42",
      "name": "lite server-hps-60b2-1",
      "order_id": "CS2501171547LQEI9",
      "server_hps": {
        "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
        "name": "lite server-hps-60b2"
      },
      "status": "STOPPING",
      "subnet_id": "018a995b-29af-4140-b396-939d9c80a92b",
      "update_at": 1737193168118,
      "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
    }
  ],
  "status": "ACTIVE",
  "update_at": 1737185971586
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
