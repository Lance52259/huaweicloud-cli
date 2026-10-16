# ListL7Policies

查询七层转发策略列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/l7policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    array<string>    query    **参数解释**：转发策略的转发动作。
    支持多值查询，查询条件格式：*****action=xxx&action=xxx*****。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - REDIRECT_TO_POOL：转发到后端服务器组。
    - REDIRECT_TO_LISTENER：重定向到监听器。
    - REDIRECT_TO_URL：重定向到URL。
    - FIXED_RESPONSE：返回固定响应体。
    
    **默认取值**：不涉及
  --admin_state_up
    optional    boolean    query    **参数解释**：转发策略的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：转发策略额描述信息。
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --display_all_rules
    optional    boolean    query    **参数解释**：是否显示转发策略下的rule详细信息。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：显示policy下面的rule的详细信息。
    - false：只显示policy下面的rule的id信息。
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:l7policies:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：转发策略ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --listener_id
    optional    array<string>    query    **参数解释**：转发策略所属的监听器ID。
    支持多值查询，查询条件格式：*******listener_id=xxx&listener_id=xxx*******。
    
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
  --name
    optional    array<string>    query    **参数解释**：转发策略名称。
    支持多值查询，查询条件格式：**name=xxx&name=xxx**。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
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
  --position
    optional    array<integer>    query    **参数解释**：转发策略的优先级。
    支持多值查询，查询条件格式：****position=xxx&position=xxx****。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --priority
    optional    array<integer>    query    **参数解释**：转发策略的优先级。数值越小，优先级越高。
    支持多值查询，查询条件格式：*priority=xxx&priority=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  --provisioning_status
    optional    array<string>    query    **参数解释**：转发策略的配置状态。
    支持多值查询，查询条件格式：*provisioning_status=xxx&provisioning_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ACTIVE: 表示正常。
    - ERROR: 表示当前策略与同一监听器下的其他策略存在相同的规则配置。
    
    **默认取值**：不涉及
  --redirect_listener_id
    optional    array<string>    query    **参数解释**：转发到的listener的ID。
    支持多值查询，查询条件格式：**redirect_listener_id=xxx&redirect_listener_id=xxx**。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --redirect_pool_id
    optional    array<string>    query    **参数解释**：转发到pool的ID。
    支持多值查询，查询条件格式：***redirect_pool_id=xxx&redirect_pool_id=xxx***。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --redirect_url
    optional    array<string>    query    **参数解释**：转发到的url。
    支持多值查询，查询条件格式：****redirect_url=xxx&redirect_url=xxx****。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
```

## 请求示例

1. 执行 `hcloud ELB ListL7Policies/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListL7Policies/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": [
      "value1"
    ],
    "admin_state_up": true,
    "description": [
      "value1"
    ],
    "display_all_rules": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "listener_id": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "position": [
      "value1"
    ],
    "priority": [
      "value1"
    ],
    "provisioning_status": [
      "value1"
    ],
    "redirect_listener_id": [
      "value1"
    ],
    "redirect_pool_id": [
      "value1"
    ],
    "redirect_url": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListL7Policies/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  l7policies.[N].action
    string    **参数解释**：转发策略的转发动作。
    
    **取值范围**：
    - REDIRECT_TO_POOL：转发到后端服务器组；
    - REDIRECT_TO_LISTENER：重定向到监听器；
    - REDIRECT_TO_URL：重定向到URL；
    - FIXED_RESPONSE：返回固定响应体。
    
    [不支持REDIRECT_TO_URL和FIXED_RESPONSE](tag:hcso_dt)
  l7policies.[N].admin_state_up
    boolean    **参数解释**：转发策略的管理状态。
    
    **取值范围**：只支持设置为true。
  l7policies.[N].description
    string    **参数解释**：转发策略描述信息。
    
    **取值范围**：不涉及
  l7policies.[N].id
    string    **参数解释**：转发策略ID。
    
    **取值范围**：不涉及
  l7policies.[N].listener_id
    string    **参数解释**：转发策略所属的监听器ID。
    
    **取值范围**：不涉及
  l7policies.[N].name
    string    **参数解释**：转发策略名称
    
    **取值范围**：不涉及
  l7policies.[N].position
    integer    **参数解释**：转发策略的优先级，不支持更新。
    
    不支持该字段，请勿使用。
  l7policies.[N].priority
    integer    **参数解释**：转发策略的优先级。数字越小表示优先级越高。
    
    **取值范围**：
    - 当action为REDIRECT_TO_LISTENER时，支持指定为0-10000。
    - 其它action取值，支持指定为1-10000。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  l7policies.[N].project_id
    string    **参数解释**：转发策略所在的项目ID。
    
    **取值范围**：不涉及
  l7policies.[N].provisioning_status
    string    **参数解释**：转发策略的配置状态。
    
    **取值范围**：
    - ACTIVE: 默认值，表示正常。
    [- ERROR: 表示当前策略与同一监听器下的其他策略存在相同的规则配置。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  l7policies.[N].redirect_pool_id
    string    **参数解释**：转发到pool的ID。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_listener_id
    string    **参数解释**：转发到的listener的ID。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_url
    string    **参数解释**：转发到的url。
    
    **取值范围**：必须满足格式: protocol://host:port/path?query。
    
    不支持该字段，请勿使用。
  l7policies.[N].rules.[N].id
    string    **参数解释**：规则ID。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_url_config.protocol
    string    **参数解释**：重定向的协议。
    
    **取值范围**：
    - HTTP
    - HTTPS
    - ${protocol}，表示继承原值（即与被转发请求保持一致）。
  l7policies.[N].redirect_url_config.host
    string    **参数解释**：重定向的主机名。
    
    **取值范围**：只能包含英文字母、数字、“-”、“.”。且必须以字母、数字开头。
  l7policies.[N].redirect_url_config.port
    string    **参数解释**：重定向到的端口。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_url_config.path
    string    **参数解释**：重定向的路径。
    
    **取值范围**：支持英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以"/"开头。
  l7policies.[N].redirect_url_config.query
    string    **参数解释**：重定向的查询字符串。举例如下：
    将query设置为：${query}&name=my_name，则在转发符合条件的URL（如https://www.example.com:8080/elb?type=loadbalancer）时，将会重定向到https://www.example.com:8080/elb?type=loadbalancer&name=my_name。在例子中${query}表示type=loadbalancer。
    
    **取值范围**：只能包含英文字母、数字和特殊字符：!$&'()\*+,-./:;=?@^_`。字母区分大小写。其中$1，$2会匹配请求url通配符星号（\*）
  l7policies.[N].redirect_url_config.status_code
    string    **参数解释**：重定向后的返回码。
    
    **取值范围**：
    - 301
    - 302
    - 303
    - 307
    - 308
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policies.[N].redirect_url_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].redirect_pools_config.[N].pool_id
    string    **参数解释**：所在后端服务器组ID。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_pools_config.[N].weight
    integer    **参数解释**：转发策略服务器组的权重。请求将根据该权重进行负载分发到不同的服务器组。权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **取值范围**：0-100
  l7policies.[N].redirect_pools_sticky_session_config.enable
    boolean    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **默认取值**：false，表示关闭服务器组会话保持。
  l7policies.[N].redirect_pools_sticky_session_config.enabled
    boolean    **参数解释**：转发策略服务器组会话保持开启的开关。
    
    **默认取值**：false，表示关闭服务器组会话保持。
  l7policies.[N].redirect_pools_sticky_session_config.timeout
    integer    **参数解释**：会话保持的时间。
    
    **取值范围**：1-1440（分钟）
    
    [荷兰region不支持QUIC。](tag:dt)
  l7policies.[N].redirect_pools_extend_config.rewrite_url_enable
    boolean    **参数解释**：是否开启url重定向。
    
    **取值范围**：true 开启，false 未开启。
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.host
    string    **参数解释**：重定向的域名。
    
    **取值范围**：英文字母、数字、“-”、“.”，必须以字母、数字开头。
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.path
    string    **参数解释**：重定向的请求路径。其中$1-$9会匹配请求url通配符星号(*)，当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **取值范围**：英文字母、数字、_~';@^-%#&$.+?,=!:|\/()，且必须以"/"开头。
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.query
    string    **参数解释**：重定向的查询字符串。其中$1-$9会匹配请求url通配符星号（*），当正则匹配分组小于指定数字，则$指定数字结果为空。$后面跟字母，匹配结果均为空，直到下一个特殊字符出现，例如$abc#123，则匹配结果为#123；$后面跟特殊字符则直接输出特殊字符，例如$#匹配结果为$#。
    
    **取值范围**：英文字母、数字和特殊字符：!$&'()+,-./:;=?@^_`。字母区分大小写。
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policies.[N].redirect_pools_extend_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.qps
    integer    **参数解释**：转发策略qps限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    integer    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.burst
    integer    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **取值范围**：0-100000，单位：个/秒。
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_origin.[N]
    array<string>    **参数解释**：允许的访问来源列表。
    
    **取值范围**：单个列表项的取值
    - 通配符（*），表示匹配所有来源。
    - 除通配符外，其他值只能是以http://或者https://开头（小写），后面加域名。可以是具体域名或一级泛域名，可以包含端口或不包含端口。例：http://*.test.abc.example.com:80
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_methods.[N]
    array<string>    **参数解释**：选择跨域访问时允许的 HTTP 方法。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_headers.[N]
    array<string>    **参数解释**：允许跨域的 Header 列表。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_pools_extend_config.cors_config.expose_headers.[N]
    array<string>    **参数解释**：允许暴露的Header列表。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_credentials
    boolean    **参数解释**：是否允许携带凭证信息。
    
    **取值范围**：
    - true：是。
    - false：否。
  l7policies.[N].redirect_pools_extend_config.cors_config.max_age
    integer    **参数解释**：预检请求在浏览器的最大缓存时间，单位：秒。
    
    **取值范围**：-1~172800
  l7policies.[N].redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    array<string>    **参数解释**：流量镜像的目的后端服务器组ID。
    
    **取值范围**：不涉及
  l7policies.[N].redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    boolean    **参数解释**：镜像请求是否携带请求体，默认true。
    
    **取值范围**：不涉及
  l7policies.[N].fixed_response_config.status_code
    string    **参数解释**：返回码。
    
    **取值范围**：200~299、400~499和500~599。
  l7policies.[N].fixed_response_config.content_type
    string    **参数解释**：返回body的格式。
    
    **取值范围**：
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
  l7policies.[N].fixed_response_config.message_body
    string    **参数解释**：返回消息内容。
    
    **取值范围**：不涉及
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].key
    string    **参数解释**：请求头参数名。
    
    **约束限制**：不能是以下字符：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].value_type
    string    **参数解释**：请求头参数类别。
    
    **取值范围**：
    - USER_DEFINED：用户自定义请求头。
    - REFERENCE_HEADER：引用请求头字段中的某一个字段。
    - SYSTEM_DEFINED：表示请求头参数只能使用系统定义的一系列固定值，取值列表见value字段描述。
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].value
    string    **参数解释**：请求头参数的值。
    
    **取值范围**：1-128个字符，支持ascii码值32<=ch<=127范围内可打印字符，*和英文问号?。不能以空格开头或结尾，不允许设置值为：connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、transparent、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、
    x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-port、x-real-ip、x-forwarded-proto、x-forwarded-elb-ip、
    x-forwarded-elb-id、x-forwarded-elb-vip、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out。
  l7policies.[N].fixed_response_config.remove_headers_config.configs.[N].key
    string    **参数解释**：被移除的请求头的参数名。
    
    **约束限制**：不能移除以下请求头参数：
    connection、upgrade、content-length、transfer-encoding、keep-alive、te、host、cookie、remoteip、authority、x-forwarded-host、x-forwarded-for、x-forwarded-for-port、x-forwarded-tls-certificate-id、x-forwarded-tls-protocol、x-forwarded-tls-cipher、x-forwarded-elb-ip、x-forwarded-port、x-forwarded-elb-id、x-forwarded-elb-vip、x-real-ip、x-forwarded-proto、x-nuwa-trace-ne-in、x-nuwa-trace-ne-out
    
    **取值范围**：1-40个字符，字母a-z（不区分大小写）、数字，短划线-和下划线_。
  l7policies.[N].fixed_response_config.traffic_limit_config.qps
    integer    **参数解释**：转发策略qps限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policies.[N].fixed_response_config.traffic_limit_config.per_source_ip_qps
    integer    **参数解释**：对转发策略单源(单个客户端IP)进行限速。
    
    **取值范围**：0-100000，单位：个/秒。0表示不限速。
  l7policies.[N].fixed_response_config.traffic_limit_config.burst
    integer    **参数解释**：设置当单源qps超限时，允许的局部突增请求数量。超出该限制的请求将返回503。
    
    **取值范围**：0-100000，单位：个/秒。
  l7policies.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policies.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policies.[N].enterprise_project_id
    string    **参数解释**：企业项目ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "l7policies": [
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "created_at": "2025-04-15T08:36:43Z",
      "description": "",
      "enterprise_project_id": "0",
      "fixed_response_config": null,
      "id": "10ebd807-54b1-4f73-a21e-4e7af939d13b",
      "listener_id": "8b9d7d2c-49dc-43ba-99f5-3bc476bdf10b",
      "name": "",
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
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "created_at": "2025-02-13T09:00:01Z",
      "description": "",
      "enterprise_project_id": "0",
      "fixed_response_config": null,
      "id": "1534dd84-44bf-4e0c-84b0-8842d5f828e2",
      "listener_id": "13b7b0e3-4cf6-428e-af88-051365930b71",
      "name": "l7policy-67",
      "position": 100,
      "priority": 5,
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": "9aca3ee0-a19a-4a14-8712-4b3e0e3d890c",
      "redirect_pools_config": [],
      "redirect_pools_extend_config": null,
      "redirect_pools_sticky_session_config": {
        "enable": false,
        "timeout": 1440
      },
      "redirect_url": null,
      "redirect_url_config": null,
      "rules": [
        {
          "id": "03b0acc5-07e5-4c1d-a89e-d97ae9c94ab3"
        }
      ],
      "updated_at": "2025-02-13T09:00:01Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1534dd84-44bf-4e0c-84b0-8842d5f828e2",
    "previous_marker": "10ebd807-54b1-4f73-a21e-4e7af939d13b"
  },
  "request_id": "c50b2ac7bb869fd6c37c1a449632097d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
