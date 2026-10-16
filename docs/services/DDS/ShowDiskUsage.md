# ShowDiskUsage

查询实例磁盘信息

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/disk-usage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
```

## 请求示例

```bash
hcloud DDS ShowDiskUsage --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumes.[N].entity_id
    string    实例ID或组ID或节点ID。可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    - 当变更的实例类型是集群，如果变更的是shard组或者config组的参数模板，传值为组ID。如果变更的是mongos节点的参数模板，传值为节点ID。
    - 当变更的实例类型是副本集或单节点，传值为实例ID。
  volumes.[N].entity_name
    string    实例名称或组名称或节点名称
  volumes.[N].group_type
    string    group_type。取值范围：
    - mongos，表示集群mongos节点类型。
    - shard，表示集群shard节点类型。
    - config，表示集群config节点类型。
    - replica，表示副本集类型。
    - single，表示单节点类型。
    - readonly，表示只读节点类型。
  volumes.[N].used
    string    使用量，保留两位小数，单位(GB)
  volumes.[N].size
    string    总大小，单位(GB)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumes": [
    {
      "entity_id": "f04553d9ad2942e7a44facc518dc5699gr02",
      "entity_name": "single01",
      "group_type": "single",
      "size": "60",
      "used": "3.18"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
