# ShowDomainFullConfig

查询域名配置接口，支持查询业务类型、服务范围、备注、IPv6开关、回源方式、回源URL改写、高级回源、Range回源、回源跟随、回源是否校验Etag、回源超时时间、回源请求头、HTTPS配置、TLS版本配置、强制跳转、HSTS、HTTP/2、OCSP Stapling、QUIC、缓存规则、状态码缓存时间、防盗链、IP黑白名单、Use-Agent黑白名单、URL鉴权配置、远程鉴权配置、IP访问限频、HTTP header配置、自定义错误页面配置、智能压缩、请求限速配置、WebSocket配置、视频拖拽、回源SNI、访问URL重写、浏览器缓存过期时间、区域访问控制、客户端证书配置、TLS版本与加密套件配置。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    加速域名。
  --enterprise_project_id
    optional    string    query    企业项目ID，
    all：所有项目。
  --show_special_configs
    optional    string    query    取值为auth_key，用来查询鉴权KEY和鉴权备KEY的值。
```

## 请求示例

```bash
hcloud CDN ShowDomainFullConfig/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configs.business_type
    string    业务类型：
    - web：网站加速；
    - download：文件下载加速；
    - video：点播加速；
    - wholesite：全站加速。
  configs.service_area
    string    服务区域：
    - mainland_china：中国大陆；
    - global：全球；
    - outside_mainland_china：中国大陆境外。
  configs.remark
    string    **参数解释：**
    域名备注。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  configs.origin_request_header.[N].name
    string    设置回源请求头参数。格式要求：由数字，大小写字母，中划线组成，只能以字母开头。
  configs.origin_request_header.[N].value
    string    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1-512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  configs.origin_request_header.[N].action
    string    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  configs.http_response_header.[N].name
    string    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  configs.http_response_header.[N].value
    string    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  configs.http_response_header.[N].action
    string    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  configs.url_auth.status
    string    是否开启URL鉴权，on：开启,off：关闭。
  configs.url_auth.type
    string    鉴权方式，
    type_a：鉴权方式A，
    type_b：鉴权方式B，
    type_c1：鉴权方式C1，
    type_c2：鉴权方式C2。
  configs.url_auth.expire_time
    integer    过期时间，单位：秒。
  configs.url_auth.sign_method
    string    加密算法。
  configs.url_auth.match_type
    string    鉴权范围。
  configs.url_auth.inherit_config.status
    string    是否开启鉴权继承，on：开启,off：关闭。
  configs.url_auth.inherit_config.inherit_type
    string    **参数解释：**
    为m3u8/mpd索引文件下的ts/mp4文件添加鉴权参数，解决因鉴权不通过导致的ts/mp4文件无法播放的问题
    **约束限制：**
    - 输入多个参数时用“,”分隔，例如“m3u8,mpd”
    - 开启鉴权继承时，该参数必填
    
    **取值范围：**
    - m3u8
    - mpd
    
    **默认取值：**
    不涉及
  configs.url_auth.inherit_config.inherit_time_type
    string    鉴权继承的文件类型时间,
    sys_time：当前系统时间，parent_url_time：与m3u8和mpd访问链接保持一致。
  configs.url_auth.key
    string    鉴权KEY。
  configs.url_auth.backup_key
    string    鉴权KEY（备）。
  configs.url_auth.sign_arg
    string    鉴权参数。
  configs.url_auth.time_format
    string    时间格式，
    dec：十进制,
    hex：十六进制。
  configs.url_auth.time_arg
    string    时间参数。
  configs.https.https_status
    string    HTTPS证书是否启用，on：开启，off：关闭。
  configs.https.certificate_type
    string    证书类型。server：国际证书；server_sm：国密证书。
  configs.https.certificate_source
    integer    证书来源，1：华为云托管证书，0：自有证书。2：SCM证书。
  configs.https.scm_certificate_id
    string    SCM证书id
  configs.https.certificate_name
    string    证书名字。
  configs.https.certificate_value
    string    HTTPS协议使用的证书内容，PEM编码格式。
  configs.https.expire_time
    integer    证书过期时间。
     > UTC时间。
  configs.https.enc_certificate_value
    string    国密证书加密证书内容，PEM编码格式。
  configs.https.certificates.[N].certificate_source
    integer    证书来源,0：自有证书。2：SCM证书。
  configs.https.certificates.[N].scm_certificate_id
    string    SCM证书id
  configs.https.certificates.[N].certificate_type
    string    证书类型，server：国际证书；server_sm：国密证书。
  configs.https.certificates.[N].certificate_name
    string    证书名字。
  configs.https.certificates.[N].certificate_value
    string    HTTPS协议使用的证书内容，PEM编码格式。
  configs.https.certificates.[N].enc_certificate_value
    string    国密证书加密证书内容，PEM编码格式。
  configs.https.certificates.[N].expire_time
    integer    证书过期时间。
     > UTC时间。
  configs.https.http2_status
    string    是否使用HTTP2.0，on：是，off：否。
  configs.https.tls_version
    string    传输层安全性协议。
  configs.https.ocsp_stapling_status
    string    是否开启ocsp stapling,on：是，off：否。
  configs.sources.[N].origin_type
    string    源站类型，
    - ipaddr：源站IP；
    - domain：源站域名；
    - obs_bucket：OBS桶域名；
    - third_bucket：第三方桶。
  configs.sources.[N].origin_addr
    string    源站IP或者域名。
  configs.sources.[N].priority
    integer    源站优先级，70：主，30：备。
  configs.sources.[N].weight
    integer    权重，取值范围1-100。
  configs.sources.[N].obs_web_hosting_status
    string    是否开启OBS静态网站托管，源站类型为obs_bucket时传递，off：关闭，on：开启。
  configs.sources.[N].http_port
    integer    HTTP端口，默认80,端口取值取值范围1-65535。
  configs.sources.[N].https_port
    integer    HTTPS端口，默认443,端口取值取值范围1-65535。
  configs.sources.[N].host_name
    string    回源HOST，默认加速域名。
  configs.sources.[N].obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  configs.sources.[N].bucket_access_key
    string    第三方对象存储访问密钥。
     > 源站类型为第三方桶时必填
  configs.sources.[N].bucket_secret_key
    string    第三方对象存储密钥。
     > 源站类型为第三方桶时必填
  configs.sources.[N].bucket_region
    string    第三方对象存储区域。
     > 源站类型为第三方桶时必填
  configs.sources.[N].bucket_name
    string    第三方对象存储名称。
     > 源站类型为第三方桶时必填
  configs.origin_protocol
    string    回源协议，follow：协议跟随回源，http：HTTP回源(默认)，https：https回源。
  configs.origin_follow302_status
    string    回源跟随，on：开启，off：关闭。
  configs.cache_rules.[N].match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all: 匹配所有文件
    - file_extension: 按文件后缀匹配
    - catalog: 按目录匹配
    - full_path: 全路径匹配
    - home_page: 按首页匹配
    
    **默认取值：**
    不涉及
  configs.cache_rules.[N].match_value
    string    **参数解释：**
    缓存规则匹配内容
    **约束限制：**
    - 当match_type为all时，置空
    - 当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”或“;”分隔，如.jpg,.zip,.exe，并且输入的文件名后缀总数不超过100个，总字符不超过1000
    - 当match_type为catalog时，为目录路径，输入要求以“/”作为首字符， 以“,”或“;”分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个，总字符不超过255
    - 当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，单条全路径缓存规则里仅支持配置一个全路径，如/test/index.html或/test/\*.jpg，不可配置/*
    - 当match_type为home_page时，置空
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.cache_rules.[N].ttl
    integer    **参数解释：**
    资源在CDN节点的缓存过期时间，单位由ttl_unit参数指定
    **约束限制：**
    最大支持365天
    **取值范围：**
    不涉及
    **默认取值：**
    0
  configs.cache_rules.[N].ttl_unit
    string    **参数解释：**
    缓存过期时间单位
    **约束限制：**
    不涉及
    **取值范围：**
    - s: 秒
    - m: 分
    - h: 小时
    - d: 天
    
    **默认取值：**
    不涉及
  configs.cache_rules.[N].priority
    integer    **参数解释：**
    缓存规则的优先级，数值越大，优先级越高
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  configs.cache_rules.[N].follow_origin
    string    **参数解释：**
    缓存过期时间来源，设置CDN节点的缓存遵循源站还是CDN侧的配置
    **约束限制：**
    不涉及
    **取值范围：**
    - on: CDN节点的缓存过期时间遵循源站的设置
    - off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
    - min_ttl: CDN节点的缓存过期时间取缓存规则和源站二者的最小值
    
    **默认取值：**
    off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
  configs.cache_rules.[N].force_cache
    string    **参数解释：**
    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段
    **约束限制：**
    强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节
    **取值范围：**
    - on: 打开强制缓存
    - off: 关闭强制缓存
    
    **默认取值：**
    off: 关闭强制缓存
  configs.cache_rules.[N].url_parameter_type
    string    **参数解释：**
    URL参数
    **约束限制：**
    不涉及
    **取值范围：**
    - del_params: 忽略指定URL参数
    - reserve_params: 保留指定URL参数
    - ignore_url_params: 忽略全部URL参数
    - full_url: 使用完整URL参数
    
    **默认取值：**
    full_url: 使用完整URL参数
  configs.cache_rules.[N].url_parameter_value
    string    **参数解释：**
    URL参数值
    **约束限制：**
    - 最多配置30条参数值
    - 以“,”或“;”分隔
    - 当url_parameter_type为del_params或reserve_params时必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.cache_rules.[N].stale_while_revalidate
    string    **参数解释：**
    如果您的源站的Cache-Control头部设置了stale-while-revalidate=***（***为时间），可以在CDN侧开启SWR开关，当CDN节点缓存的资源过期后，如果客户端请求该资源时过期时间没有超过stale-while-revalidate设置的时间，浏览器仍然返回已缓存的资源，同时cdn节点会回源请求最新的资源并缓存，用户再次请求时就会得到最新的资源。
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  configs.ip_filter.type
    string    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  configs.ip_filter.value
    string    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  configs.referer.type
    string    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  configs.referer.value
    string    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过500个，端口取值范围1-65535。
  configs.referer.include_empty
    boolean    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，true:包含空，false：不包含空，默认值false。
  configs.force_redirect.status
    string    强制跳转开关（on：打开，off：关闭）。
  configs.force_redirect.type
    string    强制跳转类型（http：强制跳转HTTP，https：强制跳转HTTPS）。
  configs.force_redirect.redirect_code
    integer    重定向跳转码301,302。
  configs.compress.status
    string    智能压缩开关（on：开启，off：关闭）。
  configs.compress.type
    string    智能压缩类型（gzip：gzip压缩，br：brotli压缩）。
  configs.compress.file_type
    string    压缩格式，内容总长度不可超过200个字符，
     多种格式用“,”分割，每组内容不可超过50个字符，
    开启状态下，首次传空时默认值为.js,.html,.css,.xml,.json,.shtml,.htm，否则为上次设置的结果。
  configs.compress.compress_min_length
    integer    压缩区间最小范围
  configs.compress.compress_max_length
    integer    压缩区间最大范围
  configs.cache_url_parameter_filter.type
    string    缓存URL参数操作类型：
    - full_url：缓存所有参数；
    - ignore_url_params：忽略所有参数；
    - del_params：忽略指定URL参数；
    - reserve_params：保留指定URL参数。
      > 本接口参数有调整，参数替换如下：
      > - del_params替代del_args。
      > - reserve_params替代reserve_args。
  configs.cache_url_parameter_filter.value
    string    参数值。
  configs.ipv6_accelerate
    integer    ipv6设置，1：打开；0：关闭。
  configs.error_code_cache.[N].code
    integer    **参数解释：**
    需要缓存的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 3xx: 301, 302
    - 4xx: 400, 401, 403, 404, 405, 407, 414, 416, 424, 451
    - 5xx: 500, 501, 502, 503, 504, 509, 514
    
    **默认取值：**
    不涉及
  configs.error_code_cache.[N].ttl
    integer    **参数解释：**
    错误码缓存时间
    **约束限制：**
    不涉及
    **取值范围：**
    0-31536000，单位：秒
    > 3XX及416状态码缓存时间范围为0-20s
    
    **默认取值：**
    不涉及
  configs.origin_range_status
    string    Range回源，开启: on，off:关闭。
  configs.user_agent_filter.type
    string    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  configs.user_agent_filter.value
    string    配置UA黑白名单，当type=off时，非必传。最多配置50条规则，单条规则不超过100个字符，多条规则用“,”分割。
  configs.user_agent_filter.include_empty
    boolean    是否包含空User-Agent，true:包含，false：不包含。空User-Agent是指没有User-Agent字段或者该字段的值为空。如果黑名单且该字段值为true，则表示空User-Agent不允许访问，如果是白名单且该字段值为true，则表示空User-Agent允许访问。设置User-Agent黑名单时，默认值为false，设置User-Agent白名单时，默认值为true。
  configs.user_agent_filter.ua_list.[N]
    array<string>    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  configs.origin_request_url_rewrite.[N].priority
    integer    **参数解释：**
    回源URL改写规则的优先级
    > 数值越大优先级越高，CDN按照优先级高的规则执行URL改写
    
    **约束限制：**
    - 不支持多条回源URL改写规则设置同一优先级
    - 优先级不能输入为空
    
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  configs.origin_request_url_rewrite.[N].match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all: 所有文件
    - file_path: URI路径
    - wildcard: 通配符
    - full_path: 全路径
    
    **默认取值：**
    不涉及
  configs.origin_request_url_rewrite.[N].source_url
    string    **参数解释：**
    需要替换的URI
    **约束限制：**
    匹配方式为“所有文件”时，不支持配置参数
    **取值范围：**
    - 1-512个字符
    - 支持通配符\*匹配，如：/test/\*/\*.mp4
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    **默认取值：**
    不涉及
  configs.origin_request_url_rewrite.[N].target_url
    string    **参数解释：**
    替换后的URI
    **约束限制：**
    **取值范围：**
    - 1-256个字符
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    > 通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）
    
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].match_type
    string    **参数解释：**
    URI的匹配方式
    **约束限制：**
    不涉及
    **取值范围：**
    - file_extension: 文件后缀匹配
    - file_path: 目录路径
    - all: 匹配所有文件
    
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].match_pattern
    string    **参数解释：**
    URI的匹配规则
    **约束限制：**
    match_type为file_extension时：
      - 支持所有格式的文件类型
      - 输入首字符为“.”，以“;”进行分隔
      - 输入的文件后缀名总数不能超过20个
    
    match_type为file_path时：
      - 要求以“/”作为首字符
      - 以“;”进行分隔
      - 输入的目录路径总数不能超过20个
    
    match_type为all时：置空
    
    > 文件名后缀英文字符大、小写代表不同资源
    
    **取值范围：**
    1-512个字符
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].priority
    integer    **参数解释：**
    优先级
    > 数值越大优先级越高
    
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].back_sources.[N].sources_type
    string    **参数解释：**
    源站类型
    **约束限制：**
    不涉及
    **取值范围：**
    - ipaddr: 源站IP
    - domain: 源站域名
    - obs_bucket: OBS桶域名
    
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].back_sources.[N].ip_or_domain
    string    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.flexible_origin.[N].back_sources.[N].obs_bucket_type
    string    **参数解释：**
    OBS桶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - private: 私有桶
    - public: 公有桶
    
    **默认取值：**
    public: 公有桶
  configs.flexible_origin.[N].back_sources.[N].http_port
    integer    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  configs.flexible_origin.[N].back_sources.[N].https_port
    integer    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  configs.flexible_origin.[N].back_sources.[N].origin_protocol
    string    **参数解释：**
    指定CDN回源时的请求协议
    **约束限制：**
    不涉及
    **取值范围：**
    - follow: 协议跟随
    - http: http协议
    - https: https协议
    
    **默认取值：**
    http: http协议
  configs.flexible_origin.[N].back_sources.[N].host_name
    string    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  configs.slice_etag_status
    string    回源是否校验ETag，on：开启，off：关闭。
  configs.origin_receive_timeout
    integer    **参数解释：**
    回源超时时间，单位：秒。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  configs.remote_auth.remote_authentication
    string    是否开启远程鉴权(on：开启，off：关闭)。
  configs.remote_auth.remote_auth_rules.auth_server
    string    可访问的鉴权服务器地址。
    输入的URL必须有“http”或“https”。不能是localhost或127.0.0.1这类本地地址。
    不能是CDN的加速域名。
  configs.remote_auth.remote_auth_rules.request_method
    string    鉴权服务器支持的请求方法，支持GET、POST、HEAD。
  configs.remote_auth.remote_auth_rules.file_type_setting
    string    all（所有文件类型）：所有文件均参与鉴权。
    specific_file（指定文件类型）：指定类型的文件参与鉴权。示例：jpg|MP4。
    文件类型不区分大小写，即：jpg和JPG代表同一种文件类型，多个文件类型用“|”分割。
  configs.remote_auth.remote_auth_rules.specified_file_type
    string    字符总数不能超过512,当file_type_setting等于specific_file时为必选，其余情况为空，
    由大小写字母和数字构成，文件类型用竖线分隔，例如jpg|mp4，只有在必选情况下才会对该字段做校验。
  configs.remote_auth.remote_auth_rules.reserve_args_setting
    string    设置用户请求中需要参与鉴权的参数，可选reserve_all_args（保留所有URL参数）、reserve_specific_args（保留指定URL参数）、ignore_all_args（忽略所有URL参数）。
  configs.remote_auth.remote_auth_rules.reserve_args
    string    当reserve_args_setting等于reserve_specific_args时为必选，其余情况为空，要保留的参数，多个参数用竖线分隔：key1|key2。
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].type
    string    参数类型，custom_var：自定义，nginx_preset_var：预置的变量。
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].key
    string    参数,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].value
    string    取值,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  configs.remote_auth.remote_auth_rules.reserve_headers_setting
    string    设置用户请求中参与鉴权请求头，可选reserve_all_headers（保留所有请求头参数）、reserve_specific_headers（保留指定请求头参数）、ignore_all_headers（忽略所有请求头参数）。
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].type
    string    参数类型，custom_var：自定义，nginx_preset_var：预置的变量。
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].key
    string    参数,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].value
    string    取值,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  configs.remote_auth.remote_auth_rules.auth_success_status
    string    设置鉴权成功时远程鉴权服务器返回给CDN节点的状态码。取值范围：2xx/3xx。
  configs.remote_auth.remote_auth_rules.auth_failed_status
    string    设置鉴权失败时远程鉴权服务器返回给CDN节点的状态码。取值范围：4xx/5xx。
  configs.remote_auth.remote_auth_rules.response_status
    string    设置鉴权失败时CDN节点返回给用户的状态码。取值范围：2xx/3xx/4xx/5xx。
  configs.remote_auth.remote_auth_rules.timeout
    integer    设置鉴权超时时间，即从CDN转发鉴权请求开始，到CDN节点收到远程鉴权服务器返回的结果的时间。单位为毫秒，值为0或50-3000。
  configs.remote_auth.remote_auth_rules.timeout_action
    string    设置鉴权超时后，CDN节点如何处理用户请求。
    pass(鉴权失败放过)：鉴权超时后允许用户请求，返回对应的资源。
    forbid(鉴权失败拒绝)：鉴权超时后拒绝用户请求，返回配置的响应自定义状态码给用户。
  configs.remote_auth.remote_auth_rules.reserve_headers
    string    当reserve_headers_setting等于reserve_specific_headers时为必选，其余情况为空，要保留的请求头，多个请求头用竖线分隔：key1|key2。
  configs.websocket.status
    string    开关，
    on 开启，off 关闭。
  configs.websocket.timeout
    integer    请求建立连接后，会话的保持时间：范围：1-300，单位：秒。
  configs.video_seek.enable_video_seek
    boolean    视频拖拽开关，
    true：开启，false：关闭
     > 当本字段设置为“false”时，查询域名配置接口将不会返回视频拖拽配置信息。
  configs.video_seek.enable_flv_by_time_seek
    boolean    flv时间拖拽开关，
    true：开启，false：关闭。
  configs.video_seek.start_parameter
    string    自定义用户请求URL中视频播放的开始参数，支持使用数字0-9、字符a-z、A-Z，及"_"，长度≤64个字符。
  configs.video_seek.end_parameter
    string    自定义用户请求URL中视频播放的结束参数，支持使用数字0-9、字符a-z、A-Z，及"_"，长度≤64个字符。
  configs.request_limit_rules.[N].status
    string    **参数解释：**
    是否开启请求限速
    - 此为旧接口中的参数，后续将下线
    
    **约束限制：**
    - request_limit_rules字段置空时代表关闭请求限速功能
    - 只支持on，off无效
    
    **取值范围：**
    on
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].priority
    integer    **参数解释：**
    优先级
    > 数值越大优先级越高
    
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all：所有文件
    - catalog：目录
    
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].match_value
    string    **参数解释：**
    匹配类型值
    **约束限制：**
    - 当match_type为all时传空值，例如：""
    - 当match_type为catalog时传目录地址，以“/”作为首字符,例如："/test"
    - 值为catalog的时候必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].type
    string    **参数解释：**
    限速方式
    **约束限制：**
    当前仅支持按流量大小限速，取值为size
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].limit_rate_after
    integer    **参数解释：**
    限速条件
    > 例如：type=size，limit_rate_after=50表示从传输50个字节后开始限速且限速值为limit_rate_value
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-1073741824，单位：byte
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].limit_rate_value
    integer    **参数解释：**
    限速值，即达到限速条件后的最大访问速度
    **约束限制：**
    不涉及
    **取值范围：**
    0-104857600，单位：Bps
    **默认取值：**
    不涉及
  configs.request_limit_rules.[N].limit_time
    string    **参数解释：**
    指明限速的时段
    **约束限制：**
    - 按照每天24小时设置限速时段，格式为：HHMM-HHMM（HH为时，MM为分，时区为UTC+8）
    - 多个时段限速时用“,”分隔，例如：0100-0200,2200-2300
    - 最多可配置10个时段
    
    **取值范围：**
    不涉及
    **默认取值：**
    0000-2400
  configs.ip_frequency_limit.status
    string    状态，on：打开，off：关闭。
  configs.ip_frequency_limit.qps
    integer    访问阈值，单位：次/秒。
  configs.hsts.status
    string    状态，on：打开，off：关闭。
  configs.hsts.max_age
    integer    过期时间,即：响应头“Strict-Transport-Security”在客户端的缓存时间。单位:秒。
  configs.hsts.include_subdomains
    string    包含子域名，on：包含，off：不包含。
  configs.quic.status
    string    状态，on：打开，off：关闭。
  configs.error_code_redirect_rules.[N].error_code
    integer    **参数解释：**
    重定向的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 4xx: 400, 403, 404, 405, 414, 416, 451
    - 5xx: 500, 501, 502, 503, 504
    
    **默认取值：**
    不涉及
  configs.error_code_redirect_rules.[N].execution_mode
    string    **参数解释：**
    执行规则
    **约束限制：**
    不涉及
    **取值范围：**
    - break：如果错误码匹配了当前配置，请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则。
    - redirect：如果错误码匹配了当前配置，请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，将继续匹配剩余规则。
    
    **默认取值：**
    不涉及
  configs.error_code_redirect_rules.[N].target_code
    integer    **参数解释：**
    重定向状态码
    **约束限制：**
    当执行规则选择redirect时，需要配置该参数
    **取值范围：**
    - 301
    - 302
    
    **默认取值：**
    不涉及
  configs.error_code_redirect_rules.[N].target_link
    string    **参数解释：**
    重定向的目标链接
    **约束限制：**
    “执行规则”选择“Break”时：全路径匹配，支持输入一个目标地址，以“/”作为首字符，字符长度不超过512，如：/errorcode.html。
    “执行规则”选择“Redirect”时：输入的URL须以http://或https:// 开头 ，字符长度不超过512，包含完整的域名和路径信息，如：http://example.com/errorcode.html。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.sni.status
    string    是否开启回源SNI，on：打开，off：关闭。
  configs.sni.server_name
    string    CDN节点回源需要访问的源站域名。如test.example.com。
      > 1. 开启回源SNI时必填。
      > 2. 不支持泛域名，仅支持输入数字、“-”、“.”、英文大小写字符。
  configs.request_url_rewrite.[N].condition.match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - catalog: 指定目录下的文件需执行访问URL重写规则
    - full_path: 某个完整路径下的文件需执行访问URL重写规则
    - home_page: 访问域名首页时需执行访问URL重写规则
    - regex: 客户端请求URL中的字符匹配正则表达式时需要执行访问URL重写规则
    
    **默认取值：**
    不涉及
  configs.request_url_rewrite.[N].condition.match_value
    string    **参数解释：**
    匹配内容
    **约束限制：**
    - 当match_type为catalog时，为目录路径，输入要求以“/”作为首字符，以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个
    - 当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，单条全路径缓存规则里仅支持配置一个全路径，如/test/index.html或/test/\*.jpg
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.request_url_rewrite.[N].condition.priority
    integer    **参数解释：**
    访问URL重写规则的优先级
    > 数值越大优先级越高
    
    **约束限制：**
    不支持多条规则设置同一优先级
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  configs.request_url_rewrite.[N].redirect_status_code
    integer    重定向状态码。支持301、302、303、307。
  configs.request_url_rewrite.[N].redirect_url
    string    重定向URL。重定向后的URL，以正斜线（/）开头，不含http://头及域名，如：/test/index.html。
      - 当匹配类型为全路径时，"\*"可以用“$1”捕获，例如：匹配内容为/test/\*.jpg，重定向URL配置为/newtest/$1.jpg，则用户请求/test/11.jpg时，$1捕获11，重定向后请求的URL为/newtest/11.jpg。
  configs.request_url_rewrite.[N].redirect_host
    string    支持将客户端请求重定向到其他域名。
      > 不填时默认为当前域名。
      > 支持字符长度为1-255，必须以http://或https://开头，例如http://www.example.com。
  configs.request_url_rewrite.[N].execution_mode
    string    执行规则：
      - redirect：如果请求的URL匹配了当前规则，该请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，会继续匹配剩余规则。
      - break：如果请求的URL匹配了当前规则，请求将被改写为目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则，此时不支持配置重定向Host和重定向状态码，返回状态码200。
  configs.browser_cache_rules.[N].condition.match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all: 匹配所有文件
    - file_extension: 按文件后缀匹配
    - catalog: 按目录匹配
    - full_path: 全路径匹配
    - home_page: 按首页匹配
    
    **默认取值：**
    不涉及
  configs.browser_cache_rules.[N].condition.match_value
    string    **参数解释：**
    缓存匹配设置
    **约束限制：**
    - 当match_type为all时，置空
    - 当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”进行分隔， 如.jpg,.zip,.exe，并且输入的文 件名后缀总数不超过20个
    - 当match_type为catalog时，为目录，输入要求以“/”作为首字符， 以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个
    - 当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件， “\*”的位置必须在最后一个“/”的后一位，且不能以“*”结尾，单条全路径缓存规则里仅支持配置一个全路径，如/test/index.html或/test/\*.jpg
    - 当match_type为home_page时，置空
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.browser_cache_rules.[N].condition.priority
    integer    **参数解释：**
    浏览器缓存的优先级, 数值越大优先级越高
    **约束限制：**
    不支持多条规则设置同一优先级
    **取值范围：**
    - 1-1000
    
    **默认取值：**
    不涉及
  configs.browser_cache_rules.[N].cache_type
    string    缓存生效类型：
      - follow_origin：遵循源站的缓存策略，即Cache-Control头部的设置，
      - ttl：浏览器缓存遵循当前规则设置的过期时间，
      - never：浏览器不缓存资源。
  configs.browser_cache_rules.[N].ttl
    integer    缓存过期时间，最大支持365天。
      > 当缓存生效类型为ttl时必填。
  configs.browser_cache_rules.[N].ttl_unit
    string    缓存过期时间单位，s：秒；m：分种；h：小时；d：天。
      > 当缓存生效类型为ttl时必填。
  configs.access_area_filter.[N].type
    string    规则类型，黑、白名单二选一。
      - black: 黑名单，如果匹配到黑名单规则，则黑名单所选区域内的用户将无法访问当前资源，返回403状态码。
      - white: 白名单，白名单所选区域以外的用户均无法访问当前资源，返回403状态码。
  configs.access_area_filter.[N].content_type
    string    生效类型。
      - all: 所有文件，所有文件均遵循配置的规则。
      - file_directory: 目录路径，指定目录路径的资源遵循配置的规则。
      - file_path: 全路径，指定路径的资源遵循配置的规则。
  configs.access_area_filter.[N].content_value
    string    生效规则。当content_type为all时，为空或不传。
    当content_type为file_directory时，输入要求以“/”作为首字符，多个目录以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过100个。
    当content_type为file_path时，输入要求以“/”或“\*”作为首字符，支持配置通配符“\*”，通配符不能连续出现且不能超过两个。多个路径以“,”进行分割，如/test/a.txt,/test/b.txt，并且输出的总数不能超过100个。
      > - 不允许配置两条完全一样的白名单或黑名单规则。
      > - 仅允许配置一条生效类型为“所有文件”的规则。
  configs.access_area_filter.[N].area
    string    配置规则适用的区域，多个区域以“,”进行分隔，支持的区域如：CN_IN：中国大陆，AF：阿富汗，IE：爱尔兰，EG：埃及，AU：澳大利亚等。具体的位置编码参见《附录-地理位置编码》查询。
  configs.access_area_filter.[N].exception_ip
    string    例外IP，配置指定IP不执行当前规则。
  configs.client_cert.status
    string    **参数解释：**
    客户端证书配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  configs.client_cert.trusted_cert
    string    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.client_cert.hosts
    string    **参数解释：**
    客户端CA证书指定的域名
    **约束限制：**
    - 如果不配置域名，则CDN会放行所有持有该CA证书的客户端请求
    - 最多可配置100个域名
    - 多个域名用“,”或“|”分隔
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.client_cert.trusted_certs.[N].trusted_cert
    string    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
  configs.client_cert.sm_trusted_certs.[N].trusted_cert
    string    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
  configs.client_cert.sm_cert_hosts
    string    **参数解释：**
    国密证书指定访问的客户端域名
    **约束限制：**
    - 开启国密证书后配置
    - 最多可配置100个域名
    - 多个域名用“|”分隔
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  configs.https_tls_version.tls_version
    string    **参数解释：**
    传输层安全性协议，即TLS版本配置
    **约束限制：**
    - 不可全部关闭
    - 需开启连续或单个版本号，例：不可仅开启TLS1.0/1.2而关闭TLS1.1
    - 多版本开启时，使用“,”拼接，例：TLSv1.1,TLSv1.2
    - 配置TLS版本需要先开启HTTPS国际证书
    
    **取值范围：**
    目前支持TLSv1.0/1.1/1.2/1.3四个版本的协议
    
    **默认取值：**
    不涉及
  configs.https_tls_version.cipher_suite_group
    string    **参数解释：**
    加密算法套件组
    **约束限制：**
    TLS版本仅选择1.0和（或）1.1时，不支持选择强加密套件。
    **取值范围：**
    - default: 默认加密套件
    - general: 一般加密套件
    - strict: 强加密套件
    - custom: 自定义加密套件
    
    **默认取值：**
    不涉及
  configs.https_tls_version.cipher_suite
    string    **参数解释：**
    加密套件
    **约束限制：**
    - 当选择自定义加密套件时，必传
    - 选择多个加密套件是以“,”分隔
    
    **取值范围：**
    - ECDHE-ECDSA-AES128-GCM-SHA256
    - ECDHE-ECDSA-AES256-GCM-SHA384
    - ECDHE-RSA-AES128-GCM-SHA256
    - ECDHE-RSA-AES256-GCM-SHA384
    - DHE-RSA-AES128-GCM-SHA256
    - DHE-RSA-AES256-GCM-SHA384
    - ECDHE-ECDSA-AES128-SHA256
    - ECDHE-ECDSA-AES256-SHA384
    - ECDHE-RSA-AES128-SHA
    - ECDHE-RSA-AES128-SHA256
    - ECDHE-RSA-AES256-SHA
    - ECDHE-RSA-AES256-SHA384
    - DHE-RSA-AES128-SHA
    - DHE-RSA-AES128-SHA256
    - DHE-RSA-AES256-SHA
    - DHE-RSA-AES256-SHA256
    - AES128-GCM-SHA256
    - AES256-GCM-SHA384
    - AES128-SHA256
    - AES256-SHA256
    - ECDHE-ECDSA-CHACHA20-POLY1305
    - ECDHE-RSA-CHACHA20-POLY1305
    - DHE-RSA-CHACHA20-POLY1305
    - ECDHE-ECDSA-AES128-SHA
    - ECDHE-ECDSA-AES256-SHA
    - AES128-SHA
    - AES256-SHA
    - DES-CBC3-SHA
    - RC4-SHA
    
    **默认取值：**
    不涉及
  configs.flow_limit_strategy.[N].strategy_type
    string    **参数解释：**
     用量统计类型
    **约束限制：**
    不涉及
    **取值范围：**
    - instant: 瞬时用量
    - hour: 累计用量（小时）
    - day: 累计用量（天）
    
    **默认取值：**
    不涉及
  configs.flow_limit_strategy.[N].item_type
    string    **参数解释：**
     用量封顶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - bandwidth: 带宽封顶，单位: bit/s
    - traffic: 流量封顶，单位: byte
    
    **默认取值：**
    不涉及
  configs.flow_limit_strategy.[N].limit_value
    integer    **参数解释：**
    用量封顶阈值，域名用量达到该阈值后，将会停用域名
    **约束限制：**
    不涉及
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  configs.flow_limit_strategy.[N].alarm_percent_threshold
    integer    **参数解释：**
    用量告警阈值，域名用量达到该阈值后，将会发送告警
    **约束限制：**
    不涉及
    **取值范围：**
    10-90
    **默认取值：**
    不涉及
  configs.flow_limit_strategy.[N].ban_time
    integer    **参数解释：**
    域名封禁周期
    **约束限制：**
    ban_time设置为0时，表示不自动解封，需要客户手动解封域名
    **取值范围：**
    - 0: 不自动解封
    - 60: 60分钟，即1个小时
    - 720: 720分钟，即12个小时
    - 1440: 1440分钟，即24个小时
    - 4320: 4320分钟，即3天
    
    **默认取值：**
    0
  configs.bandwidth_alarm_strategy.status
    string    **参数解释：**
    带宽告警开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  configs.bandwidth_alarm_strategy.value
    integer    **参数解释：**
    带宽告警阈值，单位：bit/s
    **约束限制：**
    - status为on时必填
    
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
