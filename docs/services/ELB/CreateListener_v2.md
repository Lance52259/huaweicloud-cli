# CreateListener

创建与负载均衡器绑定的监听器。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/listeners`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener.loadbalancer_id
    required    string    body    监听器关联的负载均衡器 ID
  --listener.protocol
    required    string    body    监听器的监听协议
  --listener.protocol_port
    required    integer    body    监听器的监听端口。如果监听协议为UDP，端口号不支持4789。
  --listener.admin_state_up
    optional    boolean    body    监听器器的管理状态。只支持设定为true，该字段的值无实际意义。
  --listener.client_ca_tls_container_ref
    optional    string    body    监听器使用的CA证书ID。
  --listener.connection_limit
    optional    integer    body    监听器的最大连接数。该字段为预留字段，暂未启用。默认为-1。
  --listener.default_pool_id
    optional    string    body    监听器的默认后端云服务器组ID。当请求没有匹配的转发策略时，转发到默认后端云服务器上处理。当该字段为null时，表示监听器无默认的后端云服务器组。
  --listener.default_tls_container_ref
    optional    string    body    监听器使用的服务器证书ID。当protocol参数为TERMINATED_HTTPS时，为必选字段
  --listener.description
    optional    string    body    监听器的描述信息
  --listener.http2_enable
    optional    boolean    body    HTTP2功能的开启状态。该字段只有当监听器的协议是TERMINATED_HTTPS时才有意义。
  --listener.insert_headers.X-Forwarded-ELB-IP
    optional    boolean    body    负载均衡器弹性公网IP透传开关。
  --listener.insert_headers.X-Forwarded-Host
    optional    boolean    body    X-Forwarded-Host设为true可以将客户请求头的第一个X-Forwarded-Host设置为请求头的Host带到后端云服务器。
  --listener.name
    optional    string    body    监听器名称。
  --listener.protection_reason
    optional    string    body    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
  --listener.protection_status
    optional    string    body    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  --listener.sni_container_refs.[N]
    optional    array<string>    body    监听器使用的SNI证书（带域名的服务器证书）ID的列表，最大支持50个sni证书
    该字段不为空列表时，SNI特性开启。该字段为空列表时，SNI特性关闭。
  --listener.tenant_id
    optional    string    body    监听器所在的项目ID。
  --listener.tls_ciphers_policy
    optional    string    body    监听器使用的安全策略，仅对TERMINATED_HTTPS协议类型的监听器有效，且默认值为tls-1-0。
    
    取值包括：tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict多种安全策略。
```

## 请求示例

1. 执行 `hcloud ELB CreateListener/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateListener/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "listener": {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "value",
      "connection_limit": 1,
      "default_pool_id": "value",
      "default_tls_container_ref": "value",
      "description": "value",
      "http2_enable": true,
      "insert_headers": {
        "X-Forwarded-ELB-IP": true,
        "X-Forwarded-Host": true
      },
      "loadbalancer_id": "value",
      "name": "value",
      "protection_reason": "value",
      "protection_status": "value",
      "protocol": "value",
      "protocol_port": 1,
      "sni_container_refs": [
        {}
      ],
      "tenant_id": "value",
      "tls_ciphers_policy": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateListener/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "connection_limit": -1,
    "created_at": "2019-03-06T04:00:07",
    "default_pool_id": null,
    "default_tls_container_ref": null,
    "description": "",
    "http2_enable": false,
    "id": "7f941f5c-80dc-43ac-8dfd-976fab49fa7a",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "loadbalancers": [
      {
        "id": "0416b6f1-877f-4a51-987e-978b3f084253"
      }
    ],
    "name": "listener-test",
    "project_id": "601240b9c5c94059b63d484c92cfe308",
    "protection_reason": null,
    "protection_status": null,
    "protocol": "TCP",
    "protocol_port": 81,
    "sni_container_refs": [],
    "tags": [],
    "tenant_id": "601240b9c5c94059b63d484c92cfe308",
    "updated_at": "2019-03-06T04:00:07"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
