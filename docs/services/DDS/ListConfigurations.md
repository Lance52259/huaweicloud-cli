# ListConfigurations

获取参数模板列表，包括DDS数据库的所有默认参数模板和用户创建的参数模板。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    每页显示的数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    **约束限制：**
    必须为数字。
    **取值范围：**
    不能为负数。
    **默认取值：**
    0。偏移0条数据，表示从第一条数据开始查询。
```

## 请求示例

```bash
hcloud DDS ListConfigurations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
  configurations.[N].id
    string    **参数解释：**
    参数模板ID。
    **取值范围：**
    不涉及。
  configurations.[N].name
    string    **参数解释：**
    参数模板名称。
    **取值范围：**
    不涉及。
  configurations.[N].description
    string    **参数解释：**
    参数模板描述。
    **取值范围：**
    不涉及。
  configurations.[N].datastore_version
    string    **参数解释：**
    数据库版本。
    **取值范围：**
    不涉及。
  configurations.[N].datastore_name
    string    **参数解释：**
    数据库类型。
    **取值范围：**
    不涉及。
  configurations.[N].node_type
    string    **参数解释：**
    参数模板节点类型。
    **取值范围：**
    - mongos，表示集群mongos节点类型。
    - shard，表示集群shard节点类型。
    - config，表示集群config节点类型。
    - replica，表示副本集类型。
    - readonly，表示副本集只读节点类型。
    - shard_readonly，表示集群只读节点类型。
    - single，表示单节点类型。
  configurations.[N].created
    string    **参数解释：**
    创建时间，格式为“yyyy-MM-ddTHH:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围：**
    不涉及。
  configurations.[N].updated
    string    **参数解释：**
    更新时间，格式为“yyyy-MM-ddTHH:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量。
    **取值范围：**
    不涉及。
  configurations.[N].user_defined
    boolean    **参数解释：**
    是否是用户自定义参数模板。
    **取值范围：**
    - 取值为“false”，表示为系统默认参数模板。
    - 取值为“true”，表示为用户自定义参数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2017-01-01T10:00:00",
      "datastore_name": "mongos",
      "datastore_version": "4.0",
      "description": "",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
      "name": "test1",
      "node_type": "single",
      "updated": "2017-01-01T10:00:00",
      "user_defined": true
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
