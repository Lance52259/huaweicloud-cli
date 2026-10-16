# ListListeners

查询监听器列表。支持过滤查询和分页查询。可以通过监听器ID、协议类型、监听端口号、关联的后端云服务器的IP等查询监听器。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/listeners`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    监听器的管理状态。该字段为预留字段，暂未启用。默认为true。
  --client_ca_tls_container_ref
    optional    string    query    监听器使用的CA证书ID。
  --connection_limit
    optional    integer    query    监听器的最大连接数。
  --default_pool_id
    optional    string    query    监听器的默认后端云服务器组ID。
  --default_tls_container_ref
    optional    string    query    监听器使用的服务器证书ID。
  --description
    optional    string    query    监听器的描述信息。
  --enterprise_project_id
    optional    string    query    企业项目ID。
    
    传入all_granted_eps表示查询所有有权限的企业项目资源；"0"表示查询默认企业项目资源；或者指定的企业项目ID下的资源。
  --http2_enable
    optional    boolean    query    HTTP2功能的开启状态。取值范围：true/false。true：开启。false：关闭。
  --id
    optional    string    query    监听器ID。
  --limit
    optional    integer    query    分页查询中每页的监听器个数
  --loadbalancer_id
    optional    string    query    监听器所在的负载均衡器ID。
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的监听器的id。不指定时表示查询第一页。
  --name
    optional    string    query    监听器名称。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --protocol
    optional    string    query    监听器的监听协议。取值范围：TCP、HTTP、UDP、TERMINATED_HTTPS。
  --protocol_port
    optional    integer    query    监听器的监听端口。
  --tls_ciphers_policy
    optional    string    query    监听器使用的安全策略，仅对TERMINATED_HTTPS协议类型的监听器有效，且默认值为tls-1-0。取值包括：tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict四种安全策略。
  --tls_container_id
    optional    string    query    查询证书所关联的监听器
```

## 请求示例

1. 执行 `hcloud ELB ListListeners/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListListeners/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": "value",
    "connection_limit": 1,
    "default_pool_id": "value",
    "default_tls_container_ref": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "http2_enable": true,
    "id": "value",
    "limit": 1,
    "loadbalancer_id": "value",
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "protocol": "value",
    "protocol_port": 1,
    "tls_ciphers_policy": "value",
    "tls_container_id": "value"
  }
}
```

```bash
hcloud ELB ListListeners/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listeners.[N].id
    string    监听器ID
  listeners.[N].tenant_id
    string    监听器所在的项目ID。
  listeners.[N].name
    string    监听器名称。
  listeners.[N].description
    string    监听器的描述信息
  listeners.[N].admin_state_up
    boolean    监听器的管理状态。只支持设定为true，该字段的值无实际意义。
  listeners.[N].loadbalancers.[N].id
    string    资源ID
  listeners.[N].connection_limit
    integer    监听器的最大连接数。该字段为预留字段，暂未启用。默认为-1。
  listeners.[N].http2_enable
    boolean    HTTP2功能的开启状态。该字段只有当监听器的协议是TERMINATED_HTTPS时生效。
  listeners.[N].protocol
    string    监听器的监听协议
  listeners.[N].protocol_port
    integer    监听器的监听端口。
  listeners.[N].default_pool_id
    string    监听器的默认后端云服务器组ID。当请求没有匹配的转发策略时，转发到默认后端云服务器上处理。
  listeners.[N].default_tls_container_ref
    string    监听器使用的服务器证书ID。
  listeners.[N].client_ca_tls_container_ref
    string    监听器使用的CA证书ID。
  listeners.[N].sni_container_refs.[N]
    array<string>    监听器使用的SNI证书（带域名的服务器证书）ID的列表。
  listeners.[N].tags.[N]
    array<string>    监听器的标签。
  listeners.[N].created_at
    string    监听器的创建时间。
  listeners.[N].updated_at
    string    监听器的更新时间。
  listeners.[N].insert_headers.X-Forwarded-ELB-IP
    boolean    负载均衡器弹性公网IP透传开关。
  listeners.[N].insert_headers.X-Forwarded-Host
    boolean    X-Forwarded-Host设为true可以将客户请求头的第一个X-Forwarded-Host设置为请求头的Host带到后端云服务器。
  listeners.[N].project_id
    string    监听器所在的项目ID。
  listeners.[N].tls_ciphers_policy
    string    监听器使用的安全策略，仅对TERMINATED_HTTPS协议类型的监听器有效，且默认值为tls-1-0。
    
    取值包括：tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict多种安全策略
  listeners.[N].protection_status
    string    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  listeners.[N].protection_reason
    string    设置保护的原因。
    >仅当protection_status为consoleProtection时有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "listeners": [
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": null,
      "connection_limit": -1,
      "created_at": "2018-11-29T13:56:21",
      "default_pool_id": "2f6895be-019b-4c82-9b53-c4a2ac009e20",
      "default_tls_container_ref": null,
      "description": "",
      "http2_enable": false,
      "id": "5c63d176-444f-4c75-9cfe-bcb8a05a845c",
      "insert_headers": null,
      "loadbalancers": [
        {
          "id": "c1127125-64a9-4394-a08a-ef3be8f7ef9c"
        }
      ],
      "name": "listener-tvp8",
      "project_id": "601240b9c5c94059b63d484c92cfe308",
      "protection_reason": null,
      "protection_status": null,
      "protocol": "UDP",
      "protocol_port": 64809,
      "sni_container_refs": [],
      "tags": [],
      "tenant_id": "601240b9c5c94059b63d484c92cfe308",
      "updated_at": "2018-11-29T13:56:22"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
