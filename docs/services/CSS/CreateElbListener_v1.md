# CreateElbListener

该接口用于集群负载均衡监听器配置。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待更改集群名称的集群ID。
  --protocol
    required    string    body    协议类型，支持HTTP、HTTPS
  --protocol_port
    required    integer    body    端口。
  --ca_cert_id
    optional    string    body    CA证书Id。如protocol为HTTPS且为双向认证时则该字段必选。
  --server_cert_id
    optional    string    body    server证书Id。如protocol为HTTPS则该字段必选。
  --type
    optional    string    body    类型：searchTool 表示对Elasticsearch/Opensearch进行监听器配，viewTool 表示对Kibana/Opensearch Dashboard进行监听器配置，默认为searchTool 。
```

## 请求示例

1. 执行 `hcloud CSS CreateElbListener/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateElbListener/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ca_cert_id": "value",
    "protocol": "value",
    "protocol_port": 1,
    "server_cert_id": "value",
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateElbListener/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elb_id
    string    负载均衡器id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elb_id": "56a83547-a55a-407a-8245-7f9b3a0606c0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
