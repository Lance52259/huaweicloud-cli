# ShowReplicationStates

获取副本状态

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instance/{{instance_id}}/groups/{{group_id}}/group-nodes-state`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分片ID。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowReplicationStates --cli-profile=profileName --project_id=value --group_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].replication_role
    string    副本角色，取值有：
    - master：表示主节点。
    - slave：表示从节点。
  [N].replication_ip
    string    副本IP。
  [N].is_replication
    boolean    是否是新加副本。
  [N].replication_id
    string    副本id。
  [N].node_id
    string    节点id。
  [N].status
    string    副本状态。
  [N].az_code
    string    副本所在的可用区
  [N].dimensions.[N].name
    string    监控维度名称
  [N].dimensions.[N].value
    string    维度取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "az_code": "region01",
    "dimensions": [
      {
        "name": "dcs_instance_id",
        "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
      }
    ],
    "is_replication": false,
    "node_id": "8abfa7aa73291f15017329e1cda0002d",
    "replication_id": "dfbd3f84-08bc-42f0-b538-01d03e6dc178",
    "replication_ip": "192.168.76.25",
    "replication_role": "master",
    "status": "Active"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
