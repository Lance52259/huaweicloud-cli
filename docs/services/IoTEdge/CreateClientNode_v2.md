# CreateClientNode

分配推送通道到客户端节点

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/push-channels/{{channel_id}}/client-nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    path    边缘推送通道ID
  --client_node_id
    required    string    body    客户端节点ID，即边缘节点ID
```

## 请求示例

```bash
hcloud IoTEdge CreateClientNode/v2 --cli-profile=profileName --project_id=value --channel_id=value --client_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  channel_id
    string    推送通道ID
  node_id
    string    节点ID
  allotted_time
    string    路由分配到节点的时间
  update_time
    string    节点实例化后通道的连接和推送信息的修改时间
  synchronized_time
    string    下发时间，表示通道是否已经同步到了节点
  synchronized_status
    boolean    下发状态，表示是否已同步到了节点
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "allotted_time": "2020-05-28T11:31:29.740Z",
  "channel_id": "test_channel_id",
  "node_id": "test_node_id",
  "synchronized_status": true,
  "synchronized_time": "2020-05-28T11:31:29.740Z",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
