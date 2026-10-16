# ShowShrinkCheckResult

实例缩容前置检查。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/shrink-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎。
  --instance_id
    required    string    path    实例ID。
  --new_broker_num
    optional    string    body    缩容后集群节点数
```

## 请求示例

```bash
hcloud Kafka ShowShrinkCheckResult --cli-profile=profileName --project_id=value --engine=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    缩容检查是否通过
  check_detail.[N].broker_id
    integer    broker序号
  check_detail.[N].can_delete
    boolean    节点是否可删除。
  check_detail.[N].is_zk_node
    boolean    节点是否为zk部署节点。
  check_detail.[N].is_controller
    boolean    broker是否为controller。
  check_detail.[N].has_topics
    boolean    broker上是否存在Topic数据。
  check_detail.[N].topics.[N]
    array<string>    Topic名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_detail": [
    {
      "broker_id": 4,
      "can_delete": false,
      "has_topics": true,
      "is_controller": false,
      "is_zk_node": false,
      "topics": [
        "test"
      ]
    }
  ],
  "success": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
