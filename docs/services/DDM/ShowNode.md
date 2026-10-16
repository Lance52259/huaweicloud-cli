# ShowNode

查询DDM实例节点详情。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --node_id
    required    string    path    DDM节点ID
```

## 请求示例

```bash
hcloud DDM ShowNode --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    节点状态。
  name
    string    节点名称。
  node_id
    string    节点id。
  private_ip
    string    节点私有ip。
  floating_ip
    string    节点浮动ip。
  server_id
    string    虚机id。
  subnet_name
    string    子网名称。
  datavolume_id
    string    数据盘id。
  res_subnet_ip
    string    资源子网ip。
  systemvolume_id
    string    系统盘id。
  group_id
    string    节点所在组ID。
  subnet_id
    string    子网ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datavolume_id": "30ade9fb-26de-4d1f-af08-c376974b9d86",
  "floating_ip": "100.65.78.158",
  "name": "BUG-ddm2-test_node_01",
  "node_id": "4a2b97b7f5e3462c9c78aae93b46ed83no09",
  "private_ip": "192.168.0.160",
  "res_subnet_ip": "172.16.15.224",
  "server_id": "8bd4d0bd-f63e-489a-95b6-50351f9657e6",
  "status": "normal",
  "systemvolume_id": "88d7de55-f886-4929-ae7c-04d842959700"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
