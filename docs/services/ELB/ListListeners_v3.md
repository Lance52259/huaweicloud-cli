# ListListeners

查询监听器列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/listeners`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    **参数解释**：监听器的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --client_ca_tls_container_ref
    optional    array<string>    query    **参数解释**：监听器的CA证书ID。
    支持多值查询，查询条件格式：
    *client_ca_tls_container_ref=xxx&client_ca_tls_container_ref=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --client_timeout
    optional    array<integer>    query    **参数解释**：等待客户端请求超时时间，包括两种情况：
    - 读取整个客户端请求头的超时时长：如果客户端未在超时时长内发送完整个请求头，则请求将被中断
    - 两个连续body体的数据包到达LB的时间间隔，超出client_timeout将会断开连接。
    支持多值查询，查询条件格式：*client_timeout=xxx&client_timeout=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --connection_limit
    optional    array<integer>    query    **参数解释**：监听器的最大连接数。
    支持多值查询，查询条件格式：*connection_limit=xxx&connection_limit=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --default_pool_id
    optional    array<string>    query    **参数解释**：监听器的默认后端服务器组ID。当请求没有匹配的转发策略时，转发到默认后端服务器组上处理。
    支持多值查询，查询条件格式：*default_pool_id=xxx&default_pool_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --default_tls_container_ref
    optional    array<string>    query    **参数解释**：监听器的服务器证书ID。
    支持多值查询，查询条件格式：
    *default_tls_container_ref=xxx&default_tls_container_ref=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：监听器的描述信息。
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enable_member_retry
    optional    boolean    query    **参数解释**：是否开启后端服务器的重试。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 不开启。
    
    **默认取值**：不涉及
  --enhance_l7policy_enable
    optional    boolean    query    **参数解释**：是否开启高级转发策略功能。开启高级转发策略后，支持更灵活的转发策略和转发规则设置。
    
    **约束限制**：不涉及
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：不涉及
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:listeners:list权限。
    如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --http2_enable
    optional    boolean    query    **参数解释**：客户端与LB之间的HTTPS请求的HTTP2功能的开启状态。
    开启后，可提升客户端与LB间的访问性能，但LB与后端服务器间仍采用HTTP1.X协议。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 不开启。
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --id
    optional    array<string>    query    **参数解释**：监听器ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --include_recycle_bin
    optional    boolean    query    **参数解释**：查询结果是否包含回收站负载均衡器的监听器
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true ：包含回收站elb的监听器。
    - false：不包含回收站elb的监听器。
    
    **默认取值**：不涉及
  --keepalive_timeout
    optional    array<integer>    query    **参数解释**：客户端连接空闲超时时间。在超过keepalive_timeout时长一直没有请求，负载均衡会暂时中断当前连接，直到下一次请求时重新建立新的连接。
    支持多值查询，查询条件格式：*keepalive_timeout=xxx&keepalive_timeout=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --loadbalancer_id
    optional    array<string>    query    **参数解释**：监听器所属的负载均衡器ID。
    支持多值查询，查询条件格式：*loadbalancer_id=xxx&loadbalancer_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_address
    optional    array<string>    query    **参数解释**：后端服务器的IP地址。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_address=xxx&member_address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_device_id
    optional    array<string>    query    **参数解释**：后端服务器对应的弹性云服务器的ID。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_device_id=xxx&member_device_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_instance_id
    optional    array<string>    query    **参数解释**：后端服务器ID。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_instance_id=xxx&member_instance_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_timeout
    optional    array<integer>    query    **参数解释**：等待后端服务器响应超时时间。请求转发后端服务器后，在等待超时member_timeout时长没有响应，负载均衡将终止等待，并返回HTTP504错误码。
    支持多值查询，查询条件格式：*member_timeout=xxx&member_timeout=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：监听器名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --nat64_enable
    optional    boolean    query    **参数解释**：是否开启nat64地址转换功能。
    
    **约束限制**：不涉及
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --protection_status
    optional    array<string>    query    **参数解释**：修改保护状态。
    支持多值查询，查询条件格式：*protection_status=xxx&protection_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
    
    **默认取值**：不涉及
  --protocol
    optional    array<string>    query    **参数解释**：监听器的监听协议。
    支持多值查询，查询条件格式：*protocol=xxx&protocol=xxx*。
    
    **约束限制**：不涉及
    
    [**取值范围**：TCP、UDP、HTTP、HTTPS、TERMINATED_HTTPS、QUIC、TLS、IP。IP为网关型LB上的监听器独有的协议。
    说明：TERMINATED_HTTPS为共享型LB上的监听器独有的协议。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,srg,fcs,dt)
    
    [**取值范围**：TCP、UDP、HTTP、HTTPS。](tag:hcso_dt)
    [**取值范围**：TCP、UDP、IP、HTTP、HTTPS。IP为网关型LB上的监听器独有的协议。](tag:hws_eu)
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --protocol_port
    optional    array<string>    query    **参数解释**：监听器的前端监听端口。
    支持多值查询，查询条件格式：*protocol_port=xxx&protocol_port=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --proxy_protocol_enable
    optional    boolean    query    **参数解释**：是否开启proxy_protocol。
    
    **约束限制**：不涉及
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：不涉及
  --ssl_early_data_enable
    optional    boolean    query    **参数解释**：是否开启监听器0-RTT功能。
    
    **约束限制**：不涉及
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：不涉及
  --tls_ciphers_policy
    optional    array<string>    query    **参数解释**：监听器使用的安全策略。
    支持多值查询，查询条件格式：*tls_ciphers_policy=xxx&tls_ciphers_policy=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --transparent_client_ip_enable
    optional    boolean    query    **参数解释**：是否开启后客户端IP地址将透传到后端服务器。
    [仅作用于共享型LB的TCP/UDP监听器。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **约束限制**：不涉及
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListListeners/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListListeners/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": [
      "value1"
    ],
    "client_timeout": [
      "value1"
    ],
    "connection_limit": [
      "value1"
    ],
    "default_pool_id": [
      "value1"
    ],
    "default_tls_container_ref": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enable_member_retry": true,
    "enhance_l7policy_enable": true,
    "enterprise_project_id": [
      "value1"
    ],
    "http2_enable": true,
    "id": [
      "value1"
    ],
    "include_recycle_bin": true,
    "keepalive_timeout": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_device_id": [
      "value1"
    ],
    "member_instance_id": [
      "value1"
    ],
    "member_timeout": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "nat64_enable": true,
    "page_reverse": true,
    "protection_status": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "protocol_port": [
      "value1"
    ],
    "proxy_protocol_enable": true,
    "ssl_early_data_enable": true,
    "tls_ciphers_policy": [
      "value1"
    ],
    "transparent_client_ip_enable": true
  }
}
```

```bash
hcloud ELB ListListeners/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  listeners.[N].admin_state_up
    boolean    **参数解释**：监听器的管理状态。
    
    **取值范围**：true
  listeners.[N].client_ca_tls_container_ref
    string    **参数解释**：监听器使用的CA证书ID。当且仅当type=client时，才会使用该字段对应的证书。
    
    **取值范围**：不涉及
  listeners.[N].connection_limit
    integer    **参数解释**：监听器的最大连接数。
    
    **取值范围**：大于等于-1的整数。
  listeners.[N].created_at
    string    **参数解释**：监听器的创建时间。
    
    **取值范围**：不涉及
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如：2021-07-30T12:03:44Z
  listeners.[N].default_pool_id
    string    **参数解释**：监听器的默认后端服务器组ID。当请求没有匹配的转发策略时，转发到默认后端服务器组上处理。
    
    **取值范围**：不涉及
  listeners.[N].default_tls_container_ref
    string    **参数解释**：监听器使用的服务器证书ID。
    
    **取值范围**：不涉及
  listeners.[N].description
    string    **参数解释**：监听器的描述信息。
    
    **取值范围**：不涉及
  listeners.[N].http2_enable
    boolean    **参数解释**：客户端与LB之间的HTTPS请求的HTTP2功能的开启状态。
    开启后，可提升客户端与LB间的访问性能，但LB与后端服务器间仍采用HTTP1.X协议。
    
    **取值范围**：不涉及
  listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  listeners.[N].insert_headers.X-Forwarded-ELB-IP
    boolean    **参数解释**：X-Forwarded-ELB-IP设为true可以将ELB实例的eip地址从报文的http头中带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-Port
    boolean    **参数解释**：X-Forwarded-Port设为true可以将ELB实例的监听端口从报文的http头中带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-For-Port
    boolean    **参数解释**：X-Forwarded-For-Port设为true可以将客户端的源端口从报文的http头中带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-Host
    boolean    **参数解释**：X-Forwarded-Host设为true可以将客户请求头的X-Forwarded-Host设置为请求头的Host带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-Proto
    boolean    **参数解释**：X-Forwarded-Proto设为true可以将负载均衡器实例的监听协议通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Real-IP
    boolean    **参数解释**：X-Real-IP设为true可以将客户端的IP通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-ELB-ID
    boolean    **参数解释**：X-Forwarded-ELB-ID设为true可以将负载均衡器实例的ID通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Nuwa-Trace
    boolean    **参数解释**：X-Nuwa-Trace设为true可以将时间戳通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-TLS-Certificate-ID
    boolean    **参数解释**：X-Forwarded-TLS-Certificate-ID设为true可以将负载均衡器实例的证书ID通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-TLS-Protocol
    boolean    **参数解释**：X-Forwarded-TLS-Protocol设为true可以将负载均衡器实例的算法协议通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-TLS-Cipher
    boolean    **参数解释**：X-Forwarded-TLS-Cipher设为true可以将负载均衡器实例的算法套件通过报文的http头带到后端服务器。
  listeners.[N].insert_headers.X-Forwarded-TLS-Protocol-alias
    string    **参数解释**：自定义X-Forwarded-TLS-Protocol头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Protocol 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-TLS-Cipher-alias
    string    **参数解释**：自定义X-Forwarded-TLS-Cipher头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Cipher 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-For-Processing-Mode
    string    **参数解释**：处理X-Forwarded-For头字段的模式：
    配置 append，将请求发送至后端服务之前把最后一跳 IP 加入X-Forwarded-For头字段；
    配置 remove，请求发送至后端服务之前删除X-Forwarded-For标头，无论请求是否携带X-Forwarded-For头字段；
    配置preserve，保留请求中已有的X-Forwarded-For标头；
    
    **约束限制**：仅HTTP、HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段；
    
    **取值范围**：append、remove、preserve
    
    **默认取值**：append
  listeners.[N].insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-subjectdn头字段获取访问负载均衡实例客户端证书的所有者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-subjectdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-subjectdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-issuerdn头字段获取访问负载均衡实例客户端证书的发行者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-issuerdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-issuerdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-fingerprint头字段获取访问负载均衡实例客户端证书的指纹取值。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-fingerprint头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-fingerprint-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-clientverify-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-clientverify头字段获取对访问负载均衡实例客户端证书的校验结果。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-clientverify-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-clientverify头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-clientverify-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-serialnumber 头字段获取客户端证书的序列号信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-serialnumber头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-serialnumber-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert 头字段获取客户端证书的内容。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-ciphers-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-ciphers 头字段获取客户端支持的TLS加密套件。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-ciphers-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-ciphers头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-ciphers-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Clientcert-end-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-end 头字段获取客户端证书的结束日期。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Clientcert-end-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-end头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-end-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Alpn-Protocol 头字段获取客户端和服务器之间ALPN（Application-Layer Protocol Negotiation）协商的应用层协议。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Alpn-Protocol头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Alpn-Protocol-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Tls-Sni-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Sni 头字段获取客户端访问的sni证书的域名。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Tls-Sni-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Sni头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Sni-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja3-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Ja3头字段获取访问负载均衡实例客户端的ja3指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja3-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Ja3头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja3-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja4-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Ja4头字段获取访问负载均衡实例客户端的ja4指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja4-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Ja4头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja4-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listeners.[N].loadbalancers.[N].id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  listeners.[N].name
    string    **参数解释**：监听器的名称。若名称为空，则在控制台的监听器列表无法选择并查看监听器详情。
    
    **取值范围**：不涉及
  listeners.[N].project_id
    string    **参数解释**：监听器所在的项目ID。
    
    **取值范围**：不涉及
  listeners.[N].enterprise_project_id
    string    **参数解释**：企业项目ID。
    
    **取值范围**：不涉及
  listeners.[N].protocol
    string    **参数解释**：监听器的监听协议。
    
    [**取值范围**：TCP、UDP、HTTP、HTTPS、TERMINATED_HTTPS、QUIC、TLS、IP。IP为网关型LB上的监听器独有的协议。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    [**取值范围**：TCP、UDP、HTTP、HTTPS。](tag:hcso_dt)
    [**取值范围**：TCP、UDP、IP、HTTP、HTTPS。IP为网关型LB上的监听器独有的协议。](tag:hws_eu)
  listeners.[N].protocol_port
    integer    **参数解释**：监听器的监听端口。
    
    **取值范围**：不涉及
  listeners.[N].sni_container_refs.[N]
    array<string>    **参数解释**：监听器使用的SNI证书（带域名的服务器证书）ID列表。
    
    **取值范围**：不涉及
  listeners.[N].sni_match_algo
    string    **参数解释**：监听器使用的SNI证书泛域名匹配方式。
    
    **取值范围**：longest_suffix表示最长尾缀匹配；wildcard表示标准域名分级匹配。
  listeners.[N].tags.[N].key
    string    **参数解释**：标签键。
    
    **取值范围**：不涉及
  listeners.[N].tags.[N].value
    string    **参数解释**：标签值。
    
    **取值范围**：不涉及
  listeners.[N].updated_at
    string    **参数解释**：监听器的更新时间。
    
    **取值范围**：
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如：2021-07-30T12:03:44Z
  listeners.[N].tls_ciphers_policy
    string    **参数解释**：监听器使用的安全策略。
    
    [**取值范围**：tls-1-0-inherit、tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict、tls-1-2-fs、tls-1-0-with-1-3、tls-1-2-fs-with-1-3、hybrid-policy-1-0、tls-1-2-strict-no-cbc，默认：tls-1-2。](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**取值范围**：tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict，默认：tls-1-2。](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [不支持tls1.3协议的套件。](tag:tm,hws_eu,g42,hk_g42)
  listeners.[N].security_policy_id
    string    **参数解释**：自定义安全策略的ID。
    
    **取值范围**：不涉及
  listeners.[N].enable_member_retry
    boolean    **参数解释**：是否开启后端服务器的重试。
    
    **取值范围**：true 开启重试，false 不开启重试。
  listeners.[N].keepalive_timeout
    integer    **参数解释**：客户端连接空闲超时时间。在超过keepalive_timeout时长一直没有请求，负载均衡会暂时中断当前连接，直到下一次请求时重新建立新的连接。
    
    **取值范围**：
    - TCP、UDP和IP监听器：10-4000s，默认值为300s。
    - HTTP、HTTPS和TERMINATED_HTTPS监听器：0-4000s，默认值为60s。
  listeners.[N].client_timeout
    integer    **参数解释**：等待客户端请求超时时间，包括两种情况：
    - 读取整个客户端请求头的超时时长：如果客户端未在超时时长内发送完整个请求头，则请求将被中断
    - 两个连续body体的数据包到达LB的时间间隔，超出client_timeout将会断开连接。
    
    **取值范围**：1-300，单位：秒。
  listeners.[N].member_timeout
    integer    **参数解释**：等待后端服务器响应超时时间。请求转发后端服务器后，在等待超时member_timeout时长没有响应，负载均衡将终止等待，并返回HTTP504错误码。
    
    **取值范围**：1-300，单位：秒。
  listeners.[N].ipgroup.ipgroup_id
    string    **参数解释**：监听器关联的访问控制组的ID。
    关联多个IP地址组时ID使用逗号分隔。
    
    **取值范围**：不涉及
  listeners.[N].ipgroup.enable_ipgroup
    boolean    **参数解释**：访问控制组的状态。
    开启访问控制的监听器，允许直接删除。
    
    **取值范围**：
    - true:开启访问控制。
    - false：关闭访问控制。
  listeners.[N].ipgroup.type
    string    **参数解释**：访问控制组的类型。
    
    **取值范围**：
    - white:白名单，只允许指定ip访问。
    - black:黑名单，不允许指定ip访问。
  listeners.[N].transparent_client_ip_enable
    boolean    **参数解释**：是否透传客户端IP地址。开启后客户端IP地址将透传到后端服务器。
    [仅作用于共享型LB的TCP/UDP监听器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **取值范围**：
    - 共享型LB的TCP/UDP监听器可设置为true或false，不传默认为false。
    - 共享型LB的HTTP/HTTPS监听器只支持设置为true，不传默认为true。
    - 独享型负载均衡器所有协议的监听器只支持设置为true，不传默认为true。
  listeners.[N].proxy_protocol_enable
    boolean    **参数解释**：是否开启proxy_protocol。仅TLS监听器可指定，其他协议的监听器该字段不生效，proxy_protocol不开启。
    
    **取值范围**：true 开启，false 不开启。
  listeners.[N].enhance_l7policy_enable
    boolean    **参数解释**：是否开启高级转发策略功能。开启高级转发策略后，支持更灵活的转发策略和转发规则设置。
    开启后支持如下场景：
    - 转发策略的action字段支持指定为REDIRECT_TO_URL、FIXED_RESPONSE，即支持URL重定向和响应固定的内容给客户端。
    - 转发策略支持指定priority、redirect_url_config、fixed_response_config字段。
    - 转发规则rule的type可以指定METHOD, HEADER, QUERY_STRING, SOURCE_IP这几种取值。
    - 转发规则rule的type为HOST_NAME时，转发规则rule的value支持通配符*。
    - 转发规则支持指定conditions字段。
    
    **取值范围**：true开启，false不开启。
  listeners.[N].quic_config.quic_listener_id
    string    **参数解释**：监听器关联的QUIC监听器ID。
    
    **取值范围**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listeners.[N].quic_config.enable_quic_upgrade
    boolean    **参数解释**：QUIC升级的开启状态。开启HTTPS监听器升级QUIC监听器能力。
    
    **取值范围**：
    - true:开启QUIC升级。
    - false：关闭QUIC升级。
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listeners.[N].protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
  listeners.[N].protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  listeners.[N].gzip_enable
    boolean    **参数解释**：ELB是否开启gzip压缩。
    
    **取值范围**：true开启，false不开启。
  listeners.[N].port_ranges.[N].start_port
    integer    **参数解释**：起始端口。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  listeners.[N].port_ranges.[N].end_port
    integer    **参数解释**：结束端口。
    
    **约束限制**：大于等于起始端口。
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  listeners.[N].ssl_early_data_enable
    boolean    **参数解释**：监听器0-RTT能力开关
    
    **约束限制**：仅HTTPS类型监听器支持配置，需要依赖TLSv1.3安全策略协议。
  listeners.[N].cps
    integer    **参数解释**：监听器新建限速。当该限速值大于LB的限速值时，以LB的限速值生效。
    
    **取值范围**：0-1000000
  listeners.[N].connection
    integer    **参数解释**：监听器并发限速。当该限速值大于LB的限速值时，以LB的限速值生效。
    
    **取值范围**：0-1000000
  listeners.[N].nat64_enable
    boolean    **参数解释**：监听器地址转换能力开关，可以实现客户端通过访问LB的IPv4或者IPv6地址，来访问IPv4后端和IPv6后端。
    
    **取值范围**：
    - true：开启地址转换功能。
    - false：关闭地址转换功能。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "listeners": [
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": null,
      "client_timeout": null,
      "connection_limit": -1,
      "created_at": "2019-04-02T00:12:32Z",
      "default_pool_id": null,
      "default_tls_container_ref": null,
      "description": "My listener update.",
      "http2_enable": true,
      "id": "0b11747a-b139-492f-9692-2df0b1c87193",
      "insert_headers": {
        "X-Forwarded-ELB-IP": true
      },
      "ipgroup": null,
      "keepalive_timeout": 300,
      "loadbalancers": [
        {
          "id": "098b2f68-af1c-41a9-8efd-69958722af62"
        }
      ],
      "member_timeout": null,
      "name": "My listener",
      "nat64_enable": false,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol": "TCP",
      "protocol_port": 80,
      "quic_config": null,
      "sni_container_refs": [],
      "tags": [],
      "tls_ciphers_policy": "tls-1-2",
      "transparent_client_ip_enable": false,
      "updated_at": "2019-04-02T17:43:46Z"
    },
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "7875ccb4c6b44cdb90ab2ab89892ab71",
      "client_timeout": 60,
      "connection_limit": -1,
      "created_at": "2019-03-22T23:37:14Z",
      "default_pool_id": "5e7e0175-d5d5-4f37-bfba-88a9524ad20b",
      "default_tls_container_ref": "ad9b123e858d4652b80e89b9941e49a4",
      "description": null,
      "http2_enable": false,
      "id": "0b455839-3ea7-4bac-ad26-35bf22f96ea4",
      "insert_headers": {
        "X-Forwarded-ELB-IP": true
      },
      "ipgroup": null,
      "keepalive_timeout": 15,
      "loadbalancers": [
        {
          "id": "309a0f61-0b62-45f2-97d1-742f3434338e"
        }
      ],
      "member_timeout": 60,
      "name": "listener-test",
      "nat64_enable": false,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol": "TERMINATED_HTTPS",
      "protocol_port": 86,
      "quic_config": null,
      "sni_container_refs": [
        "7f41c96223d34ebaa3c8e836b6625ec0"
      ],
      "tags": [],
      "tls_ciphers_policy": "tls-1-2",
      "transparent_client_ip_enable": false,
      "updated_at": "2019-03-22T23:37:14Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "0b455839-3ea7-4bac-ad26-35bf22f96ea4",
    "previous_marker": "0b11747a-b139-492f-9692-2df0b1c87193"
  },
  "request_id": "774640ee-6863-4de3-8156-aff16f51a087"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
