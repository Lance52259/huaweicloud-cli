# UpdateEsListener

该接口用于更新集群负载均衡监听器。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners/{{listener_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待操作的集群ID。
  --listener_id
    required    string    path    指定待操作得监听器ID。
  --listener.default_tls_container_ref
    required    string    body    监听器使用的服务器证书ID。
  --listener.client_ca_tls_container_ref
    optional    string    body    监听器使用的CA证书ID。如果更新双向认证，则该参数为必选。
  --type
    optional    string    body    类型：searchTool 表示修改Elasticsearch/Opensearch负载均衡器，viewTool 表示修改Kibana/Opensearch Dashboard 负载均衡器，默认为searchTool 。
```

## 请求示例

1. 执行 `hcloud CSS UpdateEsListener/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateEsListener/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "listener": {
      "client_ca_tls_container_ref": "value",
      "default_tls_container_ref": "value"
    },
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "listener_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateEsListener/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listener.protocol
    string    监听器的监听协议。
  listener.id
    string    监听器ID。
  listener.name
    string    监听器的名称。
  listener.protocol_port
    string    监听器的前端监听端口。
  listener.default_tls_container_ref
    string    **参数解释**：
    监听器使用的服务器证书ID。
    **取值范围**：
    不涉及。
  listener.client_ca_tls_container_ref
    string    **参数解释**：
    监听器使用的CA证书ID。
    **取值范围**：
    不涉及。
  listener.ipgroup.ipgroup_id
    string    监听器关联的访问控制组的id。
  listener.ipgroup.enable_ipgroup
    boolean    访问控制组的状态。
  listener.ipgroup.type
    string    访问控制组的类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
