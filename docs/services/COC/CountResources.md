# CountResources

查询用户资源总数。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resources/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider
    required    string    query    **参数解释：**
    云服务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    可选ecs,cce，rds等服务资源。
    **默认取值：**
    不涉及。
  --type
    required    string    query    **参数解释：**
    资源类型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器 。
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
    云资源下应用ID。
    **约束限制：**
    不涉及。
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
    不涉及。
    **取值范围：**
    设置null值时获取未绑定分组的资源。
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
  --ip_type
    optional    string    query    **参数解释：**
    ip类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    fixed：内网IP，floating：弹性公网IP。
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
    optional    string    query    **参数解释：**
    是否已托管。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    云资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，可参考：裸金属服务器 BMS。
    **默认取值：**
    不涉及。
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
    自定义,资源id组成的集合。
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
```

## 请求示例

1. 执行 `hcloud COC CountResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CountResources --skeleton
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
    "ep_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_type": "value",
    "is_collected": true,
    "is_delegated": "value",
    "name": "value",
    "os_type": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "status": "value",
    "tag": "value",
    "tag_key": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC CountResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    integer    **参数解释：**
    云资源数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": 54
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
