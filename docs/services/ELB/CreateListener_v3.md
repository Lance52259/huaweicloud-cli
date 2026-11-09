# CreateListener

创建监听器。支持通过该接口创建独享型及共享型ELB实例下的监听器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/listeners`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener.loadbalancer_id
    required    string    body    **参数解释**：监听器所属的负载均衡器的ID。
    
    **约束限制**：一个监听器只支持关联到一个负载均衡器。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.protocol
    required    string    body    **参数解释**：监听器的监听协议。
    
    [**约束限制**：
    - 共享型LB上的HTTPS监听器只支持设置为TERMINATED_HTTPS。传入HTTPS将会自动转为TERMINATED_HTTPS。
    - 独享型LB上的HTTPS监听器只支持设置为HTTPS，传入TERMINATED_HTTPS将会自动转为HTTPS。
    
    **取值范围**：TCP、UDP、HTTP、HTTPS、TERMINATED_HTTPS、QUIC、TLS、IP。IP为网关型LB上的监听器独有的协议。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    [**约束限制**：不涉及
    
    **取值范围**：TCP、UDP、HTTP、HTTPS。](tag:hcso_dt)
    [**约束限制**：不涉及
    
    **取值范围**：TCP、UDP、IP、HTTP、HTTPS。IP为网关型LB上的监听器独有的协议。](tag:hws_eu)
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.admin_state_up
    optional    boolean    body    **参数解释**：监听器的管理状态。
    
    **约束限制**：只支持设置为true。
    
    **取值范围**：true 表示监听器正常使用中。
    
    **默认取值**：true
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --listener.client_ca_tls_container_ref
    optional    string    body    **参数解释**：监听器使用的CA证书ID。
    
    **约束限制**：
    - 对应证书的type必须是client类型。
    - 仅TLS和HTTPS协议监听器支持该字段。
    - 开启双向认证需要同时传入client_ca_tls_container_ref和default_tls_container_ref。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.client_timeout
    optional    integer    body    **参数解释**：等待客户端请求超时时间，包括两种情况：
    - 读取整个客户端请求头的超时时长：如果客户端未在超时时长内发送完整个请求头，则请求将被中断
    - 两个连续body体的数据包到达LB的时间间隔，超出client_timeout将会断开连接。
    
    **约束限制**：仅协议为HTTP/HTTPS的监听器支持该字段。
    
    **取值范围**： 1-300s
    
    **默认取值**：60s
  --listener.connection
    optional    integer    body    **参数解释**：监听器并发限速
    
    **约束限制**：当该限速值大于LB的限速值时，以LB的限速值生效
    
    **取值范围**：0-1000000
    
    **默认取值**：0，表示不限速。
  --listener.cps
    optional    integer    body    **参数解释**：监听器新建限速。
    
    **约束限制**：当该限速值大于LB的限速值时，以LB的限速值生效
    
    **取值范围**：0-1000000
    
    **默认取值**：0，表示不限速。
  --listener.default_pool_id
    optional    string    body    **参数解释**：监听器默认的后端服务器组ID。当请求没有匹配的转发策略时，转发到默认后端服务器组上处理。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.default_tls_container_ref
    optional    string    body    **参数解释**：监听器使用的服务器证书ID。
    
    **约束限制**：
    - 对应证书的type必须是server类型。
    - 当监听器协议为HTTPS、TLS或QUIC时，该字段必传。
    - 开启双向认证需要同时传入client_ca_tls_container_ref和default_tls_container_ref。开启单向认证时，只需要传入default_tls_container_ref。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.description
    optional    string    body    **参数解释**：监听器的描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.enable_member_retry
    optional    boolean    body    **参数解释**：是否开启后端服务器的重试。
    
    [**约束限制**：
    - 若关联是共享型LB，仅在protocol为HTTP、TERMINATED_HTTPS时才能传入该字段。
    - 若关联是独享型LB，仅在protocol为HTTP、HTTPS和QUIC时才能传入该字段。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**约束限制**：
    - 仅在protocol为HTTP、HTTPS时才能传入该字段。](tag:hws_eu,hcso_dt)
    
    **取值范围**：true 开启重试，false 不开启重试。
    
    **默认取值**：true
    
    [不支持QUIC。](tag:tm,dt)
  --listener.enhance_l7policy_enable
    optional    boolean    body    **参数解释**：是否开启高级转发策略功能。开启高级转发策略后，支持更灵活的转发策略和转发规则设置。
    开启后支持如下场景：
    - 转发策略的action字段支持指定为REDIRECT_TO_URL,FIXED_RESPONSE，即支持URL重定向和响应固定的内容给客户端。
    - 转发策略支持指定priority、redirect_url_config、fixed_response_config字段。
    - 转发规则rule的type可以指定METHOD, HEADER, QUERY_STRING, SOURCE_IP这几种取值。
    - 转发规则rule的type为HOST_NAME时，转发规则rule的value支持通配符*。
    - 转发规则支持指定conditions字段。
    
    **约束限制**：
    - 开启后不支持关闭。
    - 开启高级转发策略后，监听器关联的转发策略的匹配优先级由转发策略的priority字段来决定，不再自动排序。具体说明详见转发策略的priority字段的说明。
    
    **取值范围**：true开启，false不开启。
    
    **默认取值**：false。[西南-贵阳一和华南-广州局点，该配置默认true。](tag:hws)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --listener.gzip_enable
    optional    boolean    body    **参数解释**：ELB是否开启gzip压缩。
    
    [**约束限制**：仅HTTP/HTTPS类型监听器支持配置。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
    [**约束限制**：仅HTTP/HTTPS/QUIC类型监听器支持配置。](tag:hws,hws_hk,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,ocb,ctc,cmcc,ct,sbc,hws_ocb,hk_sbc)
    
    **取值范围**：true 开启，false 不开启。
    
    **默认取值**：false
  --listener.http2_enable
    optional    boolean    body    **参数解释**：客户端与LB之间的HTTPS请求的HTTP2功能的开启状态。
    开启后，可提升客户端与LB间的访问性能，但LB与后端服务器间仍采用HTTP1.X协议。
    
    **约束限制**：
    - 仅HTTPS协议监听器有效。
    - QUIC监听器不能设置该字段，固定返回为true。
    - 其他协议的监听器可设置该字段但无效，无论取值如何都不影响监听器正常运行。
    
    **取值范围**：
    - true：开启
    - false：不开启
    
    **默认取值**：false
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.id
    optional    string    body    **参数解释**：监听器ID（UUID）。
    
    **约束限制**：不支持该字段，请勿使用。
  --listener.insert_headers.X-Forwarded-Clientcert-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-ciphers-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-ciphers头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-ciphers-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-ciphers-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-ciphers 头字段获取客户端支持的TLS加密套件。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-clientverify-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-clientverify头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-clientverify-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-clientverify-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-clientverify头字段获取对访问负载均衡实例客户端证书的校验结果。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert 头字段获取客户端证书的内容。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-end-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-end头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-end-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-end-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-end 头字段获取客户端证书的结束日期。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-fingerprint头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-fingerprint-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-fingerprint头字段获取访问负载均衡实例客户端证书的指纹取值。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-issuerdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-issuerdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-issuerdn头字段获取访问负载均衡实例客户端证书的发行者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-serialnumber头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-serialnumber-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-serialnumber 头字段获取客户端证书的序列号信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Clientcert-subjectdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-subjectdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Clientcert-subjectdn头字段获取访问负载均衡实例客户端证书的所有者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-ELB-ID
    optional    boolean    body    **参数解释**：X-Forwarded-ELB-ID设为true可以将负载均衡器实例的ID通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Forwarded-ELB-IP
    optional    boolean    body    **参数解释**：X-Forwarded-ELB-IP设为true可以将ELB实例的eip地址从报文的http头中带到后端服务器。
  --listener.insert_headers.X-Forwarded-For-Port
    optional    boolean    body    **参数解释**：X-Forwarded-For-Port设为true可以将客户端的源端口从报文的http头中带到后端服务器。
  --listener.insert_headers.X-Forwarded-For-Processing-Mode
    optional    string    body    **参数解释**：处理X-Forwarded-For头字段的模式：
    配置 append，将请求发送至后端服务之前把最后一跳 IP 加入X-Forwarded-For头字段；
    配置 remove，请求发送至后端服务之前删除X-Forwarded-For标头，无论请求是否携带X-Forwarded-For头字段；
    配置preserve，保留请求中已有的X-Forwarded-For标头；
    
    **约束限制**：仅HTTP、HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段；
    
    **取值范围**：append、remove、preserve
    
    **默认取值**：append
  --listener.insert_headers.X-Forwarded-Host
    optional    boolean    body    **参数解释**：X-Forwarded-Host设为true可以将客户请求头的X-Forwarded-Host设置为请求头的Host带到后端服务器。
  --listener.insert_headers.X-Forwarded-Port
    optional    boolean    body    **参数解释**：X-Forwarded-Port设为true可以将ELB实例的监听端口从报文的http头中带到后端服务器。
  --listener.insert_headers.X-Forwarded-Proto
    optional    boolean    body    **参数解释**：X-Forwarded-Proto设为true可以将负载均衡器实例的监听协议通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Forwarded-TLS-Certificate-ID
    optional    boolean    body    **参数解释**：X-Forwarded-TLS-Certificate-ID设为true可以将负载均衡器实例的证书ID通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Forwarded-TLS-Cipher
    optional    boolean    body    **参数解释**：X-Forwarded-TLS-Cipher设为true可以将负载均衡器实例的算法套件通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Forwarded-TLS-Cipher-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-TLS-Cipher头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Cipher 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-TLS-Protocol
    optional    boolean    body    **参数解释**：X-Forwarded-TLS-Protocol设为true可以将负载均衡器实例的算法协议通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Forwarded-TLS-Protocol-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-TLS-Protocol头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Protocol 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Tls-Alpn-Protocol头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Alpn-Protocol-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Tls-Alpn-Protocol 头字段获取客户端和服务器之间ALPN（Application-Layer Protocol Negotiation）协商的应用层协议。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Tls-Ja3-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Tls-Ja3头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja3-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Tls-Ja3-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Tls-Ja3头字段获取访问负载均衡实例客户端的ja3指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Tls-Ja4-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Tls-Ja4头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja4-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Tls-Ja4-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Tls-Ja4头字段获取访问负载均衡实例客户端的ja4指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Forwarded-Tls-Sni-alias
    optional    string    body    **参数解释**：自定义X-Forwarded-Tls-Sni头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Sni-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  --listener.insert_headers.X-Forwarded-Tls-Sni-enable
    optional    boolean    body    **参数解释**：是否通过X-Forwarded-Tls-Sni 头字段获取客户端访问的sni证书的域名。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  --listener.insert_headers.X-Nuwa-Trace
    optional    boolean    body    **参数解释**：X-Nuwa-Trace设为true可以将时间戳通过报文的http头带到后端服务器。
  --listener.insert_headers.X-Real-IP
    optional    boolean    body    **参数解释**：X-Real-IP设为true可以将客户端的IP通过报文的http头带到后端服务器。
  --listener.ipgroup.enable_ipgroup
    optional    boolean    body    **参数解释**：访问控制组的状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启访问控制，默认值。
    - false：关闭访问控制。
    
    **默认取值**：不涉及
  --listener.ipgroup.ipgroup_id
    optional    string    body    **参数解释**：监听器关联的访问控制组的ID。关联多个IP地址组时ID使用逗号分隔。
    
    **约束限制**：
    - 当关联的ipgroup中的ip_list为[]，且类型为白名单时，表示禁止所有ip的访问。
    - 当关联的ipgroup中的ip_list为[]，且类型为黑名单时，表示允许所有ip的访问。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.ipgroup.type
    optional    string    body    **参数解释**：访问控制组的类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - white：白名单，只允许指定ip访问。
    - black：黑名单，不允许指定ip访问。
    
    **默认取值**：white
  --listener.keepalive_timeout
    optional    integer    body    **参数解释**：客户端连接空闲超时时间。在超过keepalive_timeout时长一直没有请求，负载均衡会暂时中断当前连接，直到下一次请求时重新建立新的连接。
    
    **约束限制**：共享型实例的UDP监听器不支持此字段。
    
    **取值范围**：
    - TCP、UDP和IP监听器：10-4000s，默认值为300s。
    - HTTP、HTTPS和TERMINATED_HTTPS监听器：0-4000s，默认值为60s。
    
    **默认取值**：不涉及
  --listener.member_timeout
    optional    integer    body    **参数解释**：等待后端服务器响应超时时间。请求转发后端服务器后，在等待超时member_timeout时长没有响应，负载均衡将终止等待，并返回HTTP504错误码。
    
    **约束限制**：仅支持协议为HTTP/HTTPS的监听器。
    
    **取值范围**：1-300s
    
    **默认取值**：60s
  --listener.name
    optional    string    body    **参数解释**：监听器的名称。
    
    **约束限制**：若名称为空，则在控制台的监听器列表无法选择并查看监听器详情。
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --listener.nat64_enable
    optional    boolean    body    **参数解释**：监听器地址转换能力开关，可以实现客户端通过访问LB的IPv4或者IPv6地址，来访问IPv4后端和IPv6后端。
    
    **约束限制**：仅对于TCP、UDP协议类型的监听器生效，与transparent_client_ip_enable，获取客户端ip功能开关互斥，开启地址转换同时需要保证获取客户端ip功能关闭。
    
    **取值范围**：
    - true：开启地址转换功能
    - false：关闭地址转换功能
    
    **默认取值**：false
  --listener.port_ranges.[N].end_port
    optional    integer    body    **参数解释**：结束端口。
    
    **约束限制**：大于等于起始端口。
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  --listener.port_ranges.[N].start_port
    optional    integer    body    **参数解释**：起始端口。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  --listener.project_id
    optional    string    body    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
    
    **默认取值**：不涉及
    
    > 该字段实际无效，最终使用url中的project_id。
  --listener.protection_reason
    optional    string    body    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **约束限制**：仅当protection_status为consoleProtection时有效。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
    
    **默认取值**：不涉及
  --listener.protection_status
    optional    string    body    **参数解释**：修改保护状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
    
    **默认取值**：不涉及
  --listener.protocol_port
    optional    integer    body    **参数解释**：监听器的监听端口。
    
    **约束限制**：
    - QUIC和UDP监听器端口不能重复。
    - TCP、HTTP、HTTPS监听器之间端口不能重复。
    - 传0时表示开启监听端口范围的能力，此时全端口监听port_ranges为必填字段。
    [- 共享型LB上的HTTP和TERMINATED_HTTPS监听器不支持设置21端口。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **取值范围**：0-65535
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.proxy_protocol_enable
    optional    boolean    body    **参数解释**：是否开启proxy_protocol。
    
    **约束限制**：仅TLS监听器可指定，其他协议的监听器该字段不生效，proxy_protocol不开启。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener.quic_config.enable_quic_upgrade
    optional    boolean    body    **参数解释**：QUIC升级的开启状态。 开启HTTPS监听器升级QUIC监听器能力。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true:开启QUIC升级。
    - false：关闭QUIC升级。
    
    **默认取值**：false
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.quic_config.quic_listener_id
    optional    string    body    **参数解释**：监听器关联的QUIC监听器ID。
    
    **约束限制**：指定的listener id必须已存在，且协议类型为QUIC，不能指定为null，否则与enable_quic_upgrade冲突。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.security_policy_id
    optional    string    body    **参数解释**：自定义安全策略的ID。
    
    [**约束限制**：
    - 仅对HTTPS协议类型的监听器且关联LB为独享型时有效。
    - QUIC监听器不支持该字段。
    - 若同时设置了security_policy_id和tls_ciphers_policy，则仅security_policy_id生效。
    - 加密套件的优先顺序为ecc套件、rsa套件、tls1.3协议的套件（既支持ecc又支持rsa）](tag:hws,hws_hk,hws_eu,g42,hk_g42,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**约束限制**：
    - 仅对HTTPS协议类型的监听器有效](tag:hcso_dt)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持tls1.3协议的套件。](tag:tm,hws_eu,g42,hk_g42)
    
    [不支持QUIC。](tag:tm,dt)
  --listener.sni_container_refs.[N]
    optional    array<string>    body    **参数解释**：监听器使用的SNI证书（带域名的服务器证书）ID列表。
    
    **约束限制**：
    - QUIC监听器仅支持RSA证书。
    - 列表对应的所有SNI证书的域名不允许存在重复。
    - 列表对应的所有SNI证书的域名总数不超过200。
    
    **取值范围**：0-50个。
    
    **默认取值**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.sni_match_algo
    optional    string    body    **参数解释**：监听器使用的SNI证书泛域名匹配方式。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - longest_suffix 表示最长尾缀匹配。
    - wildcard 表示标准域名分级匹配。
    
    **默认取值**：wildcard。
  --listener.ssl_early_data_enable
    optional    boolean    body    **参数解释**：监听器0-RTT能力开关。
    
    **约束限制**：仅HTTPS类型监听器支持配置，需要依赖TLSv1.3安全策略协议。开启 ssl_early_data 后，有重放攻击的风险，请谨慎开启。
    
    **取值范围**：true，false
    
    **默认取值**：false
  --listener.tags.[N].key
    optional    string    body    **参数解释**：标签键。
    
    **取值范围**：不涉及
  --listener.tags.[N].value
    optional    string    body    **参数解释**：标签值。
    
    **取值范围**：不涉及
  --listener.tls_ciphers_policy
    optional    string    body    **参数解释**：监听器使用的安全策略。
    
    [**约束限制**：
    - 仅对HTTPS协议类型的监听器且关联LB为独享型时有效。
    - QUIC监听器不支持该字段。
    - 若同时设置了security_policy_id和tls_ciphers_policy，则仅security_policy_id生效。
    - 加密套件的优先顺序为ecc套件、rsa套件、tls1.3协议的套件（既支持ecc又支持rsa）
    ](tag:hws,hws_hk,hws_eu,g42,hk_g42,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**约束限制**：
    - 仅对HTTPS协议类型的监听器有效](tag:hcso_dt)
    
    [**取值范围**：tls-1-0-inherit、tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict、tls-1-2-fs、tls-1-0-with-1-3、tls-1-2-fs-with-1-3、hybrid-policy-1-0、tls-1-2-strict-no-cbc，默认：tls-1-2。](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**取值范围**：tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict，默认：tls-1-2。](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    **默认取值**：不涉及
    
    [不支持tls1.3协议的套件。](tag:tm,hws_eu,g42,hk_g42)
    [不支持QUIC。](tag:tm,dt)
  --listener.transparent_client_ip_enable
    optional    boolean    body    **参数解释**：是否透传客户端IP地址。开启后客户端IP地址将透传到后端服务器。
    
    [**约束限制**：
    - 仅作用于共享型LB的TCP/UDP监听器。
    - 开启特性后，ELB和后端服务器之间直接使用真实的IP访问。
    - 开启特性后，不支持同一台服务器既作为后端服务器又作为客户端的场景。
    - 开启特性后，不支持变更后端服务器规格。
    
    **取值范围**：
    - 共享型LB的TCP/UDP监听器可设置为true或false，不传默认为false。
    - 共享型LB的HTTP/HTTPS监听器只支持设置为true，不传默认为true。
    - 独享型负载均衡器所有协议的监听器只支持设置为true，不传默认为true。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**约束限制**：只设支持置为true，不传默认为true。
    
    **取值范围**：不涉及](tag:hws_eu,hcso_dt)
    
    **默认取值**：不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CreateListener/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateListener/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "listener": {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "string",
      "client_timeout": 0,
      "connection": 0,
      "cps": 0,
      "default_pool_id": "string",
      "default_tls_container_ref": "string",
      "description": "string",
      "enable_member_retry": true,
      "enhance_l7policy_enable": true,
      "gzip_enable": true,
      "http2_enable": true,
      "id": "string",
      "insert_headers": {
        "X-Forwarded-Clientcert-alias": "string",
        "X-Forwarded-Clientcert-ciphers-alias": "string",
        "X-Forwarded-Clientcert-ciphers-enable": true,
        "X-Forwarded-Clientcert-clientverify-alias": "string",
        "X-Forwarded-Clientcert-clientverify-enable": true,
        "X-Forwarded-Clientcert-enable": true,
        "X-Forwarded-Clientcert-end-alias": "string",
        "X-Forwarded-Clientcert-end-enable": true,
        "X-Forwarded-Clientcert-fingerprint-alias": "string",
        "X-Forwarded-Clientcert-fingerprint-enable": true,
        "X-Forwarded-Clientcert-issuerdn-alias": "string",
        "X-Forwarded-Clientcert-issuerdn-enable": true,
        "X-Forwarded-Clientcert-serialnumber-alias": "string",
        "X-Forwarded-Clientcert-serialnumber-enable": true,
        "X-Forwarded-Clientcert-subjectdn-alias": "string",
        "X-Forwarded-Clientcert-subjectdn-enable": true,
        "X-Forwarded-ELB-ID": true,
        "X-Forwarded-ELB-IP": true,
        "X-Forwarded-For-Port": true,
        "X-Forwarded-For-Processing-Mode": "append、remove、preserve",
        "X-Forwarded-Host": true,
        "X-Forwarded-Port": true,
        "X-Forwarded-Proto": true,
        "X-Forwarded-TLS-Certificate-ID": true,
        "X-Forwarded-TLS-Cipher": true,
        "X-Forwarded-TLS-Cipher-alias": "string",
        "X-Forwarded-TLS-Protocol": true,
        "X-Forwarded-TLS-Protocol-alias": "string",
        "X-Forwarded-Tls-Alpn-Protocol-alias": "string",
        "X-Forwarded-Tls-Alpn-Protocol-enable": true,
        "X-Forwarded-Tls-Ja3-alias": "string",
        "X-Forwarded-Tls-Ja3-enable": true,
        "X-Forwarded-Tls-Ja4-alias": "string",
        "X-Forwarded-Tls-Ja4-enable": true,
        "X-Forwarded-Tls-Sni-alias": "string",
        "X-Forwarded-Tls-Sni-enable": true,
        "X-Nuwa-Trace": true,
        "X-Real-IP": true
      },
      "ipgroup": {
        "enable_ipgroup": true,
        "ipgroup_id": "string",
        "type": "white"
      },
      "keepalive_timeout": 0,
      "loadbalancer_id": "string",
      "member_timeout": 0,
      "name": "string",
      "nat64_enable": true,
      "port_ranges": [
        {
          "end_port": 0,
          "start_port": 0
        }
      ],
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "string",
      "protocol_port": 0,
      "proxy_protocol_enable": true,
      "quic_config": {
        "enable_quic_upgrade": true,
        "quic_listener_id": "string"
      },
      "security_policy_id": "string",
      "sni_container_refs": [
        {}
      ],
      "sni_match_algo": "string",
      "ssl_early_data_enable": true,
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tls_ciphers_policy": "string",
      "transparent_client_ip_enable": true
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB CreateListener/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  listener.admin_state_up
    boolean    **参数解释**：监听器的管理状态。
    
    **取值范围**：true
  listener.client_ca_tls_container_ref
    string    **参数解释**：监听器使用的CA证书ID。当且仅当type=client时，才会使用该字段对应的证书。
    
    **取值范围**：不涉及
  listener.connection_limit
    integer    **参数解释**：监听器的最大连接数。
    
    **取值范围**：大于等于-1的整数。
  listener.created_at
    string    **参数解释**：监听器的创建时间。
    
    **取值范围**：不涉及
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如：2021-07-30T12:03:44Z
  listener.default_pool_id
    string    **参数解释**：监听器的默认后端服务器组ID。当请求没有匹配的转发策略时，转发到默认后端服务器组上处理。
    
    **取值范围**：不涉及
  listener.default_tls_container_ref
    string    **参数解释**：监听器使用的服务器证书ID。
    
    **取值范围**：不涉及
  listener.description
    string    **参数解释**：监听器的描述信息。
    
    **取值范围**：不涉及
  listener.http2_enable
    boolean    **参数解释**：客户端与LB之间的HTTPS请求的HTTP2功能的开启状态。
    开启后，可提升客户端与LB间的访问性能，但LB与后端服务器间仍采用HTTP1.X协议。
    
    **取值范围**：不涉及
  listener.id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  listener.insert_headers.X-Forwarded-ELB-IP
    boolean    **参数解释**：X-Forwarded-ELB-IP设为true可以将ELB实例的eip地址从报文的http头中带到后端服务器。
  listener.insert_headers.X-Forwarded-Port
    boolean    **参数解释**：X-Forwarded-Port设为true可以将ELB实例的监听端口从报文的http头中带到后端服务器。
  listener.insert_headers.X-Forwarded-For-Port
    boolean    **参数解释**：X-Forwarded-For-Port设为true可以将客户端的源端口从报文的http头中带到后端服务器。
  listener.insert_headers.X-Forwarded-Host
    boolean    **参数解释**：X-Forwarded-Host设为true可以将客户请求头的X-Forwarded-Host设置为请求头的Host带到后端服务器。
  listener.insert_headers.X-Forwarded-Proto
    boolean    **参数解释**：X-Forwarded-Proto设为true可以将负载均衡器实例的监听协议通过报文的http头带到后端服务器。
  listener.insert_headers.X-Real-IP
    boolean    **参数解释**：X-Real-IP设为true可以将客户端的IP通过报文的http头带到后端服务器。
  listener.insert_headers.X-Forwarded-ELB-ID
    boolean    **参数解释**：X-Forwarded-ELB-ID设为true可以将负载均衡器实例的ID通过报文的http头带到后端服务器。
  listener.insert_headers.X-Nuwa-Trace
    boolean    **参数解释**：X-Nuwa-Trace设为true可以将时间戳通过报文的http头带到后端服务器。
  listener.insert_headers.X-Forwarded-TLS-Certificate-ID
    boolean    **参数解释**：X-Forwarded-TLS-Certificate-ID设为true可以将负载均衡器实例的证书ID通过报文的http头带到后端服务器。
  listener.insert_headers.X-Forwarded-TLS-Protocol
    boolean    **参数解释**：X-Forwarded-TLS-Protocol设为true可以将负载均衡器实例的算法协议通过报文的http头带到后端服务器。
  listener.insert_headers.X-Forwarded-TLS-Cipher
    boolean    **参数解释**：X-Forwarded-TLS-Cipher设为true可以将负载均衡器实例的算法套件通过报文的http头带到后端服务器。
  listener.insert_headers.X-Forwarded-TLS-Protocol-alias
    string    **参数解释**：自定义X-Forwarded-TLS-Protocol头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Protocol 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-TLS-Cipher-alias
    string    **参数解释**：自定义X-Forwarded-TLS-Cipher头字段名称。
    
    **约束限制**：只有当 X-Forwarded-TLS-Cipher 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-For-Processing-Mode
    string    **参数解释**：处理X-Forwarded-For头字段的模式：
    配置 append，将请求发送至后端服务之前把最后一跳 IP 加入X-Forwarded-For头字段；
    配置 remove，请求发送至后端服务之前删除X-Forwarded-For标头，无论请求是否携带X-Forwarded-For头字段；
    配置preserve，保留请求中已有的X-Forwarded-For标头；
    
    **约束限制**：仅HTTP、HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段；
    
    **取值范围**：append、remove、preserve
    
    **默认取值**：append
  listener.insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-subjectdn头字段获取访问负载均衡实例客户端证书的所有者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-subjectdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-subjectdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-issuerdn头字段获取访问负载均衡实例客户端证书的发行者信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-issuerdn头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-issuerdn-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-fingerprint头字段获取访问负载均衡实例客户端证书的指纹取值。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-fingerprint头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-fingerprint-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-clientverify-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-clientverify头字段获取对访问负载均衡实例客户端证书的校验结果。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-clientverify-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-clientverify头字段名称。
    
    **约束限制**：只有当 X-Forwarded-Clientcert-clientverify-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-serialnumber 头字段获取客户端证书的序列号信息。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-serialnumber头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-serialnumber-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert 头字段获取客户端证书的内容。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-ciphers-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-ciphers 头字段获取客户端支持的TLS加密套件。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-ciphers-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-ciphers头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-ciphers-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Clientcert-end-enable
    boolean    **参数解释**：是否通过X-Forwarded-Clientcert-end 头字段获取客户端证书的结束日期。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Clientcert-end-alias
    string    **参数解释**：自定义X-Forwarded-Clientcert-end头字段名称。
    
    **约束限制**：只有当X-Forwarded-Clientcert-end-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC、TLS协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Alpn-Protocol 头字段获取客户端和服务器之间ALPN（Application-Layer Protocol Negotiation）协商的应用层协议。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Alpn-Protocol头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Alpn-Protocol-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Tls-Sni-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Sni 头字段获取客户端访问的sni证书的域名。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Tls-Sni-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Sni头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Sni-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Tls-Ja3-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Ja3头字段获取访问负载均衡实例客户端的ja3指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Tls-Ja3-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Ja3头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja3-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.insert_headers.X-Forwarded-Tls-Ja4-enable
    boolean    **参数解释**：是否通过X-Forwarded-Tls-Ja4头字段获取访问负载均衡实例客户端的ja4指纹。
    
    **约束限制**：仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段。
    
    **取值范围**：true、false
    
    **默认取值**：false
  listener.insert_headers.X-Forwarded-Tls-Ja4-alias
    string    **参数解释**：自定义X-Forwarded-Tls-Ja4头字段名称。
    
    **约束限制**：只有当X-Forwarded-Tls-Ja4-enable 的值为 true 时，此值才会生效。仅HTTPS、TERMINATED_HTTPS、QUIC协议的监听器支持该字段
    
    **取值范围**：1~40 个字符。支持字母 a~z、短划线（-）、下划线（_）和数字。
    
    **默认取值**：无
  listener.loadbalancers.[N].id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  listener.name
    string    **参数解释**：监听器的名称。若名称为空，则在控制台的监听器列表无法选择并查看监听器详情。
    
    **取值范围**：不涉及
  listener.project_id
    string    **参数解释**：监听器所在的项目ID。
    
    **取值范围**：不涉及
  listener.enterprise_project_id
    string    **参数解释**：企业项目ID。
    
    **取值范围**：不涉及
  listener.protocol
    string    **参数解释**：监听器的监听协议。
    
    [**取值范围**：TCP、UDP、HTTP、HTTPS、TERMINATED_HTTPS、QUIC、TLS、IP。IP为网关型LB上的监听器独有的协议。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    [**取值范围**：TCP、UDP、HTTP、HTTPS。](tag:hcso_dt)
    [**取值范围**：TCP、UDP、IP、HTTP、HTTPS。IP为网关型LB上的监听器独有的协议。](tag:hws_eu)
  listener.protocol_port
    integer    **参数解释**：监听器的监听端口。
    
    **取值范围**：不涉及
  listener.sni_container_refs.[N]
    array<string>    **参数解释**：监听器使用的SNI证书（带域名的服务器证书）ID列表。
    
    **取值范围**：不涉及
  listener.sni_match_algo
    string    **参数解释**：监听器使用的SNI证书泛域名匹配方式。
    
    **取值范围**：longest_suffix表示最长尾缀匹配；wildcard表示标准域名分级匹配。
  listener.tags.[N].key
    string    **参数解释**：标签键。
    
    **取值范围**：不涉及
  listener.tags.[N].value
    string    **参数解释**：标签值。
    
    **取值范围**：不涉及
  listener.updated_at
    string    **参数解释**：监听器的更新时间。
    
    **取值范围**：
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如：2021-07-30T12:03:44Z
  listener.tls_ciphers_policy
    string    **参数解释**：监听器使用的安全策略。
    
    [**取值范围**：tls-1-0-inherit、tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict、tls-1-2-fs、tls-1-0-with-1-3、tls-1-2-fs-with-1-3、hybrid-policy-1-0、tls-1-2-strict-no-cbc，默认：tls-1-2。](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**取值范围**：tls-1-0、tls-1-1、tls-1-2、tls-1-2-strict，默认：tls-1-2。](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [不支持tls1.3协议的套件。](tag:tm,hws_eu,g42,hk_g42)
  listener.security_policy_id
    string    **参数解释**：自定义安全策略的ID。
    
    **取值范围**：不涉及
  listener.enable_member_retry
    boolean    **参数解释**：是否开启后端服务器的重试。
    
    **取值范围**：true 开启重试，false 不开启重试。
  listener.keepalive_timeout
    integer    **参数解释**：客户端连接空闲超时时间。在超过keepalive_timeout时长一直没有请求，负载均衡会暂时中断当前连接，直到下一次请求时重新建立新的连接。
    
    **取值范围**：
    - TCP、UDP和IP监听器：10-4000s，默认值为300s。
    - HTTP、HTTPS和TERMINATED_HTTPS监听器：0-4000s，默认值为60s。
  listener.client_timeout
    integer    **参数解释**：等待客户端请求超时时间，包括两种情况：
    - 读取整个客户端请求头的超时时长：如果客户端未在超时时长内发送完整个请求头，则请求将被中断
    - 两个连续body体的数据包到达LB的时间间隔，超出client_timeout将会断开连接。
    
    **取值范围**：1-300，单位：秒。
  listener.member_timeout
    integer    **参数解释**：等待后端服务器响应超时时间。请求转发后端服务器后，在等待超时member_timeout时长没有响应，负载均衡将终止等待，并返回HTTP504错误码。
    
    **取值范围**：1-300，单位：秒。
  listener.ipgroup.ipgroup_id
    string    **参数解释**：监听器关联的访问控制组的ID。
    关联多个IP地址组时ID使用逗号分隔。
    
    **取值范围**：不涉及
  listener.ipgroup.enable_ipgroup
    boolean    **参数解释**：访问控制组的状态。
    开启访问控制的监听器，允许直接删除。
    
    **取值范围**：
    - true:开启访问控制。
    - false：关闭访问控制。
  listener.ipgroup.type
    string    **参数解释**：访问控制组的类型。
    
    **取值范围**：
    - white:白名单，只允许指定ip访问。
    - black:黑名单，不允许指定ip访问。
  listener.transparent_client_ip_enable
    boolean    **参数解释**：是否透传客户端IP地址。开启后客户端IP地址将透传到后端服务器。
    [仅作用于共享型LB的TCP/UDP监听器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **取值范围**：
    - 共享型LB的TCP/UDP监听器可设置为true或false，不传默认为false。
    - 共享型LB的HTTP/HTTPS监听器只支持设置为true，不传默认为true。
    - 独享型负载均衡器所有协议的监听器只支持设置为true，不传默认为true。
  listener.proxy_protocol_enable
    boolean    **参数解释**：是否开启proxy_protocol。仅TLS监听器可指定，其他协议的监听器该字段不生效，proxy_protocol不开启。
    
    **取值范围**：true 开启，false 不开启。
  listener.enhance_l7policy_enable
    boolean    **参数解释**：是否开启高级转发策略功能。开启高级转发策略后，支持更灵活的转发策略和转发规则设置。
    开启后支持如下场景：
    - 转发策略的action字段支持指定为REDIRECT_TO_URL、FIXED_RESPONSE，即支持URL重定向和响应固定的内容给客户端。
    - 转发策略支持指定priority、redirect_url_config、fixed_response_config字段。
    - 转发规则rule的type可以指定METHOD, HEADER, QUERY_STRING, SOURCE_IP这几种取值。
    - 转发规则rule的type为HOST_NAME时，转发规则rule的value支持通配符*。
    - 转发规则支持指定conditions字段。
    
    **取值范围**：true开启，false不开启。
  listener.quic_config.quic_listener_id
    string    **参数解释**：监听器关联的QUIC监听器ID。
    
    **取值范围**：不涉及
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listener.quic_config.enable_quic_upgrade
    boolean    **参数解释**：QUIC升级的开启状态。开启HTTPS监听器升级QUIC监听器能力。
    
    **取值范围**：
    - true:开启QUIC升级。
    - false：关闭QUIC升级。
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listener.protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
  listener.protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  listener.gzip_enable
    boolean    **参数解释**：ELB是否开启gzip压缩。
    
    **取值范围**：true开启，false不开启。
  listener.port_ranges.[N].start_port
    integer    **参数解释**：起始端口。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  listener.port_ranges.[N].end_port
    integer    **参数解释**：结束端口。
    
    **约束限制**：大于等于起始端口。
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  listener.ssl_early_data_enable
    boolean    **参数解释**：监听器0-RTT能力开关
    
    **约束限制**：仅HTTPS类型监听器支持配置，需要依赖TLSv1.3安全策略协议。
  listener.cps
    integer    **参数解释**：监听器新建限速。当该限速值大于LB的限速值时，以LB的限速值生效。
    
    **取值范围**：0-1000000
  listener.connection
    integer    **参数解释**：监听器并发限速。当该限速值大于LB的限速值时，以LB的限速值生效。
    
    **取值范围**：0-1000000
  listener.nat64_enable
    boolean    **参数解释**：监听器地址转换能力开关，可以实现客户端通过访问LB的IPv4或者IPv6地址，来访问IPv4后端和IPv6后端。
    
    **取值范围**：
    - true：开启地址转换功能。
    - false：关闭地址转换功能。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "client_timeout": null,
    "connection_limit": -1,
    "created_at": "2019-04-02T00:12:32Z",
    "default_pool_id": null,
    "default_tls_container_ref": null,
    "description": null,
    "enable_member_retry": true,
    "http2_enable": false,
    "id": "0b11747a-b139-492f-9692-2df0b1c87193",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "ipgroup": null,
    "keepalive_timeout": null,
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
    "sni_container_refs": [],
    "tags": [],
    "tls_ciphers_policy": "tls-1-2",
    "transparent_client_ip_enable": false,
    "updated_at": "2019-04-02T00:12:32Z"
  },
  "request_id": "f4c4aca8-df16-42e8-8836-33e4b8e9aa8e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
