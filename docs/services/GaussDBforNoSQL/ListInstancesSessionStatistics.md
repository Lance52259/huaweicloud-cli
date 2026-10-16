# ListInstancesSessionStatistics

查询实例节点会话统计信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/nodes/{{node_id}}/session-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    节点ID。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListInstancesSessionStatistics --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_connection_count
    integer    总客户端连接数。
  active_connection_count
    integer    active_connection_count
  top_source_ips.[N].client_ip
    string    客户端ip地址。
  top_source_ips.[N].connection_count
    integer    客户端连接数。
  top_dbs.[N].db
    string    redis数据库id。
  top_dbs.[N].connection_count
    integer    客户端连接数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
