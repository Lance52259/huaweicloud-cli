# ShowListener

根据指定ID查询监听器详情。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/listeners/{{listener_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener_id
    required    string    path    监听器id
```

## 请求示例

```bash
hcloud ELB ShowListener/v2 --cli-profile=profileName --project_id=value --listener_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listener.id
    string    监听器ID
  listener.tenant_id
    string    监听器所在的项目ID。
  listener.name
    string    监听器名称。
  listener.description
    string    监听器的描述信息
  listener.admin_state_up
    boolean    监听器的管理状态。只支持设定为true，该字段的值无实际意义。
  listener.loadbalancers.[N].id
    string    资源ID
  listener.connection_limit
    integer    监听器的最大连接数。该字段为预留字段，暂未启用。默认为-1。
  listener.http2_enable
    boolean    HTTP2功能的开启状态。该字段只有当监听器的协议是TERMINATED_HTTPS时生效。
  listener.protocol
    string    监听器的监听协议
  listener.protocol_port
    integer    监听器的监听端口。
  listener.default_pool_id
    string    监听器的默认后端云服务器组ID。当请求没有匹配的转发策略时，转发到默认后端云服务器上处理。
  listener.default_tls_container_ref
    string    监听器使用的服务器证书ID。
  listener.client_ca_tls_container_ref
    string    监听器使用的CA证书ID。
  listener.sni_container_refs.[N]
    array<string>    监听器使用的SNI证书（带域名的服务器证书）ID的列表。
  listener.tags.[N]
    array<string>    监听器的标签。
  listener.created_at
    string    监听器的创建时间。
  listener.updated_at
    string    监听器的更新时间。
  listener.insert_headers.X-Forwarded-ELB-IP
    boolean    负载均衡器弹性公网IP透传开关。
  listener.insert_headers.X-Forwarded-Host
    boolean    X-Forwarded-Host设为true可以将客户请求头的第一个X-Forwarded-Host设置为请求头的Host带到后端云服务器。
  listener.project_id
    string    监听器所在的项目ID。
  listener.tls_ciphers_policy
    string    监听器使用的安全策略，仅对TERMINATED_HTTPS协议类型的监听器有效，且默认值为tls-1-0。
    
    取值包括：tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict多种安全策略
  listener.protection_status
    string    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  listener.protection_reason
    string    设置保护的原因。
    >仅当protection_status为consoleProtection时有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "connection_limit": -1,
    "created_at": "2018-07-25T01:54:13",
    "default_pool_id": "b7e53dbd-62ab-4505-a280-5c066078a5c9",
    "default_tls_container_ref": null,
    "description": "",
    "http2_enable": false,
    "id": "09e64049-2ab0-4763-a8c5-f4207875dc3e",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "loadbalancers": [
      {
        "id": "3d77894d-2ffe-4411-ac0a-0d57689779b8"
      }
    ],
    "name": "listener-2",
    "project_id": "1867112d054b427e808cc6096d8193a1",
    "protection_reason": null,
    "protection_status": null,
    "protocol": "TCP",
    "protocol_port": 8000,
    "sni_container_refs": [],
    "tags": [],
    "tenant_id": "1867112d054b427e808cc6096d8193a1",
    "updated_at": "2018-07-25T01:54:14"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
