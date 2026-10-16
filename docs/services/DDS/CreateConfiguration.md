# CreateConfiguration

创建参数模板。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释：**
    参数模板名称。
    **约束限制：**
    长度1到64位之间，区分大小写字母，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --datastore.node_type
    optional    string    body    node_type参数模板节点类型。取值范围：
    - mongos，表示集群mongos节点类型。
    - shard，表示集群shard节点类型。
    - config，表示集群config节点类型。
    - replica，表示副本集类型。
    - single，表示单节点类型。
    - readonly，表示副本集只读节点类型。
    - shard_readonly，表示集群只读节点类型。
  --datastore.version
    optional    string    body    version数据库版本。DDS引擎取值为“5.0”、“4.4”、“4.2”、“4.0”、“3.4”。
  --description
    optional    string    body    **参数解释：**
    参数模板描述。
    **约束限制：**
    长度不超过256位，且不能包含回车和>!<"&'=特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认为空。
  --entity_id
    optional    string    body    **参数解释：**
    实例ID或组ID或节点ID。可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    若传入此参数，则会基于此实例、组或节点的参数信息创建参数模板，将会忽略parameter_values和datastore传参。
    **约束限制：**
    不涉及。
    **取值范围：**
    当实例类型是集群，取值为shard组或config组的组ID、mongos节点的节点ID、只读节点的节点ID。
    当实例类型是副本集，传值为实例ID或只读节点的节点ID。
    当实例类型是单节点，传值为实例ID。
    **默认取值：**
    不涉及。
  --parameter_values.{*}
    optional    string    body    **参数解释：**
    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。
    **约束限制：**
    当未传入entity_id参数时，此参数必选。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDS CreateConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS CreateConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore": {
      "node_type": "value",
      "version": "value"
    },
    "description": "value",
    "entity_id": "value",
    "name": "value",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration.id
    string    参数模板ID。
  configuration.name
    string    参数模板名称。
  configuration.description
    string    参数模板描述。
  configuration.datastore_version
    string    数据库版本。
  configuration.datastore_name
    string    数据库类型。
  configuration.created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configuration.updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration": {
    "created": "2018-09-19T02:54:21",
    "datastore_name": "mongodb",
    "datastore_version": "3.4",
    "description": "parameter1",
    "id": "7b4e07852bd54016906e89461b3182cdpr02",
    "name": "myparameter",
    "updated": "2018-09-19T02:54:21"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
