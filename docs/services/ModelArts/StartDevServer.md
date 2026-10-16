# StartDevServer

启动Lite Server实例接口用于启动已创建但未运行的Lite Server实例。该接口适用于以下场景：当用户需要开始使用Lite Server实例进行开发或测试时，可以通过此接口启动指定的Lite Server实例。使用该接口的前提条件是Lite Server实例已创建且处于停止状态，用户具有启动实例的权限。若Lite Server实例不存在、已处于运行状态或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/dev-servers/{{id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server实例ID。
    **约束限制**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --arch
    optional    string    body    **参数解释**：服务器架构信息。
    **约束限制**：不涉及
    **取值范围**：
    - -ARM
    - X86
    **默认取值**：不涉及
  --charging_mode
    optional    string    body    **参数解释**：服务器规格计费模式。
    **约束限制**：不涉及。
    **取值范围**：
    - [COMMON：同时支持包周期和按需](tag:hws,hws_hk)
    - POST_PAID：按需
    - [PRE_PAID：包周期](tag:hws,hws_hk)
    **默认取值**：不涉及
  --server_type
    optional    string    body    **参数解释**：服务器类型。
    **约束限制**：不涉及。
    **取值范围**：
    - BMS：裸金属服务
    - ECS：弹性云服务
    - HPS：超节点服务
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ModelArts StartDevServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts StartDevServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arch": "value",
    "charging_mode": "value",
    "server_type": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts StartDevServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "charging_mode": "POST_PAID",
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
  "status": "STARTING",
  "update_at": 1699348285077
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
