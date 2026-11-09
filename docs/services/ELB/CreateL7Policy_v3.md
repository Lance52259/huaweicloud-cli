# CreateL7Policy

创建七层转发策略。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/l7policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy.action
    required    string    body    **参数解释**：转发策略的转发动作。
    
    **约束限制**：
    - REDIRECT_TO_LISTENER的优先级最高，配置了以后，该监听器下的其他policy会失效。
    - 当action为REDIRECT_TO_POOL时，只支持创建在PROTOCOL为HTTP、HTTPS、TERMINATED_HTTPS的listener上。
    - 当action为REDIRECT_TO_LISTENER时，只支持创建在PROTOCOL为HTTP的listener上。
    [- 不支持REDIRECT_TO_URL和FIXED_RESPONSE](tag:hcso_dt)
    
    **取值范围**：
    - REDIRECT_TO_POOL：转发到后端服务器组。
    - REDIRECT_TO_LISTENER：重定向到监听器。
    - REDIRECT_TO_URL：重定向到URL。
    - FIXED_RESPONSE：返回固定响应体。
    
    **默认取值**：不涉及
  --l7policy.listener_id
    required    string    body    **参数解释**：转发策略对应的监听器ID。
    
    **约束限制**：
    - 当action为REDIRECT_TO_POOL时，只支持创建在PROTOCOL为HTTP或HTTPS的listener上。
    - 当action为REDIRECT_TO_LISTENER时，只支持创建在PROTOCOL为HTTP的listener上。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.admin_state_up
    optional    boolean    body    **参数解释**：转发策略的管理状态。
    
    **约束限制**：只支持设置为true。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.description
    optional    string    body    **参数解释**：转发策略描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.content_type
    optional    string    body    **参数解释**：返回body的格式。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].key
    optional    string    body    **参数解释**：请求头参数名。
    
    **约束限制**：不涉及
    [**约束限制**：
    - 请求方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    - 响应方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding](tag:test)
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].value
    optional    string    body    **参数解释**：请求头参数的值。
    
    **约束限制**：当value_type为SYSTEM_DEFINED时，value只可从CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID,
            ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4中取值。{TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4}只有HTTPS、quic协议类型的监听器支持
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾。
    [请求方向转发策略不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    响应方向转发策略不允许设置的值为：connection、upgrade、content-length、transfer-encoding。](tag:test)
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **参数解释**：请求头参数类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.message_body
    optional    string    body    **参数解释**：返回消息内容。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.remove_headers_config.configs.[N].key
    optional    string    body    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.status_code
    optional    string    body    **参数解释**：返回码。
    
    **约束限制**：不涉及
    
    **取值范围**：200-299，400-499，500-599。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.traffic_limit_config.burst
    optional    integer    body    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100000，单位：个/秒。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.traffic_limit_config.per_source_ip_qps
    optional    integer    body    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **约束限制**：
    - quic监听器下转发策略不支持配置单源限速。
    - 指定该字段时，赋值可以为0或者为null。
    - 如果qps不为0，per_source_ip_qps需要小于qps。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
    
    **默认取值**：不涉及
  --l7policy.fixed_response_config.traffic_limit_config.qps
    optional    integer    body    **参数解释**：转发策略qps限速。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
    
    **默认取值**：不涉及
  --l7policy.name
    optional    string    body    **参数解释**：转发策略名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.position
    optional    integer    body    **参数解释**：转发策略的优先级。
    
    **约束限制**：不支持更新。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --l7policy.priority
    optional    integer    body    **参数解释**：转发策略的优先级。数字越小表示优先级越高。
    
    **约束限制**：
    - 同一个监听器下[同方向](tag:test)不同转发策略之间不允许重复的优先级数值。 
    - 当关联的监听器的高级转发策略功能（enhance_l7policy_enable）开启后才会生效，未开启传入该字段会报错。
    - 当关联的监听器的高级转发策略功能（enhance_l7policy_enable）未开启，按原有policy的排序逻辑，自动排序。不同域名优先级独立。相同域名下，按path的compare_type排序，精确>前缀>正则，匹配类型相同时，path的长度越长优先级越高。若policy下只有域名rule，没有路径rule，默认path为前缀匹配/。
    
    [- 共享型负载均衡器下的转发策略不支持该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **取值范围**：
    - 当action为REDIRECT_TO_LISTENER时，支持指定为0-10000。
    - 其它action取值，支持指定为1-10000。
    
    **默认取值**：
    - 若关联的监听器的高级转发策略功能（enhance_l7policy_enable）未开启，且不传入该字段，则新创建的转发策略的优先级的值为1。
    - 当action为REDIRECT_TO_LISTENER时，则新创建的转发策略的优先级的值为0。
    - 其它action取值，新创建的转发策略的优先级的值为同一监听器下已有同方向转发策略的优先级的最大值+1。
      + 若监听器下没有转发策略，则新建的转发策略的优先级为1。
      + 若当前已有同方向转发策略的优先级的最大值是10000，则新创建的转发策略会因超出取值范围10000而失败。此时可通过传入指定priority，或调整原有policy的优先级来避免错误。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --l7policy.project_id
    optional    string    body    **参数解释**：转发策略所在的项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_listener_id
    optional    string    body    **参数解释**：转发到的listener的ID，当action为REDIRECT_TO_LISTENER时必选。
    
    **约束限制**：
    - 只支持protocol为HTTPS/TERMINATED_HTTPS的listener。
    - 不能指定为其他loadbalancer下的listener。
    - 当action为REDIRECT_TO_POOL时，创建或更新时不能传入该参数。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pool_id
    optional    string    body    **参数解释**：转发到pool的ID。
    
    **约束限制**：
    - 当action为REDIRECT_TO_POOL时生效。
    - 当action为REDIRECT_TO_LISTENER时，传入会报错。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_config.[N].pool_id
    optional    string    body    **参数解释**：所在后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_config.[N].weight
    optional    string    body    **参数解释**：转发策略服务器组的权重。请求将根据该权重进行负载分发到不同的服务器组。权重值越大，分发的请求越多。权重为0的服务器组不再接受新的请求。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100
    
    **默认取值**：1
  --l7policy.redirect_pools_extend_config.cors_config.allow_credentials
    optional    boolean    body    **参数解释**：是否允许携带凭证信息。
    
    **约束限制**：不涉及
    
    **取值范围**：true 是，false 否。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.cors_config.allow_headers.[N]
    optional    array<string>    body    **参数解释**：允许跨域的 Header 列表。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.cors_config.allow_methods.[N]
    optional    array<string>    body    **参数解释**：选择跨域访问时允许的 HTTP 方法。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.cors_config.allow_origin.[N]
    optional    array<string>    body    **参数解释**：允许的访问来源列表。
    
    **约束限制**：
    - 若配置了通配符（*），则不能配其他值。
    - 不支持IP地址。
    - 不能配置重复的值。
    
    **取值范围**：单个列表项的取值
    - 通配符（*），表示匹配所有来源。
    - 除通配符外，其他值只能是以http://或者https://开头（小写），后面加域名。可以是具体域名或一级泛域名，可以包含端口或不包含端口。例：http://*.test.abc.example.com:80
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.cors_config.expose_headers.[N]
    optional    array<string>    body    **参数解释**：允许暴露的Header列表。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.cors_config.max_age
    optional    integer    body    **参数解释**：预检请求在浏览器的最大缓存时间，单位：秒。
    
    **约束限制**：不涉及
    
    **取值范围**：-1~172800
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].key
    optional    string    body    **参数解释**：请求头参数名。
    
    **约束限制**：不涉及
    [**约束限制**：
    - 请求方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    - 响应方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding](tag:test)
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value
    optional    string    body    **参数解释**：请求头参数的值。
    
    **约束限制**：当value_type为SYSTEM_DEFINED时，value只可从CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID,
            ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4中取值。{TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4}只有HTTPS、quic协议类型的监听器支持
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾。
    [请求方向转发策略不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    响应方向转发策略不允许设置的值为：connection、upgrade、content-length、transfer-encoding。](tag:test)
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **参数解释**：请求头参数类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.remove_headers_config.configs.[N].key
    optional    string    body    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.rewrite_url_config.host
    optional    string    body    **参数解释**：重定向的域名。
    
    **约束限制**：不涉及
    
    **取值范围**：英文字母、数字、“-”、“.”，必须以字母、数字开头。
    
    **默认取值**：${host}，表示继承原值（即与被重写请求host保持一致）。
  --l7policy.redirect_pools_extend_config.rewrite_url_config.path
    optional    string    body    **参数解释**：重定向的请求路径。其中$1-$9会匹配请求url通配符星号(*)，当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **约束限制**：不涉及
    
    **取值范围**：英文字母、数字、_~';@^-%#&$.+?,=!:|\/()，且必须以"/"开头。
    
    **默认取值**：${path} 表示继承原值（即与被重写请求保持一致）。
  --l7policy.redirect_pools_extend_config.rewrite_url_config.query
    optional    string    body    **参数解释**：重定向的查询字符串。其中$1-$9会匹配请求url通配符星号（*），当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **约束限制**：不涉及
    
    **取值范围**：英文字母、数字和特殊字符：!$&'()+,-./:;=?@^_`。字母区分大小写。
    
    **默认取值**：${query}，表示继承原值（即与被重写请求保持一致）。
  --l7policy.redirect_pools_extend_config.rewrite_url_enable
    optional    boolean    body    **参数解释**：是否开启url重定向。
  --l7policy.redirect_pools_extend_config.traffic_limit_config.burst
    optional    integer    body    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100000，单位：个/秒。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    optional    integer    body    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **约束限制**：
    - quic监听器下转发策略不支持配置单源限速。
    - 指定该字段时，赋值可以为0或者为null。
    - 如果qps不为0，per_source_ip_qps需要小于qps。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.traffic_limit_config.qps
    optional    integer    body    **参数解释**：转发策略qps限速。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    optional    boolean    body    **参数解释**：镜像请求是否携带请求体，默认true。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    optional    array<string>    body    **参数解释**：流量镜像的目的后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.redirect_pools_sticky_session_config.enable
    optional    boolean    body    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false不开启
    
    **默认取值**：false，表示关闭服务器组会话保持。
  --l7policy.redirect_pools_sticky_session_config.enabled
    optional    boolean    body    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false不开启
    
    **默认取值**：false，表示关闭服务器组会话保持。
  --l7policy.redirect_pools_sticky_session_config.timeout
    optional    integer    body    **参数解释**：会话保持的时间。
    
    **约束限制**：不涉及
    
    **取值范围**：1-1440（分钟）
    
    **默认取值**：1440
    
    [荷兰region不支持QUIC。](tag:dt)
  --l7policy.redirect_url
    optional    string    body    **参数解释**：转发到的url。
    
    **约束限制**：必须满足格式: protocol://host:port/path?query。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  --l7policy.redirect_url_config.host
    optional    string    body    **参数解释**：重定向的主机名。
    
    **约束限制**：不涉及
    
    **取值范围**：字符串只能包含英文字母、数字、“-”、“.”，必须以字母、数字开头。
    
    **默认取值**：${host}，表示继承原值（即与被转发请求保持一致）。
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].key
    optional    string    body    **参数解释**：请求头参数名。
    
    **约束限制**：不涉及
    [**约束限制**：
    - 请求方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    - 响应方向转发策略不允许的值：
    connection、upgrade、content-length、transfer-encoding](tag:test)
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].value
    optional    string    body    **参数解释**：请求头参数的值。
    
    **约束限制**：当value_type为SYSTEM_DEFINED时，value只可从CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID,
            ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4中取值。{TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN,
            CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER,
            CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI,
            TLS-JA3, TLS-JA4}只有HTTPS、quic协议类型的监听器支持
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾。
    [请求方向转发策略不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    响应方向转发策略不允许设置的值为：connection、upgrade、content-length、transfer-encoding。](tag:test)
    
    **默认取值**：不涉及
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **参数解释**：请求头参数类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
    
    **默认取值**：不涉及
  --l7policy.redirect_url_config.path
    optional    string    body    **参数解释**：重定向的路径。
    
    **约束限制**：不涉及
    
    **取值范围**：只能包含英文字母、数字、_~';@^-%#&$.\*+?,=!:|\\/()\[\]{}，且必须以"/"开头。其中$1，$2会匹配请求url通配符星号（\*）
    
    **默认取值**：${path}，表示继承原值（即与被转发请求保持一致）。
  --l7policy.redirect_url_config.port
    optional    string    body    **参数解释**：重定向到的端口。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：${port}，表示继承原值（即与被转发请求保持一致）。
  --l7policy.redirect_url_config.protocol
    optional    string    body    **参数解释**：重定向的协议。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - HTTP
    - HTTPS
    - ${protocol}，表示继承原值（即与被转发请求保持一致）。
    
    **默认取值**：${protocol}
  --l7policy.redirect_url_config.query
    optional    string    body    **参数解释**：重定向的查询字符串。举例如下：
    将query设置为：${query}&name=my_name，则在转发符合条件的URL（如https://www.example.com:8080/elb?type=loadbalancer）时，将会重定向到https://www.example.com:8080/elb?type=loadbalancer&name=my_name。在例子中${query}表示type=loadbalancer。
    
    **约束限制**：不涉及
    
    **取值范围**：只能包含英文字母、数字和特殊字符：!$&'()\*+,-./:;=?@^_`。字母区分大小写。其中$1，$2会匹配请求url通配符星号（\*）
    
    **默认取值**：${query}表示继承原值（即与被转发请求保持一致）
  --l7policy.redirect_url_config.remove_headers_config.configs.[N].key
    optional    string    body    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
    
    **默认取值**：不涉及
  --l7policy.redirect_url_config.status_code
    optional    string    body    **参数解释**：重定向后的返回码。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - 301
    - 302
    - 303
    - 307
    - 308
    
    **默认取值**：不涉及
  --l7policy.rules.[N].admin_state_up
    optional    boolean    body    **参数解释**：转发规则的管理状态。
    
    **约束限制**：只支持设置为true。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7policy.rules.[N].compare_type
    optional    string    body    **参数解释**：转发匹配方式。
    
    **约束限制**：
    - type为HOST_NAME时仅支持EQUAL_TO，支持通配符*。
    - type为PATH时可以为REGEX，STARTS_WITH，EQUAL_TO。
    - type为METHOD、SOURCE_IP时，仅支持EQUAL_TO。
    - type为HEADER、QUERY_STRING，仅支持EQUAL_TO，支持通配符*、？。
    
    **取值范围**：
    - EQUAL_TO 表示精确匹配。
    - REGEX 表示正则匹配。
    - STARTS_WITH 表示前缀匹配。
    
    **默认取值**：不涉及
  --l7policy.rules.[N].conditions.[N].key
    optional    string    body    **参数解释**：匹配项的名称。
    
    **约束限制**：同一个rule内的conditions列表中所有key必须相同。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME、PATH、METHOD、SOURCE_IP时，该字段固定为空字符串。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。key的长度限制1-40字符，只允许包含字母、数字和-_。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。key的长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写。
    
    **默认取值**：不涉及
  --l7policy.rules.[N].conditions.[N].value
    optional    string    body    **参数解释**：匹配项的值。
    
    **约束限制**：
    - 同一个rule内的conditions列表中所有key必须相同。
    - 同一个rule内的conditions列表中所有value不允许重复。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME时，key固定为空字符串，value表示域名的值。value长度1-128字符，字符串只能包含英文字母、数字、-、.或\*，必须以字母、数字或\*开头，\*只能出现在开头且必须以\*.开始。
    - 当转发规则类别type为PATH时，key固定为空字符串，value表示请求路径的值。value长度1-128字符。当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以/开头。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。value长度限制1-128字符，不支持空格，双引号，支持以下通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。value长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写，支持通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）
    - 当转发规则类别type为METHOD时，key固定为空字符串，value表示请求方式。value取值范围为：GET, PUT,POST,DELETE, PATCH, HEAD, OPTIONS。
    - 当转发规则类别type为SOURCE_IP时，key固定为空字符串，value表示请求源地址。value为CIDR格式，支持ipv4，ipv6。例如192.168.0.2/32，2049::49/64。
    **默认取值**：不涉及
  --l7policy.rules.[N].invert
    optional    boolean    body    **参数解释**：是否反向匹配。
    
    **约束限制**：不涉及
    
    **取值范围**：true/false。
    
    **默认取值**：false。
    
    不支持该字段，请勿使用。
  --l7policy.rules.[N].key
    optional    string    body    **参数解释**：匹配项的名称，比如转发规则匹配类型是请求头匹配，则key表示请求头参数的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --l7policy.rules.[N].type
    optional    string    body    **参数解释**：转发规则类别。
    
    **约束限制**：
    - 一个l7policy下创建的l7rule的HOST_NAME，PATH，METHOD，SOURCE_IP不能重复。HEADER、QUERY_STRING支持重复的rule配置。
    
    **取值范围**：
    - HOST_NAME：匹配域名。
    - PATH：匹配请求路径。
    - METHOD：匹配请求方法。
    - HEADER：匹配请求头。
    - QUERY_STRING：匹配请求查询参数。
    - SOURCE_IP：匹配请求源IP地址。
    - COOKIE: 匹配cookie信息。
    
    **默认取值**：不涉及
    
    [只支持取值为HOST_NAME，PATH。](tag:hcso_dt)
  --l7policy.rules.[N].value
    optional    string    body    **参数解释**：匹配项的值。比如转发规则匹配类型是域名匹配，则value表示域名的值。
    
    **约束限制**：
    - 仅当conditions空时该字段生效。
    - 当转发规则类别type为HOST_NAME时，字符串只能包含英文字母、数字、-、.或\*，必须以字母、数字或\*开头。若域名中包含\*，则\*只能出现在开头且必须以\*.开始。当\*开头时表示通配0~任一个字符。
    - 当转发规则类别type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以"/"开头。
    - 当转发规则类别type为METHOD、SOURCE_IP、HEADER,QUERY_STRING时，该字段无意义，使用conditions来指定key/value。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CreateL7Policy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateL7Policy/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "l7policy": {
      "action": "string",
      "admin_state_up": true,
      "description": "string",
      "fixed_response_config": {
        "content_type": "text/plain",
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "message_body": "string",
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "status_code": "string",
        "traffic_limit_config": {
          "burst": 0,
          "per_source_ip_qps": 0,
          "qps": 0
        }
      },
      "listener_id": "string",
      "name": "string",
      "position": 0,
      "priority": 0,
      "project_id": "string",
      "redirect_listener_id": "string",
      "redirect_pool_id": "string",
      "redirect_pools_config": [
        {
          "pool_id": "string",
          "weight": "string"
        }
      ],
      "redirect_pools_extend_config": {
        "cors_config": {
          "allow_credentials": true,
          "allow_headers": [
            {}
          ],
          "allow_methods": [
            {}
          ],
          "allow_origin": [
            {}
          ],
          "expose_headers": [
            {}
          ],
          "max_age": 0
        },
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "rewrite_url_config": {
          "host": "string",
          "path": "string",
          "query": "string"
        },
        "rewrite_url_enable": true,
        "traffic_limit_config": {
          "burst": 0,
          "per_source_ip_qps": 0,
          "qps": 0
        },
        "traffic_mirror_config": {
          "mirror_request_body_enable": true,
          "target_ids": [
            {}
          ]
        }
      },
      "redirect_pools_sticky_session_config": {
        "enable": true,
        "enabled": true,
        "timeout": 0
      },
      "redirect_url": "string",
      "redirect_url_config": {
        "host": "string",
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "path": "string",
        "port": "string",
        "protocol": "HTTP",
        "query": "author=xxx",
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "status_code": "301"
      },
      "rules": [
        {
          "admin_state_up": true,
          "compare_type": "string",
          "conditions": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "invert": true,
          "key": "string",
          "type": "string",
          "value": "string"
        }
      ]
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
hcloud ELB CreateL7Policy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **约束限制**：不涉及
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
    
    **默认取值**：不涉及
  l7policy.action
    string    **参数解释**：转发策略的转发动作。
    
    **取值范围**：
    - REDIRECT_TO_POOL：转发到后端服务器组；
    - REDIRECT_TO_LISTENER：重定向到监听器；
    - REDIRECT_TO_URL：重定向到URL；
    - FIXED_RESPONSE：返回固定响应体。
    
    [不支持REDIRECT_TO_URL和FIXED_RESPONSE](tag:hcso_dt)
  l7policy.admin_state_up
    boolean    **参数解释**：转发策略的管理状态。
    
    **取值范围**：只支持设置为true。
  l7policy.description
    string    **参数解释**：转发策略描述信息。
    
    **取值范围**：不涉及
  l7policy.id
    string    **参数解释**：转发策略ID。
    
    **取值范围**：不涉及
  l7policy.listener_id
    string    **参数解释**：转发策略所属的监听器ID。
    
    **取值范围**：不涉及
  l7policy.name
    string    **参数解释**：转发策略名称
    
    **取值范围**：不涉及
  l7policy.position
    integer    **参数解释**：转发策略的优先级，不支持更新。
    
    不支持该字段，请勿使用。
  l7policy.priority
    integer    **参数解释**：转发策略的优先级。数字越小表示优先级越高。
    
    **取值范围**：
    - 当action为REDIRECT_TO_LISTENER时，支持指定为0-10000。
    - 其它action取值，支持指定为1-10000。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  l7policy.project_id
    string    **参数解释**：转发策略所在的项目ID。
    
    **取值范围**：不涉及
  l7policy.provisioning_status
    string    **参数解释**：转发策略的配置状态。
    
    **取值范围**：
    - ACTIVE: 默认值，表示正常。
    [- ERROR: 表示当前策略与同一监听器下的其他策略存在相同的规则配置。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  l7policy.redirect_pool_id
    string    **参数解释**：转发到pool的ID。
    
    **取值范围**：不涉及
  l7policy.redirect_listener_id
    string    **参数解释**：转发到的listener的ID。
    
    **取值范围**：不涉及
  l7policy.redirect_url
    string    **参数解释**：转发到的url。
    
    **取值范围**：必须满足格式: protocol://host:port/path?query。
    
    不支持该字段，请勿使用。
  l7policy.rules.[N].id
    string    **参数解释**：规则ID。
    
    **取值范围**：不涉及
  l7policy.redirect_url_config.protocol
    string    **参数解释**：重定向的协议。
    
    **取值范围**：
    - HTTP
    - HTTPS
    - ${protocol}，表示继承原值（即与被转发请求保持一致）。
  l7policy.redirect_url_config.host
    string    **参数解释**：重定向的主机名。
    
    **取值范围**：只能包含英文字母、数字、“-”、“.”。且必须以字母、数字开头。
  l7policy.redirect_url_config.port
    string    **参数解释**：重定向到的端口。
    
    **取值范围**：不涉及
  l7policy.redirect_url_config.path
    string    **参数解释**：重定向的路径。
    
    **取值范围**：支持英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以"/"开头。
  l7policy.redirect_url_config.query
    string    **参数解释**：重定向的查询字符串。举例如下：
    将query设置为：${query}&name=my_name，则在转发符合条件的URL（如https://www.example.com:8080/elb?type=loadbalancer）时，将会重定向到https://www.example.com:8080/elb?type=loadbalancer&name=my_name。在例子中${query}表示type=loadbalancer。
    
    **取值范围**：只能包含英文字母、数字和特殊字符：!$&'()\*+,-./:;=?@^_`。字母区分大小写。其中$1，$2会匹配请求url通配符星号（\*）
  l7policy.redirect_url_config.status_code
    string    **参数解释**：重定向后的返回码。
    
    **取值范围**：
    - 301
    - 302
    - 303
    - 307
    - 308
  l7policy.redirect_url_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.redirect_url_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policy.redirect_url_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policy.redirect_url_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.redirect_pools_config.[N].pool_id
    string    **参数解释**：所在后端服务器组ID。
    
    **取值范围**：不涉及
  l7policy.redirect_pools_config.[N].weight
    integer    **参数解释**：转发策略服务器组的权重。请求将根据该权重进行负载分发到不同的服务器组。权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **取值范围**：0-100
  l7policy.redirect_pools_sticky_session_config.enable
    boolean    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **默认取值**：false，表示关闭服务器组会话保持。
  l7policy.redirect_pools_sticky_session_config.enabled
    boolean    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **默认取值**：false，表示关闭服务器组会话保持。
  l7policy.redirect_pools_sticky_session_config.timeout
    integer    **参数解释**：会话保持的时间。
    
    **取值范围**：1-1440（分钟）
    
    [荷兰region不支持QUIC。](tag:dt)
  l7policy.redirect_pools_extend_config.rewrite_url_enable
    boolean    **参数解释**：是否开启url重定向。
    
    **取值范围**：true 开启，false 未开启。
  l7policy.redirect_pools_extend_config.rewrite_url_config.host
    string    **参数解释**：重定向的域名。
    
    **取值范围**：英文字母、数字、“-”、“.”，必须以字母、数字开头。
  l7policy.redirect_pools_extend_config.rewrite_url_config.path
    string    **参数解释**：重定向的请求路径。其中$1-$9会匹配请求url通配符星号(*)，当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **取值范围**：英文字母、数字、_~';@^-%#&$.+?,=!:|\/()，且必须以"/"开头。
  l7policy.redirect_pools_extend_config.rewrite_url_config.query
    string    **参数解释**：重定向的查询字符串。其中$1-$9会匹配请求url通配符星号（*），当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **取值范围**：英文字母、数字和特殊字符：!$&'()+,-./:;=?@^_`。字母区分大小写。
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policy.redirect_pools_extend_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.redirect_pools_extend_config.traffic_limit_config.qps
    integer    **参数解释**：转发策略qps限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policy.redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    integer    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policy.redirect_pools_extend_config.traffic_limit_config.burst
    integer    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **取值范围**：0-100000，单位：个/秒。
  l7policy.redirect_pools_extend_config.cors_config.allow_origin.[N]
    array<string>    **参数解释**：允许的访问来源列表。
    
    **取值范围**：单个列表项的取值
    - 通配符（*），表示匹配所有来源。
    - 除通配符外，其他值只能是以http://或者https://开头（小写），后面加域名。可以是具体域名或一级泛域名，可以包含端口或不包含端口。例：http://*.test.abc.example.com:80
  l7policy.redirect_pools_extend_config.cors_config.allow_methods.[N]
    array<string>    **参数解释**：选择跨域访问时允许的 HTTP 方法。
    
    **取值范围**：不涉及
  l7policy.redirect_pools_extend_config.cors_config.allow_headers.[N]
    array<string>    **参数解释**：允许跨域的 Header 列表。
    
    **取值范围**：不涉及
  l7policy.redirect_pools_extend_config.cors_config.expose_headers.[N]
    array<string>    **参数解释**：允许暴露的Header列表。
    
    **取值范围**：不涉及
  l7policy.redirect_pools_extend_config.cors_config.allow_credentials
    boolean    **参数解释**：是否允许携带凭证信息。
    
    **取值范围**：
    - true：是。
    - false：否。
  l7policy.redirect_pools_extend_config.cors_config.max_age
    integer    **参数解释**：预检请求在浏览器的最大缓存时间，单位：秒。
    
    **取值范围**：-1~172800
  l7policy.redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    array<string>    **参数解释**：流量镜像的目的后端服务器组ID。
    
    **取值范围**：不涉及
  l7policy.redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    boolean    **参数解释**：镜像请求是否携带请求体，默认true。
    
    **取值范围**：不涉及
  l7policy.fixed_response_config.status_code
    string    **参数解释**：返回码。
    
    **取值范围**：200~299、400~499和500~599。
  l7policy.fixed_response_config.content_type
    string    **参数解释**：返回body的格式。
    
    **取值范围**：
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
  l7policy.fixed_response_config.message_body
    string    **参数解释**：返回消息内容。
    
    **取值范围**：不涉及
  l7policy.fixed_response_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.fixed_response_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policy.fixed_response_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policy.fixed_response_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policy.fixed_response_config.traffic_limit_config.qps
    integer    **参数解释**：转发策略qps限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policy.fixed_response_config.traffic_limit_config.per_source_ip_qps
    integer    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policy.fixed_response_config.traffic_limit_config.burst
    integer    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **取值范围**：0-100000，单位：个/秒。
  l7policy.created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policy.updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policy.enterprise_project_id
    string    **参数解释**：企业项目ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_POOL",
    "admin_state_up": true,
    "created_at": "2025-04-15T08:36:43Z",
    "description": "",
    "enterprise_project_id": "0",
    "fixed_response_config": null,
    "id": "10ebd807-54b1-4f73-a21e-4e7af939d13b",
    "listener_id": "8b9d7d2c-49dc-43ba-99f5-3bc476bdf10b",
    "name": "my policy",
    "position": 100,
    "priority": 1,
    "project_id": "0c1503d710984bad92306faea3654dfd",
    "provisioning_status": "ACTIVE",
    "redirect_listener_id": null,
    "redirect_pool_id": null,
    "redirect_pools_config": [
      {
        "pool_id": "599fdd99-d908-4dff-9db3-15eec274dfed",
        "weight": 100
      }
    ],
    "redirect_pools_extend_config": {
      "cors_config": null,
      "insert_headers_config": {
        "configs": [
          {
            "key": "test",
            "value": "xxx",
            "value_type": "USER_DEFINED"
          }
        ]
      },
      "remove_headers_config": {
        "configs": [
          {
            "key": "req-trace-id"
          }
        ]
      },
      "rewrite_url_config": null,
      "rewrite_url_enable": false,
      "traffic_limit_config": null,
      "traffic_mirror_config": null
    },
    "redirect_pools_sticky_session_config": {
      "enable": false,
      "timeout": 1000
    },
    "redirect_url": null,
    "redirect_url_config": null,
    "rules": [
      {
        "id": "a8310d08-6d4c-413a-aa45-7e43f8183193"
      }
    ],
    "updated_at": "2025-04-15T11:49:56Z"
  },
  "request_id": "54961722be349499068aa73a5f91745a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
