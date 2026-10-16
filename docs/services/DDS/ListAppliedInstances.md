# ListAppliedInstances

查询指定参数模板可被应用的实例。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/applicable-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    **参数解释：**
    参数模板ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    查询记录数。
    **约束限制：**
    正整数。
    **取值范围：**
    1~100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    **约束限制：**
    必须为整数数字。
    **取值范围：**
    >=0。
    **默认取值：**
    0。偏移0条数据，表示从第一条数据开始查询。
```

## 请求示例

```bash
hcloud DDS ListAppliedInstances --cli-profile=profileName --project_id=value --config_id=value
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
    实例名称。
    **取值范围：**
    不涉及。
  instances.[N].entities.[N].entity_id
    string    **参数解释：**
    组ID或节点ID。
    **取值范围：**
    不涉及。
  instances.[N].entities.[N].entity_name
    string    **参数解释：**
    组名称或节点名称。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  instances:[\n    {\n      \"instance_id\": \"1967d9d9d6ef4c5ea38bd5a754f5737ein02\",\n      \"instance_name\": \"dds-5425\",\n      \"entities\": [\n        {\n          \"entity_id\": \"36457a9af7c7486a882727d205ef37afgr02\",\n          \"entity_name\": \"shard_1\"\n        },\n        {\n          \"entity_id\": \"a36651f1807f40be891db839e8bbe9e7gr02\",\n          \"entity_name\": \"shard_2\"\n        }\n      ]\n    },\n    {\n      \"instance_id\": \"4809355b9836467c8749610089b1ef3bin02\",\n      \"instance_name\": \"dds-9d67\",\n      \"entities\": [\n        {\n          \"entity_id\": \"08e61e50220c49728eb49dbb092d6ec4gr02\",\n          \"entity_name\": \"shard_2\"\n        },\n        {\n          \"entity_id\": \"24d58cd41c20486e9745e7f5b424e641gr02\",\n          \"entity_name\": \"shard_3\"\n        },\n        {\n          \"entity_id\": \"602807fcb2b24e38952347e030ec4a61gr02\",\n          \"entity_name\": \"shard_1\"\n        }\n      ]\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
