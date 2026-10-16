# ListCapacityOrder

查询应用、组件、分组容量数据的排名，其中应用、组件和分组ID，有且仅有1个有值。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/capacity/order`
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
    不涉及。
    **默认取值：**
    不涉及。
  --type
    required    string    query    **参数解释：**
    资源类型名称。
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
  --application_id
    optional    string    query    **参数解释：**
    应用id。
    **约束限制：**
    不涉及。
    **取值范围：**
    需要查询容量数据排名的应用id。
    **默认取值：**
    不涉及
  --component_id
    optional    string    query    **参数解释：**
    组件id。
    **约束限制：**
    不涉及。
    **取值范围：**
    需要查询容量数据排名的组件id。
    **默认取值：**
    不涉及
  --group_id
    optional    string    query    **参数解释：**
    分组id。
    **约束限制：**
    不涉及。
    **取值范围：**
    需要查询容量数据排名的分组id
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud COC ListCapacityOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListCapacityOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "component_id": "value",
    "group_id": "value",
    "provider": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListCapacityOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].type
    string    **参数解释：**
    容量的种类。
    **取值范围：**
    根据云服务容量数据显示具体容量类型，一般种类
    - cpu：CPU核数。
    - mem：内存。
    - size：云盘大小。
  data.[N].rank_list.id
    string    **参数解释：**
    应用或组件或者分组id。
    **取值范围：**
    容量种类排名在前五个的应用或者组件或分组对应的id。
  data.[N].rank_list.name
    string    **参数解释：**
    应用或组件或者分组的名称。
    **取值范围：**
    容量种类排名在前五个的应用或者组件或分组对应的名称。
  data.[N].rank_list.value
    string    **参数解释：**
    应用或组件或者分组的容量值。
    **取值范围：**
    容量种类排名在前五个的应用或者组件或分组对应的容量值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "rank_list": [
        {
          "id": "67dccc6bcc8db1018650ce26",
          "name": "test_cmdb_智能关联",
          "value": "1187.0"
        },
        {
          "id": "6784d2cf796f946ff344708a",
          "name": "vvvvvvvvvv",
          "value": "1075.0"
        },
        {
          "id": "6788bdadbc066c540614692a",
          "name": "dddddddd",
          "value": "525.0"
        },
        {
          "id": "67dccc20cc8db10186500689",
          "name": "cadacca",
          "value": "4.0"
        },
        {
          "id": "687204a28e3d61245b9d54fb",
          "name": "group071201",
          "value": "1.0"
        }
      ],
      "type": "cpu"
    },
    {
      "rank_list": [
        {
          "id": "67dccc6bcc8db1018650ce26",
          "name": "test_cmdb_智能关联",
          "value": "2914304.0"
        },
        {
          "id": "6784d2cf796f946ff344708a",
          "name": "vvvvvvvvvv",
          "value": "2335744.0"
        },
        {
          "id": "6788bdadbc066c540614692a",
          "name": "dddddddd",
          "value": "1069056.0"
        },
        {
          "id": "67dccc20cc8db10186500689",
          "name": "cadacca",
          "value": "16384.0"
        },
        {
          "id": "687204a28e3d61245b9d54fb",
          "name": "group071201",
          "value": "1024.0"
        }
      ],
      "type": "mem"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
