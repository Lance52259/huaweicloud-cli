# ListResourceViews

查询CMDB跨账号资源视图。视图是一组筛选器，用户可以自由配置筛选范围，用于在跨账号场景下访问华为云中的资源信息。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resource/views`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    用于分页查询，查询数量，最大的返回数量。取值范围：1-500。
  --marker
    optional    string    query    用于分页查询。分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
```

## 请求示例

```bash
hcloud COC ListResourceViews --cli-profile=profileName --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    资源视图id。
    **取值范围：**
    不涉及。
  data.[N].name
    string    **参数解释：**
    资源视图名称。
    **取值范围：**
    不涉及。
  data.[N].manager_domain_id
    string    **参数解释：**
    视图创建者的domainId，视图资源聚合的归属者。
    **取值范围：**
    不涉及。
  data.[N].organization_id
    string    **参数解释：**
    视图归属的组织id。
    **取值范围：**
    不涉及。
  data.[N].organization_unit_ids.[N]
    array<string>    **参数解释：**
    视图所聚合的组织单元id列表。
    **取值范围：**
    不涉及。
  data.[N].domain_ids.[N]
    array<string>    **参数解释：**
    视图包含的租户账号id列表。
    **取值范围：**
    不涉及。
  data.[N].resource_types.[N]
    array<string>    **参数解释：**
    视图包含的资源类型列表。
    **取值范围：**
    不涉及。
  data.[N].view_type
    string    **参数解释：**
    视图类型。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "domain_ids": [
      "fb858e4f455646259b40065b50e72e61",
      "dc2d76541f754d68a4c8d150262d92c2",
      "08fc8d260d00d4900f0ec00c54a17060"
    ],
    "id": "67eced5bbba8867be02aeac3",
    "manager_domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "name": "qwgwegwe",
    "organization_id": "o-xuglfowux9ks92yrt7q4yc3ubsy6mjhd",
    "organization_unit_ids": [],
    "resource_types": [
      "dms.kafkas",
      "dms.queues",
      "dms.rabbitmqs",
      "dms.reliabilitys",
      "dms.kafka_nodes",
      "dms.rabbitmq_nodes",
      "dms.rocketmq_nodes",
      "dcs.redis",
      "dcs.memcached",
      "dcs.node",
      "apig.instances"
    ],
    "view_type": "organizational"
  },
  {
    "domain_ids": [
      "dc2d76541f754d68a4c8d150262d92c2",
      "08fc8d260d00d4900f0ec00c54a17060",
      "fb858e4f455646259b40065b50e72e61"
    ],
    "id": "6819f2de5219566befb2880d",
    "manager_domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "name": "rewrqw",
    "organization_id": "o-xuglfowux9ks92yrt7q4yc3ubsy6mjhd",
    "organization_unit_ids": [
      "r-mxc9k8s74gj2hu96yhn5i6kd8i9wh8k7"
    ],
    "resource_types": [
      "ecs.cloudservers",
      "bms.servers",
      "fgs.functions",
      "hcss.l-instance",
      "as.scalingGroups",
      "ims.images",
      "cph.cloudphoneservers",
      "deh.dedicatedhosts"
    ],
    "view_type": "organizational"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
