# ListGroupRmsResourceRelations

查询分组关联的华为云资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/group-resource-relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    用于分页查询，查询数量。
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
    不涉及。
    **取值范围：**
    可选ecs，cce，rds等服务资源。
    **默认取值：**
    不涉及。
  --type
    required    string    query    **参数解释：**
    资源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，云资源类型。
    **默认取值：**
    不涉及。
  --vendor
    required    string    query    **参数解释：**
    厂商信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    - RMS：华为云厂商。
    - ALI：阿里云厂商。
    - OTHER：其他厂商。
    **默认取值：**
    不涉及。
  --agent_state
    optional    string    query    **参数解释：**
    agent状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 运行中。
    - 异常。
    - 安装中。
    - 安装失败。
    - 已卸载。
    - 未安装。
    **默认取值：**
    不涉及。
  --application_id
    optional    string    query    **参数解释：**
    分组关联的应用id。
    **约束限制：**
    应用id和分组id，组件id不能共存,且必填其中一个。
    **取值范围：**
    分组关联的应用id。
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
    组件id。
    **约束限制：**
    应用id和分组id，组件id不能共存,且必填其中一个。
    **取值范围：**
    分组关联的组件id。
    **默认取值：**
    不涉及。
  --flavor_name
    optional    string    query    **参数解释：**
    规格名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_id
    optional    string    query    **参数解释：**
    分组id。
    **约束限制：**
    应用id和分组id，组件id不能共存,且必填其中一个。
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
    不涉及。
    **默认取值：**
    不涉及。
  --ip_type
    optional    string    query    **参数解释：**
    ip类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    fixed：内网IP。
    floating：弹性公网IP。
    **默认取值：**
    不涉及。
  --is_collected
    optional    boolean    query    **参数解释：**
    是否已收藏。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：查询已收藏分组管理的资源关联。
    - false：查询未收藏分组管理的资源关联。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    云资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，可参考：裸金属服务器BMS。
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
  --os_type
    optional    string    query    **参数解释：**
    系统类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --region_id
    optional    string    query    **参数解释：**
    区域id列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    区域id列表，最大值100。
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
```

## 请求示例

1. 执行 `hcloud COC ListGroupRmsResourceRelations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListGroupRmsResourceRelations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "charging_mode": "value",
    "component_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_list": [
      "value1"
    ],
    "ip_type": "value",
    "is_collected": true,
    "limit": 1,
    "name": "value",
    "offset": "value",
    "os_type": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "status": "value",
    "tag": "value",
    "type": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC ListGroupRmsResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    分组资源关联的id。
    **取值范围：**
    不涉及。
  data.[N].cmdb_resource_id
    string    **参数解释：**
    CloudCMDB分配的资源uuid。
  data.[N].group_id
    string    **参数解释：**
    分组id。
    **取值范围：**
    不涉及。
  data.[N].group_name
    string    **参数解释：**
    分组名称。
    **取值范围：**
    不涉及。
  data.[N].application_id
    string    **参数解释：**
    应用id。
    **取值范围：**
    长度24。
  data.[N].resource_id
    string    **参数解释：**
    资源id。
    **取值范围：**
    长度36
  data.[N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    长度3到50之间。
  data.[N].ep_id
    string    **参数解释：**
    企业项目id。
    **取值范围：**
    不涉及。
  data.[N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    不涉及。
  data.[N].ep_name
    string    **参数解释：**
    企业项目名称。
    **取值范围：**
    不涉及。
  data.[N].provider
    string    **参数解释：**
    云服务名称。
    **取值范围：**
    不涉及。
  data.[N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    不涉及。
  data.[N].type
    string    **参数解释：**
    资源类型。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
  data.[N].region_id
    string    **参数解释：**
    区域id。
    **取值范围：**
    字符串，长度在0到64个字符之间。
  data.[N].inner_ip
    string    **参数解释：**
    资源内网ip。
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
  data.[N].ingest_properties
    object    **参数解释：**
    数据采集属性。
    **取值范围：**
    不涉及。
  data.[N].properties.{*}
    string    **参数解释：**
    属性。
    **取值范围：**
    不涉及。
  data.[N].operable
    string    **参数解释：**
    用户定义资源是否可运维实例。
    **取值范围：**
    - ENABLE：可运维。
    - DISABLE：不可运维实例operable字段不存在。
  data.[N].create_time
    string    **参数解释：**
    创建时间，参考ISO8601标准格式。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "agent_id": null,
      "agent_state": null,
      "cmdb_resource_id": "687733804dbc6000ac3eaf51",
      "create_time": "2025-07-09T03:38:48.000+00:00",
      "domain_id": "adabd970539e4ebb8141ca2cf3b571f1",
      "ep_id": "0",
      "ep_name": null,
      "group_id": "66055804dc48844adc49eaae",
      "group_name": "RMSaUTODDD",
      "id": "687740684dbc6000ac47f0af",
      "ingest_properties": null,
      "inner_ip": null,
      "name": "cdr-test",
      "operable": null,
      "project_id": "23a154c6e0be4cd282538462825fca67",
      "properties": {
        "clusterChargeMode": "0",
        "clusterEIP": "",
        "clusterEOSVersion": "false",
        "clusterFlavor": "cce.s2.small",
        "clusterOldestVersion": "false",
        "clusterSecGroup": "99000d1a-2f08-419a-a1d7-c02eb6c3b945",
        "clusterStatus": "Available",
        "clusterSubnetId": "22b498de-32fa-46e8-abf4-2be88693f114",
        "clusterType": "VirtualMachine",
        "clusterVersion": "v1.30.10-r10",
        "clusterVpcId": "b6e5c685-d16a-4534-a023-bd67049f5cdd"
      },
      "provider": "cce",
      "region_id": "cn-north-7",
      "resource_id": "38fbefc2-5c76-11f0-8a3e-0255ac100b06",
      "tags": null,
      "type": "clusters"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
