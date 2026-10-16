# ListNodes

查询DDM实例节点列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListNodes --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].port
    string    端口。
  nodes.[N].status
    string    节点状态。
  nodes.[N].node_id
    string    节点id。
  nodes.[N].ip
    string    ip
  nodes.[N].group_id
    string    节点所在组ID。
  offset
    integer    分页参数: 起始值。
  limit
    integer    分页参数：每页多少条。
  total
    integer    DDM实例节点个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 128,
  "nodes": [
    {
      "ip": "192.168.0.160",
      "node_id": "4a2b97b7f5e3462c9c78aae93b46ed83no09",
      "port": "5066",
      "status": "normal"
    }
  ],
  "offset": 0,
  "total": 1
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
