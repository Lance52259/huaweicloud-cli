# ListResources

查询租户所有资源。
 - 查询租户所有资源等相关信息，便于租户详细了解资源总体情况。
 - 请求参数provider（云服务名称），type（云资源类型），limit（查询条数）必填，单次最大查询条数：500。
 - 返回信息包括：资源ID，资源名称，云服务名称，资源类型，项目ID，租户ID，区域ID，企业项目ID，资源标签，资源详细属性，资源ingest属性，uniagentID，uniagent状态，是否托管，是否可运维。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    分页查询每页显示的条目数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1-500范围。
    **默认取值：**
    不涉及。
  --provider
    required    string    query    **参数解释：**
    云服务名称。
    **约束限制：**
    - 创建的云资源数量（count字段对应的值）大于1时，可以使用“自动排序”和“正则排序”设置有序的云资源名称。
    - 创建的云资源数量（count字段对应的值）大于1时，为区分不同云资源，创建过程中系统会自动在名称后加“-0000”的类似标记。若用户在名称后已指定“-0000”的类似标记，系统将从该标记后继续顺序递增编号。故此时名称的长度为[1-59]个字符。
    **取值范围：**
    - 只能由中文字符、英文字母、数字及“_”、“-”、“.”组成，且长度为[1-128]个英文字符或[1-64]个中文字符。
    **默认取值：**
    不涉及。
  --type
    required    string    query    **参数解释：**
    资源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
    **默认取值：**
    不涉及。
  --agent_state
    optional    string    query    **参数解释：**
    agent状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
    **默认取值：**
    不涉及。
  --application_id
    optional    string    query    **参数解释：**
    云资源下应用ID。
    **约束限制：**
    传应用id，就查询应用下的资源数量。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --az_id
    optional    string    query    **参数解释：**
    可用区id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --cce_cluster_id
    optional    string    query    **参数解释：**
    cce集群ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源属于的cce的ID。
    **默认取值：**
    不涉及。
  --charging_mode
    optional    string    query    **参数解释：**
    云服务器的计费类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    计费模式：
    - 0：按需计费。
    - 1：包年包月。
    - 2：竞价计费。
    **默认取值：**
    不涉及。
  --component_id
    optional    string    query    **参数解释：**
    云资源下组件ID。
    **约束限制：**
    传组件id，就查询组件下的资源数量。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --create_since
    optional    string    query    **参数解释：**
    创建时间中的开始日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --create_until
    optional    string    query    **参数解释：**
    创建时间中的结束日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --direction
    optional    string    query    **参数解释：**
    排序。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DESC:倒序。
    - ASC:正序。
    **默认取值：**
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ep_id
    optional    string    query    **参数解释：**
    企业项目id。
    **约束限制：**
    不涉及。
    **取值范围：**
    请选择[[企业管理](https://support.huaweicloud.com/usermanual-em/em_eps_qs_0400.html)](tag:hws)[[企业管理](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/em_eps_qs_0400.html)](tag:hws_hk)中存在的项目ID。
    **默认取值：**
    不涉及。
  --flavor_name
    optional    string    query    **参数解释：**
    云资源规格名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_id
    optional    string    query    **参数解释：**
    云资源下的分组ID。
    **约束限制：**
    传分组id，就查询分组下的资源数量。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --image_name
    optional    string    query    **参数解释：**
    镜像名称，模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ip
    optional    string    query    **参数解释：**
    云资源IP。
    **约束限制：**
    不涉及。
    **取值范围：**
    IPv4地址过滤结果，匹配规则为模糊匹配。
    **默认取值：**
    不涉及。
  --ip_list
    optional    array<string>    query    **参数解释：**
    ip列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    列表，最大值100。
    **默认取值：**
    不涉及。
  --ip_type
    optional    string    query    **参数解释：**
    ip类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - fixed：内网IP。
    - floating：弹性公网IP。
    **默认取值：**
    不涉及。
  --is_collected
    optional    boolean    query    **参数解释：**
    是否已收藏。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已收藏的企业项目。
    - false：未收藏的企业项目。
    **默认取值：**
    不涉及。
  --is_delegated
    optional    boolean    query    **参数解释：**
    是否已托管。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已经托管。
    - false：未托管。
    **默认取值：**
    不涉及。
  --marker
    optional    string    query    **参数解释：**
    用于分页查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    云资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，可参考：裸金属服务器BMS。
    **默认取值：**
    不涉及。
  --offset
    optional    string    query    **参数解释：**
    分页查询偏移量，表示从此偏移量开始查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-2147483647。
    **默认取值：**
    0。
  --operable
    optional    string    query    **参数解释：**
    用户定义资源是否可运维实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ENABLE：可运维实例。
    - DISABLE：不可运维实例operable字段不存在。
    **默认取值：**
    不涉及。
  --order_field
    optional    string    query    **参数解释：**
    根据排序字段对资源进行排序显示。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --os_type
    optional    string    query    **参数解释：**
    系统类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - windows：windows操作系统类型。
    - linux：linux操作系统类型。
    **默认取值：**
    不涉及。
  --project_id
    optional    string    query    **参数解释：**
    项目id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --region_id
    optional    string    query    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    关联的区域region的id。
    **默认取值：**
    不涉及。
  --resource_id_list
    optional    array<string>    query    **参数解释：**
    资源id列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源id列表，最大值100。
    **默认取值：**
    不涉及。
  --show_associated_groups
    optional    string    query    **参数解释：**
    显示关联应用。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：显示关联应用信息。
    - false：不显示关联应用信息。
    **默认取值：**
    不涉及。
  --status
    optional    string    query    **参数解释：**
    云资源状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    请选择[[弹性云服务器 ECS](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)](tag:hws)[[弹性云服务器 ECS](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)](tag:hws_hk)中存在的云服务器状态。
    **默认取值：**
    不涉及。
  --tag
    optional    string    query    **参数解释：**
    云资源的标签。
    **约束限制：**
    标签的格式为“key.value”。其中，key的长度不超过36个字符，value的长度不超过43个字符。
    **取值范围：**
    标签命名时，需满足如下要求：标签的key值只能包含大写字母（A~Z）、小写字母（a~z）、数字（0-9）、下划线（）、中划线（-）以及中文字符。 标签的value值只能包含大写字母（A~Z）、小写字母（a~z）、数字（0-9）、下划线（）、中划线（-）、小数点（.）以及中文字符。
    **默认取值：**
    不涉及。
  --tag_key
    optional    string    query    **参数解释：**
    云资源的标签key。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --vpc_id
    optional    string    query    **参数解释：**
    待创建云资源所属虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ListResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "cce_cluster_id": "value",
    "charging_mode": "value",
    "component_id": "value",
    "create_since": "value",
    "create_until": "value",
    "direction": "value",
    "enterprise_project_id": "value",
    "ep_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_list": [
      "value1"
    ],
    "ip_type": "value",
    "is_collected": true,
    "is_delegated": true,
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": "value",
    "operable": "value",
    "order_field": "value",
    "os_type": "value",
    "project_id": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "show_associated_groups": "value",
    "status": "value",
    "tag": "value",
    "tag_key": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud COC ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    CMDB分配的资源ID。
    **取值范围：**
    不涉及。
  data.[N].resource_id
    string    **参数解释：**
    云服务分配的资源ID。
    **取值范围：**
    字符串，长度在36个字符。
  data.[N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    不涉及。
  data.[N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    字符串，长度3到50个字符之间。
  data.[N].provider
    string    **参数解释：**
    云服务名称。
    **取值范围：**
    字符串，长度1到64个字符之间。
  data.[N].type
    string    **参数解释：**
    资源类型。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
  data.[N].project_id
    string    **参数解释：**
    Openstack中的项目ID。
    **取值范围：**
    字符串，长度32个字符。
  data.[N].project_name
    string    **参数解释：**
    region的子项目名称。
    **取值范围：**
    字符串，不超过255个字符。
  data.[N].region_id
    string    **参数解释：**
    区域id。
    **取值范围：**
    字符串，长度0到64个字符。
  data.[N].ep_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    请选择[[企业管理](https://support.huaweicloud.com/usermanual-em/em_eps_qs_0400.html)](tag:hws)[[企业管理](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/em_eps_qs_0400.html)](tag:hws_hk)中存在的项目ID。
  data.[N].ep_name
    string    **参数解释：**
    企业项目名称。
    **取值范围：**
    由中文、英文字母、数字、下划线、中划线组成，且不能使用任何大小写形式的“default”，不超过255个字符。
  data.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    不涉及。
  data.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    不涉及。
  data.[N].agent_id
    string    **参数解释：**
    uniagent的id值。
    **取值范围：**
    不涉及。
  data.[N].agent_state
    string    **参数解释：**
    uniagent的状态。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
  data.[N].properties
    object    **参数解释：**
    资源详细属性。
    **取值范围：**
    不涉及。
  data.[N].ingest_properties.{*}
    string    **参数解释：**
    采集属性。
    **取值范围：**
    不涉及。
  data.[N].is_delegated
    boolean    **参数解释：**
    是否已托管。
    **取值范围：**
    - true：已经托管。
    - false：未托管。
  data.[N].inner_ip
    string    **参数解释：**
    资源内网ip。
    **取值范围：**
    不涉及。
  data.[N].operable
    string    **参数解释：**
    用户定义资源是否可运维实例。
    **取值范围：**
    - ENABLE：可运维实例。
    - DISABLE：不可运维实例operable字段不存在。
  data.[N].is_associate_group
    boolean    **参数解释：**
    是否已被指定分组关联。
    **取值范围：**
    - true：已被指定分组关联。
    - false：未被指定分组关联。
  data.[N].associated_group_list.[N]
    array<string>    **参数解释：**
    资源所关联的分组信息组成的列表。
    **取值范围：**
    不涉及。
  data.[N].create_time
    string    **参数解释：**
    创建时间，参考ISO8601标准格式。
    **取值范围：**
    不涉及。
  data.[N].update_time
    string    **参数解释：**
    修改时间，参考ISO8601标准格式。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "agent_id": "9cf256e04bbe49f89593cfb66a3b5956",
      "agent_state": "ONLINE",
      "associated_group_list": null,
      "create_time": "2025-08-05T07:13:55.000+00:00",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "ep_id": "0",
      "ep_name": "default",
      "id": "6891f55f1c083f512c6b222c",
      "ingest_properties": null,
      "inner_ip": "192.168.3.104",
      "is_associate_group": null,
      "is_delegated": null,
      "name": "auto-script-runbook-0005-0003",
      "operable": null,
      "project_id": "10a6c23c2a1044779794798beb067c94",
      "project_name": "testregion",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "3bd6d353-979e-43d8-8936-ce2e246d79fd"
          }
        ],
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "test11",
        "OsExtStsPowerState": 1,
        "OsExtStsVmState": "active",
        "OsSrvUsgLaunchedAt": "2025-08-05T07:14:07.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:a3:fe:63",
            "OsExtIpsPortId": "05f5d9db-bb16-404a-a2a5-a5969942f330",
            "OsExtIpsType": "fixed",
            "addr": "192.168.3.104",
            "primary": true,
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "x1.1u.1g",
          "name": "x1.1u.1g",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
        "hostName": "auto-script-runbook-0005-0003",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "imageName": "CentOS 7.5 64bit",
          "meteringImageId": "e0adce3a-a4d2-4207-9018-69ce64b4426a",
          "meteringImageType": "gold",
          "meteringResourcesPerCode": "x1.1u.1g.linux",
          "osBit": "64",
          "osType": "Linux",
          "vpcId": "7a7087df-cca1-4fab-9aae-c2105a1a49fb"
        },
        "osextsrvattr": {
          "host": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
          "hostName": "auto-script-runbook-0005-0003",
          "hypervisorHostName": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
          "instanceName": "instance-013ea14f",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-hnvhg2wd",
          "rootDeviceName": "/dev/vda"
        },
        "progress": 0,
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "9e262f72-2f9a-4534-8a56-412710913895",
            "name": "default"
          }
        ],
        "status": "ACTIVE",
        "userId": "a0ea25cd3a7549208e93971d80424481"
      },
      "provider": "ecs",
      "region_id": "testregion",
      "resource_id": "37b64b7c-cdc9-4c2b-8f34-b8fa450bfbd2",
      "tags": [
        {
          "key": "_sys_type_hcss_x",
          "value": ""
        }
      ],
      "type": "cloudservers",
      "update_time": "2025-08-05T08:04:05.000+00:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
