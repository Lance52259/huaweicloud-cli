# ListGroupOtherResourceRelations

查询分组关联的离线资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET 02 /v1/group-resource-relations`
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

1. 执行 `hcloud COC ListGroupOtherResourceRelations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListGroupOtherResourceRelations --skeleton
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
hcloud COC ListGroupOtherResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    CMDB生成uuid。
    **取值范围：**
    不涉及。
  data.[N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串，长度32个字符。
  data.[N].cmdb_resource_id
    string    **参数解释：**
    CloudCMDB分配的资源uuid。
    **取值范围：**
    不涉及。
  data.[N].group_id
    string    **参数解释：**
    分组id。
    **取值范围：**
    字符串，长度24个字符。
  data.[N].group_name
    string    **参数解释：**
    分组名称。
    **取值范围：**
    字符串，长度3~60个字符。
  data.[N].resource_id
    string    **参数解释：**
    资源id。
    **取值范围：**
    字符串，长度36个字符。
  data.[N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    字符串，长度3到50个字符串。
  data.[N].type
    string    **参数解释：**
    资源类型。
    **取值范围：**
    - PM：物理机。
    - VM：虚拟机。
  data.[N].is_delegated
    boolean    **参数解释：**
    是否已托管。
    **取值范围：**
    - true：已经托管。
    - false：未托管。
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
  data.[N].zone_id
    string    **参数解释：**
    可用区id。
    **取值范围：**
    不涉及。
  data.[N].is_host
    boolean    **参数解释：**
    是否为主机。
    **取值范围：**
    - true：为主机。
    - false： 非主机。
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
  data.[N].datasource
    string    **参数解释：**
    云厂商账户id。
    **取值范围：**
    字符串，长度在0到24个字符之间。
  data.[N].description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串，长度在1到256个字符之间。
  data.[N].properties.{*}
    object    **参数解释：**
    属性信息。
    **取值范围：**
    不涉及。
  data.[N].ingest_properties.{*}
    object    **参数解释：**
    数据采集属性，描述视图系统采集该资源时所记录的附加信息。
    **取值范围：**
    不涉及。
  data.[N].xrn
    string    **参数解释：**
    设备标识。
    **取值范围：**
    字符串，长度3到50个字符之间。
  data.[N].create_time
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  data.[N].update_time
    string    **参数解释：**
    更新时间。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "agent_id": "00000000000000000000000000000000",
      "agent_state": "ONLINE",
      "cmdb_resource_id": "123e4567-e89b-12d3-a456-426614174001",
      "create_time": "2023-10-01T12:00:00Z",
      "datasource": "123e4567",
      "description": "This is an example resource.",
      "domain_id": "00000000000000000000000000000000",
      "group_id": "123e4567e89b12d3",
      "group_name": "Example Group",
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "ingest_properties": {
        "ingest_key1": {
          "ingest_value": "ingest_value1"
        }
      },
      "inner_ip": "x.x.x.x",
      "is_delegated": true,
      "is_host": true,
      "name": "Example Resource",
      "properties": {
        "key1": {
          "value": "value1"
        },
        "key2": {
          "value": "value2"
        }
      },
      "region_id": "us-west-1",
      "resource_id": "123e4567-e89b-12d3-a456-426614174002",
      "type": "VM",
      "update_time": "2023-10-01T12:00:00Z",
      "xrn": "xrn:example:resource",
      "zone_id": "us-west-1a"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
