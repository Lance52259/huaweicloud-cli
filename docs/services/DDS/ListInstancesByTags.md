# ListInstancesByTags

根据标签查询指定的数据库实例。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    **参数解释：**
    操作标识。
    **约束限制：**
    - 取值为“count”，表示仅返回总记录数，禁止返回其他字段。
    - 取值为“filter”，表示根据标签过滤条件查询实例。
    **取值范围：**
    count和filter
    **默认取值：**
    不涉及。
  --limit
    optional    string    body    **参数解释：**
    查询记录数。
    **约束限制：**
      - “action”值为“count”时，不传该参数。
      - “action”值为“filter”时，取值范围：1~100。不传该参数时，默认查询前100条实例信息。
    **取值范围：**
    1~100
    **默认取值：**
    不涉及。
  --matches.[N].key
    optional    string    body    **参数解释：**
      - 取值为“instance_name”时表示按实例名称匹配查询
      - 取值为“instance_id”时表示按实例ID匹配查询。
    **约束限制：**
    不涉及。
    **取值范围：**
      - instance_name
      - instance_id
    默认取值：
    不涉及。
  --matches.[N].value
    optional    string    body    **参数解释：**
    待匹配的实例名称或实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    string    body    **参数解释：**
    索引位置偏移量，表示从第一条数据偏移offset条数据后开始查询。
    **约束限制：**
      - “action”值为“count”时，不传该参数。
      - “action”值为“filter”时，取值必须为数字，不能为负数。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认取0值，表示从第一条数据开始查询。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    最大长度36个unicode字符，key不能为空或者空字符串，不能为空格，校验和使用之前先排除前后半角空格。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    标签值列表。
    **约束限制：**
    最大长度43个unicode字符，不能为空格，校验和使用之前先排除前后半角空格。如果values为空列表，则表示查询任意value。value之间为或的关系。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDS ListInstancesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListInstancesByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ListInstancesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].instance_id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及。
  instances.[N].instance_name
    string    **参数解释：**
    实例名称
    **取值范围：**
    不涉及。
  instances.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度36个unicode字符，key不能为空。
    字符集：0-9，A-Z，a-z，“_”，“-”，中文。
  instances.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度43个unicode字符，可以为空字符串。
    字符集：0-9，A-Z，a-z，“_”，“.”，“-”，中文。
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": {
    "instance_id": "2acbf2223caf3bac3c33c6153423c3ccin02",
    "instance_name": "test-single",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      },
      {
        "key": "key2",
        "value": "value1"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
