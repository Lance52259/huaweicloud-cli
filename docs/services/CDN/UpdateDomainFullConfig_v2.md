# UpdateDomainFullConfig

修改域名配置接口，支持修改业务类型、服务范围、备注、IPv6开关、回源方式、回源URL改写、高级回源、Range回源、回源跟随、回源是否校验Etag、回源超时时间、回源请求头、HTTPS配置、TLS版本配置、强制跳转、HSTS、HTTP/2、OCSP Stapling、QUIC、缓存规则、状态码缓存时间、防盗链、IP黑白名单、Use-Agent黑白名单、URL鉴权配置、远程鉴权配置、IP访问限频、HTTP header配置、自定义错误页面配置、智能压缩、请求限速配置、WebSocket配置、视频拖拽、回源SNI、访问URL重写、浏览器缓存过期时间、区域访问控制、客户端证书配置、TLS版本与加密套件配置。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    加速域名。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。
     > 当使用子帐号调用接口时，该参数必传。
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --configs.access_area_filter.[N].area
    optional    string    body    配置规则适用的区域，多个区域以“,”进行分隔，支持的区域如：CN_IN：中国大陆，AF：阿富汗，IE：爱尔兰，EG：埃及，AU：澳大利亚等。具体的位置编码参见《附录-地理位置编码》查询。
  --configs.access_area_filter.[N].content_type
    optional    string    body    生效类型。
      - all: 所有文件，所有文件均遵循配置的规则。
      - file_directory: 目录路径，指定目录路径的资源遵循配置的规则。
      - file_path: 全路径，指定路径的资源遵循配置的规则。
  --configs.access_area_filter.[N].content_value
    optional    string    body    生效规则。当content_type为all时，为空或不传。
    当content_type为file_directory时，输入要求以“/”作为首字符，多个目录以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过100个。
    当content_type为file_path时，输入要求以“/”或“\*”作为首字符，支持配置通配符“\*”，通配符不能连续出现且不能超过两个。多个路径以“,”进行分割，如/test/a.txt,/test/b.txt，并且输出的总数不能超过100个。
      > - 不允许配置两条完全一样的白名单或黑名单规则。
      > - 仅允许配置一条生效类型为“所有文件”的规则。
  --configs.access_area_filter.[N].exception_ip
    optional    string    body    例外IP，配置指定IP不执行当前规则。
  --configs.access_area_filter.[N].type
    optional    string    body    规则类型，黑、白名单二选一。
      - black: 黑名单，如果匹配到黑名单规则，则黑名单所选区域内的用户将无法访问当前资源，返回403状态码。
      - white: 白名单，白名单所选区域以外的用户均无法访问当前资源，返回403状态码。
  --configs.bandwidth_alarm_strategy.status
    optional    string    body    **参数解释：**
    带宽告警开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  --configs.bandwidth_alarm_strategy.value
    optional    integer    body    **参数解释：**
    带宽告警阈值，单位：bit/s
    **约束限制：**
    - status为on时必填
    
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  --configs.browser_cache_rules.[N].cache_type
    optional    string    body    缓存生效类型：
      - follow_origin：遵循源站的缓存策略，即Cache-Control头部的设置，
      - ttl：浏览器缓存遵循当前规则设置的过期时间，
      - never：浏览器不缓存资源。
  --configs.browser_cache_rules.[N].condition.match_type
    optional    string    body    **参数解释：**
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
  --configs.browser_cache_rules.[N].condition.match_value
    optional    string    body    **参数解释：**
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
  --configs.browser_cache_rules.[N].condition.priority
    optional    integer    body    **参数解释：**
    浏览器缓存的优先级, 数值越大优先级越高
    **约束限制：**
    不支持多条规则设置同一优先级
    **取值范围：**
    - 1-1000
    
    **默认取值：**
    不涉及
  --configs.browser_cache_rules.[N].ttl
    optional    integer    body    缓存过期时间，最大支持365天。
      > 当缓存生效类型为ttl时必填。
  --configs.browser_cache_rules.[N].ttl_unit
    optional    string    body    缓存过期时间单位，s：秒；m：分种；h：小时；d：天。
      > 当缓存生效类型为ttl时必填。
  --configs.business_type
    optional    string    body    **参数解释：**
    业务类型
    **约束限制：**
    暂不支持“全站加速”变更为其它业务类型
    **取值范围：**
    - web: 网站加速
    - download: 文件下载加速
    - video: 点播加速
    
    **默认取值：**
    不涉及
  --configs.cache_rules.[N].follow_origin
    optional    string    body    **参数解释：**
    缓存过期时间来源，设置CDN节点的缓存遵循源站还是CDN侧的配置
    **约束限制：**
    不涉及
    **取值范围：**
    - on: CDN节点的缓存过期时间遵循源站的设置
    - off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
    - min_ttl: CDN节点的缓存过期时间取缓存规则和源站二者的最小值
    
    **默认取值：**
    off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
  --configs.cache_rules.[N].force_cache
    optional    string    body    **参数解释：**
    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段
    **约束限制：**
    强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节
    **取值范围：**
    - on: 打开强制缓存
    - off: 关闭强制缓存
    
    **默认取值：**
    off: 关闭强制缓存
  --configs.cache_rules.[N].match_type
    optional    string    body    **参数解释：**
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
  --configs.cache_rules.[N].match_value
    optional    string    body    **参数解释：**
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
  --configs.cache_rules.[N].priority
    optional    integer    body    **参数解释：**
    缓存规则的优先级，数值越大，优先级越高
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.cache_rules.[N].stale_while_revalidate
    optional    string    body    **参数解释：**
    如果您的源站的Cache-Control头部设置了stale-while-revalidate=***（***为时间），可以在CDN侧开启SWR开关，当CDN节点缓存的资源过期后，如果客户端请求该资源时过期时间没有超过stale-while-revalidate设置的时间，浏览器仍然返回已缓存的资源，同时cdn节点会回源请求最新的资源并缓存，用户再次请求时就会得到最新的资源。
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  --configs.cache_rules.[N].ttl
    optional    integer    body    **参数解释：**
    资源在CDN节点的缓存过期时间，单位由ttl_unit参数指定
    **约束限制：**
    最大支持365天
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    **参数解释：**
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
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    **参数解释：**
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
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    **参数解释：**
    URL参数值
    **约束限制：**
    - 最多配置30条参数值
    - 以“,”或“;”分隔
    - 当url_parameter_type为del_params或reserve_params时必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.cache_url_parameter_filter.type
    optional    string    body    缓存URL参数操作类型：
    - full_url：缓存所有参数；
    - ignore_url_params：忽略所有参数；
    - del_params：忽略指定URL参数；
    - reserve_params：保留指定URL参数。
      > 本接口参数有调整，参数替换如下：
      > - del_params替代del_args。
      > - reserve_params替代reserve_args。
  --configs.cache_url_parameter_filter.value
    optional    string    body    参数值，多个参数使用分号分隔。
  --configs.client_cert.hosts
    optional    string    body    **参数解释：**
    客户端CA证书指定的域名
    **约束限制：**
    - 如果不配置域名，则CDN会放行所有持有该CA证书的客户端请求
    - 最多可配置100个域名
    - 多个域名用“,”或“|”分隔
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.client_cert.sm_cert_hosts
    optional    string    body    **参数解释：**
    国密证书指定访问的客户端域名
    **约束限制：**
    - 开启国密证书后配置
    - 最多可配置100个域名
    - 多个域名用“|”分隔
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.client_cert.sm_trusted_certs.[N].trusted_cert
    optional    string    body    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
  --configs.client_cert.status
    optional    string    body    **参数解释：**
    客户端证书配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --configs.client_cert.trusted_cert
    optional    string    body    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.client_cert.trusted_certs.[N].trusted_cert
    optional    string    body    **参数解释：**
    客户端CA证书的内容
    **约束限制：**
    仅支持PEM格式
    **取值范围：**
    不涉及
  --configs.compress.compress_max_length
    optional    integer    body    压缩区间最大范围
  --configs.compress.compress_min_length
    optional    integer    body    压缩区间最小范围
  --configs.compress.file_type
    optional    string    body    压缩格式，内容总长度不可超过200个字符，
     多种格式用“,”分割，每组内容不可超过50个字符，
    开启状态下，首次传空时默认值为.js,.html,.css,.xml,.json,.shtml,.htm，否则为上次设置的结果。
  --configs.compress.status
    optional    string    body    智能压缩开关（on：开启，off：关闭）。
  --configs.compress.type
    optional    string    body    智能压缩类型（gzip：gzip压缩，br：brotli压缩）。
  --configs.error_code_cache.[N].code
    optional    integer    body    **参数解释：**
    需要缓存的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 3xx: 301, 302
    - 4xx: 400, 401, 403, 404, 405, 407, 414, 416, 424, 451
    - 5xx: 500, 501, 502, 503, 504, 509, 514
    
    **默认取值：**
    不涉及
  --configs.error_code_cache.[N].ttl
    optional    integer    body    **参数解释：**
    错误码缓存时间
    **约束限制：**
    不涉及
    **取值范围：**
    0-31536000，单位：秒
    > 3XX及416状态码缓存时间范围为0-20s
    
    **默认取值：**
    不涉及
  --configs.error_code_redirect_rules.[N].error_code
    optional    integer    body    **参数解释：**
    重定向的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 4xx: 400, 403, 404, 405, 414, 416, 451
    - 5xx: 500, 501, 502, 503, 504
    
    **默认取值：**
    不涉及
  --configs.error_code_redirect_rules.[N].execution_mode
    optional    string    body    **参数解释：**
    执行规则
    **约束限制：**
    不涉及
    **取值范围：**
    - break：如果错误码匹配了当前配置，请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则。
    - redirect：如果错误码匹配了当前配置，请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，将继续匹配剩余规则。
    
    **默认取值：**
    不涉及
  --configs.error_code_redirect_rules.[N].target_code
    optional    integer    body    **参数解释：**
    重定向状态码
    **约束限制：**
    当执行规则选择redirect时，需要配置该参数
    **取值范围：**
    - 301
    - 302
    
    **默认取值：**
    不涉及
  --configs.error_code_redirect_rules.[N].target_link
    optional    string    body    **参数解释：**
    重定向的目标链接
    **约束限制：**
    “执行规则”选择“Break”时：全路径匹配，支持输入一个目标地址，以“/”作为首字符，字符长度不超过512，如：/errorcode.html。
    “执行规则”选择“Redirect”时：输入的URL须以http://或https:// 开头 ，字符长度不超过512，包含完整的域名和路径信息，如：http://example.com/errorcode.html。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.flexible_origin.[N].back_sources.[N].host_name
    optional    string    body    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  --configs.flexible_origin.[N].back_sources.[N].http_port
    optional    integer    body    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  --configs.flexible_origin.[N].back_sources.[N].https_port
    optional    integer    body    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  --configs.flexible_origin.[N].back_sources.[N].ip_or_domain
    optional    string    body    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.flexible_origin.[N].back_sources.[N].obs_bucket_type
    optional    string    body    **参数解释：**
    OBS桶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - private: 私有桶
    - public: 公有桶
    
    **默认取值：**
    public: 公有桶
  --configs.flexible_origin.[N].back_sources.[N].origin_protocol
    optional    string    body    **参数解释：**
    指定CDN回源时的请求协议
    **约束限制：**
    不涉及
    **取值范围：**
    - follow: 协议跟随
    - http: http协议
    - https: https协议
    
    **默认取值：**
    http: http协议
  --configs.flexible_origin.[N].back_sources.[N].sources_type
    optional    string    body    **参数解释：**
    源站类型
    **约束限制：**
    不涉及
    **取值范围：**
    - ipaddr: 源站IP
    - domain: 源站域名
    - obs_bucket: OBS桶域名
    
    **默认取值：**
    不涉及
  --configs.flexible_origin.[N].match_pattern
    optional    string    body    **参数解释：**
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
  --configs.flexible_origin.[N].match_type
    optional    string    body    **参数解释：**
    URI的匹配方式
    **约束限制：**
    不涉及
    **取值范围：**
    - file_extension: 文件后缀匹配
    - file_path: 目录路径
    - all: 匹配所有文件
    
    **默认取值：**
    不涉及
  --configs.flexible_origin.[N].priority
    optional    integer    body    **参数解释：**
    优先级
    > 数值越大优先级越高
    
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.flow_limit_strategy.[N].alarm_percent_threshold
    optional    integer    body    **参数解释：**
    用量告警阈值，域名用量达到该阈值后，将会发送告警
    **约束限制：**
    不涉及
    **取值范围：**
    10-90
    **默认取值：**
    不涉及
  --configs.flow_limit_strategy.[N].ban_time
    optional    integer    body    **参数解释：**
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
  --configs.flow_limit_strategy.[N].item_type
    optional    string    body    **参数解释：**
     用量封顶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - bandwidth: 带宽封顶，单位: bit/s
    - traffic: 流量封顶，单位: byte
    
    **默认取值：**
    不涉及
  --configs.flow_limit_strategy.[N].limit_value
    optional    integer    body    **参数解释：**
    用量封顶阈值，域名用量达到该阈值后，将会停用域名
    **约束限制：**
    不涉及
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  --configs.flow_limit_strategy.[N].strategy_type
    optional    string    body    **参数解释：**
     用量统计类型
    **约束限制：**
    不涉及
    **取值范围：**
    - instant: 瞬时用量
    - hour: 累计用量（小时）
    - day: 累计用量（天）
    
    **默认取值：**
    不涉及
  --configs.force_redirect.redirect_code
    optional    integer    body    重定向跳转码301,302。
  --configs.force_redirect.status
    optional    string    body    强制跳转开关（on：打开，off：关闭）。
  --configs.force_redirect.type
    optional    string    body    强制跳转类型（http：强制跳转HTTP，https：强制跳转HTTPS）。
  --configs.hsts.include_subdomains
    optional    string    body    包含子域名，on：包含，off：不包含。
      > status参数为on时，必传。
  --configs.hsts.max_age
    optional    integer    body    过期时间,即：响应头“Strict-Transport-Security”在客户端的缓存时间。单位:秒,取值范围:0-63072000。
     > status参数为on时，必传。
  --configs.hsts.status
    optional    string    body    状态，on：打开，off：关闭。
  --configs.http_response_header.[N].action
    optional    string    body    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  --configs.http_response_header.[N].name
    optional    string    body    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  --configs.http_response_header.[N].value
    optional    string    body    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  --configs.https.certificate_name
    optional    string    body    证书名字，长度限制为3-64字符。
     > 当证书开启时必传。
  --configs.https.certificate_source
    optional    integer    body    证书来源，0：自有证书。2：SCM证书。
     > 证书开启时必传
  --configs.https.certificate_type
    optional    string    body    证书类型，server：国际证书；server_sm：国密证书。
  --configs.https.certificate_value
    optional    string    body    HTTPS协议使用的证书内容，当证书开启时必传。
     > PEM编码格式。
  --configs.https.certificates.[N].certificate_name
    optional    string    body    证书名字，长度限制为3-64字符。
  --configs.https.certificates.[N].certificate_source
    optional    integer    body    证书来源，0：自有证书。2：SCM证书。
  --configs.https.certificates.[N].certificate_type
    optional    string    body    证书类型，server：国际证书；server_sm：国密证书。
  --configs.https.certificates.[N].certificate_value
    optional    string    body    HTTPS协议使用的证书内容。
     > PEM编码格式。
  --configs.https.certificates.[N].enc_certificate_value
    optional    string    body    加密证书内容，证书类型为国密证书时必传。
     > PEM编码格式。
  --configs.https.certificates.[N].enc_private_key
    optional    string    body    加密私钥内容，证书类型为国密证书时必传。
     > PEM编码格式。
  --configs.https.certificates.[N].private_key
    optional    string    body    HTTPS协议使用的私钥。
     > PEM编码格式。
  --configs.https.certificates.[N].scm_certificate_id
    optional    string    body    SCM证书id
  --configs.https.enc_certificate_value
    optional    string    body    加密证书内容，证书类型为国密证书时必传。
     > PEM编码格式。
  --configs.https.enc_private_key
    optional    string    body    加密私钥内容，证书类型为国密证书时必传。
     > PEM编码格式。
  --configs.https.http2_status
    optional    string    body    是否使用HTTP2.0，on：是，off：否。
     > 默认关闭，https_status=off时，该值不生效。
  --configs.https.https_status
    optional    string    body    HTTPS证书是否启用，on：开启，off：关闭。
  --configs.https.ocsp_stapling_status
    optional    string    body    是否开启ocsp stapling,on：是，off：否。
  --configs.https.private_key
    optional    string    body    HTTPS协议使用的私钥，当证书开启时必传。
     > PEM编码格式。
  --configs.https.scm_certificate_id
    optional    string    body    SCM证书id
  --configs.https.tls_version
    optional    string    body    传输层安全性协议，
    目前支持TLSv1.0/1.1/1.2/1.3四个版本的协议，CDN默认开启TLS1.1/1.2/1.3，不可全部关闭。
     > 1.需开启连续或单个版本号，例：不可仅开启TLS1.0/1.2而关闭TLS1.1。
     > 2.多版本开启时，使用逗号拼接传输，例：TLSv1.1,TLSv1.2。
  --configs.https_tls_version.cipher_suite
    optional    string    body    **参数解释：**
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
  --configs.https_tls_version.cipher_suite_group
    optional    string    body    **参数解释：**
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
  --configs.https_tls_version.tls_version
    optional    string    body    **参数解释：**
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
  --configs.ip_filter.type
    optional    string    body    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  --configs.ip_filter.value
    optional    string    body    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  --configs.ip_frequency_limit.qps
    optional    integer    body    访问阈值,单位：次/秒，取值范围：1-100000。
      > 当开启ip限频时，访问阈值必填。
  --configs.ip_frequency_limit.status
    optional    string    body    状态，on：打开，off：关闭。
  --configs.ipv6_accelerate
    optional    integer    body    **参数解释：**
    配置客户端用IPv6协议访问CDN节点
    **约束限制：**
    不涉及
    **取值范围：**
    - 1: 开启
    - 0: 关闭
    
    **默认取值：**
    不涉及
  --configs.origin_follow302_status
    optional    string    body    **参数解释：**
    开启回源跟随，当源站地址因业务需求做了301/302 重定向，CDN节点会先跳转到301/302对应地址获取资源，缓存后再返回给用户
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --configs.origin_protocol
    optional    string    body    **参数解释：**
    指定CDN回源时的请求协议
    **约束限制：**
    不涉及
    **取值范围：**
    - follow: 协议跟随
    - http: http协议
    - https: https协议
    
    **默认取值：**
    http: http协议
  --configs.origin_range_status
    optional    string    body    **参数解释：**
    Range回源，开启后，源站在收到CDN节点回源请求时，根据HTTP请求头中的Range信息返回指定范围的数据给CDN节点
    **约束限制：**
    开启Range回源的前提是您的源站支持Range请求，即HTTP请求头中包含Range字段，否则可能导致回源失败
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --configs.origin_receive_timeout
    optional    integer    body    **参数解释：**
    自定义设置CDN节点回源时的超时时间，请求超时即表示此次回源失败
    **约束限制：**
    不涉及
    **取值范围：**
    5-300，单位：秒
    **默认取值：**
    不涉及
  --configs.origin_request_header.[N].action
    optional    string    body    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  --configs.origin_request_header.[N].name
    optional    string    body    设置回源请求头参数。格式要求：由数字，大小写字母，中划线组成，只能以字母开头。
  --configs.origin_request_header.[N].value
    optional    string    body    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1-512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  --configs.origin_request_url_rewrite.[N].match_type
    optional    string    body    **参数解释：**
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
  --configs.origin_request_url_rewrite.[N].priority
    optional    integer    body    **参数解释：**
    回源URL改写规则的优先级
    > 数值越大优先级越高，CDN按照优先级高的规则执行URL改写
    
    **约束限制：**
    - 不支持多条回源URL改写规则设置同一优先级
    - 优先级不能输入为空
    
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.origin_request_url_rewrite.[N].source_url
    optional    string    body    **参数解释：**
    需要替换的URI
    **约束限制：**
    匹配方式为“所有文件”时，不支持配置参数
    **取值范围：**
    - 1-512个字符
    - 支持通配符\*匹配，如：/test/\*/\*.mp4
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    **默认取值：**
    不涉及
  --configs.origin_request_url_rewrite.[N].target_url
    optional    string    body    **参数解释：**
    替换后的URI
    **约束限制：**
    **取值范围：**
    - 1-256个字符
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    > 通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）
    
    **默认取值：**
    不涉及
  --configs.quic.status
    optional    string    body    状态，on：打开，off：关闭。
  --configs.referer.include_empty
    optional    boolean    body    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，true:包含空，false：不包含空，默认值false。
  --configs.referer.type
    optional    string    body    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  --configs.referer.value
    optional    string    body    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过500个，端口取值范围1-65535。
  --configs.remark
    optional    string    body    **参数解释：**
    域名备注信息
    **约束限制：**
    不涉及
    **取值范围：**
    0-10000个字符
    **默认取值：**
    不涉及
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].key
    optional    string    body    参数,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].type
    optional    string    body    参数类型，custom_var：自定义，nginx_preset_var：预置的变量。
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].value
    optional    string    body    取值,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].key
    optional    string    body    参数,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].type
    optional    string    body    参数类型，custom_var：自定义，nginx_preset_var：预置的变量。
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].value
    optional    string    body    取值,长度支持1-256，由数字0-9、字符a-z、A-Z，及特殊字符._-*#%|+^@?=组成。
  --configs.remote_auth.remote_auth_rules.auth_failed_status
    optional    string    body    设置鉴权失败时远程鉴权服务器返回给CDN节点的状态码。取值范围：4xx/5xx。
  --configs.remote_auth.remote_auth_rules.auth_server
    optional    string    body    可访问的鉴权服务器地址。
    输入的URL必须有“http”或“https”。不能是localhost或127.0.0.1这类本地地址。
    不能是CDN的加速域名。
  --configs.remote_auth.remote_auth_rules.auth_success_status
    optional    string    body    设置鉴权成功时远程鉴权服务器返回给CDN节点的状态码。取值范围：2xx/3xx。
  --configs.remote_auth.remote_auth_rules.file_type_setting
    optional    string    body    all（所有文件类型）：所有文件均参与鉴权。
    specific_file（指定文件类型）：指定类型的文件参与鉴权。示例：jpg|MP4。
    文件类型不区分大小写，即：jpg和JPG代表同一种文件类型，多个文件类型用“|”分割。
  --configs.remote_auth.remote_auth_rules.request_method
    optional    string    body    鉴权服务器支持的请求方法，支持GET、POST、HEAD。
  --configs.remote_auth.remote_auth_rules.reserve_args
    optional    string    body    当reserve_args_setting等于reserve_specific_args时为必选，其余情况为空，要保留的参数，多个参数用竖线分隔：key1|key2。
  --configs.remote_auth.remote_auth_rules.reserve_args_setting
    optional    string    body    设置用户请求中需要参与鉴权的参数，可选reserve_all_args（保留所有URL参数）、reserve_specific_args（保留指定URL参数）、ignore_all_args（忽略所有URL参数）。
  --configs.remote_auth.remote_auth_rules.reserve_headers
    optional    string    body    当reserve_headers_setting等于reserve_specific_headers时为必选，其余情况为空，要保留的请求头，多个请求头用竖线分隔：key1|key2。
  --configs.remote_auth.remote_auth_rules.reserve_headers_setting
    optional    string    body    设置用户请求中参与鉴权请求头，可选reserve_all_headers（保留所有请求头参数）、reserve_specific_headers（保留指定请求头参数）、ignore_all_headers（忽略所有请求头参数）。
  --configs.remote_auth.remote_auth_rules.response_status
    optional    string    body    设置鉴权失败时CDN节点返回给用户的状态码。取值范围：2xx/3xx/4xx/5xx。
  --configs.remote_auth.remote_auth_rules.specified_file_type
    optional    string    body    字符总数不能超过512,当file_type_setting等于specific_file时为必选，其余情况为空，
    由大小写字母和数字构成，文件类型用竖线分隔，例如jpg|mp4，只有在必选情况下才会对该字段做校验。
  --configs.remote_auth.remote_auth_rules.timeout
    optional    integer    body    设置鉴权超时时间，即从CDN转发鉴权请求开始，到CDN节点收到远程鉴权服务器返回的结果的时间。单位为毫秒，值为0或50-3000。
  --configs.remote_auth.remote_auth_rules.timeout_action
    optional    string    body    设置鉴权超时后，CDN节点如何处理用户请求。
    pass(鉴权失败放过)：鉴权超时后允许用户请求，返回对应的资源。
    forbid(鉴权失败拒绝)：鉴权超时后拒绝用户请求，返回配置的响应自定义状态码给用户。
  --configs.remote_auth.remote_authentication
    optional    string    body    是否开启远程鉴权(on：开启，off：关闭)。
  --configs.request_limit_rules.[N].limit_rate_after
    optional    integer    body    **参数解释：**
    限速条件
    > 例如：type=size，limit_rate_after=50表示从传输50个字节后开始限速且限速值为limit_rate_value
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-1073741824，单位：byte
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].limit_rate_value
    optional    integer    body    **参数解释：**
    限速值，即达到限速条件后的最大访问速度
    **约束限制：**
    不涉及
    **取值范围：**
    0-104857600，单位：Bps
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].limit_time
    optional    string    body    **参数解释：**
    指明限速的时段
    **约束限制：**
    - 按照每天24小时设置限速时段，格式为：HHMM-HHMM（HH为时，MM为分，时区为UTC+8）
    - 多个时段限速时用“,”分隔，例如：0100-0200,2200-2300
    - 最多可配置10个时段
    
    **取值范围：**
    不涉及
    **默认取值：**
    0000-2400
  --configs.request_limit_rules.[N].match_type
    optional    string    body    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all：所有文件
    - catalog：目录
    
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].match_value
    optional    string    body    **参数解释：**
    匹配类型值
    **约束限制：**
    - 当match_type为all时传空值，例如：""
    - 当match_type为catalog时传目录地址，以“/”作为首字符,例如："/test"
    - 值为catalog的时候必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].priority
    optional    integer    body    **参数解释：**
    优先级
    > 数值越大优先级越高
    
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].status
    optional    string    body    **参数解释：**
    是否开启请求限速
    - 此为旧接口中的参数，后续将下线
    
    **约束限制：**
    - request_limit_rules字段置空时代表关闭请求限速功能
    - 只支持on，off无效
    
    **取值范围：**
    on
    **默认取值：**
    不涉及
  --configs.request_limit_rules.[N].type
    optional    string    body    **参数解释：**
    限速方式
    **约束限制：**
    当前仅支持按流量大小限速，取值为size
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.request_url_rewrite.[N].condition.match_type
    optional    string    body    **参数解释：**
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
  --configs.request_url_rewrite.[N].condition.match_value
    optional    string    body    **参数解释：**
    匹配内容
    **约束限制：**
    - 当match_type为catalog时，为目录路径，输入要求以“/”作为首字符，以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个
    - 当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，单条全路径缓存规则里仅支持配置一个全路径，如/test/index.html或/test/\*.jpg
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.request_url_rewrite.[N].condition.priority
    optional    integer    body    **参数解释：**
    访问URL重写规则的优先级
    > 数值越大优先级越高
    
    **约束限制：**
    不支持多条规则设置同一优先级
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.request_url_rewrite.[N].execution_mode
    optional    string    body    执行规则：
      - redirect：如果请求的URL匹配了当前规则，该请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，会继续匹配剩余规则。
      - break：如果请求的URL匹配了当前规则，请求将被改写为目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则，此时不支持配置重定向Host和重定向状态码，返回状态码200。
  --configs.request_url_rewrite.[N].redirect_host
    optional    string    body    支持将客户端请求重定向到其他域名。
      > 不填时默认为当前域名。
      > 支持字符长度为1-255，必须以http://或https://开头，例如http://www.example.com。
  --configs.request_url_rewrite.[N].redirect_status_code
    optional    integer    body    重定向状态码。支持301、302、303、307。
  --configs.request_url_rewrite.[N].redirect_url
    optional    string    body    重定向URL。重定向后的URL，以正斜线（/）开头，不含http://头及域名，如：/test/index.html。
      - 当匹配类型为全路径时，"\*"可以用“$1”捕获，例如：匹配内容为/test/\*.jpg，重定向URL配置为/newtest/$1.jpg，则用户请求/test/11.jpg时，$1捕获11，重定向后请求的URL为/newtest/11.jpg。
  --configs.service_area
    optional    string    body    **参数解释：**
    加速域名的服务范围，客户端访问将会调度到服务范围内的CDN节点，可根据用户聚集区域选择合适的范围
    **约束限制：**
    - 暂不支持“中国大陆”与“中国大陆境外”互相直接切换
    - 服务范围修改为中国大陆或全球时，加速域名需要到工信部备案
    
    **取值范围：**
    - mainland_china：中国大陆
    - global：全球
    - outside_mainland_china：中国大陆境外
    
    **默认取值：**
    不涉及
  --configs.slice_etag_status
    optional    string    body    **参数解释：**
    回源是否校验ETag，开启此项配置后，当用户再次请求节点已缓存资源时，会将ETag的值加入到判断资源是否过期的逻辑
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --configs.sni.server_name
    optional    string    body    CDN节点回源需要访问的源站域名。如test.example.com。
      > 1. 开启回源SNI时必填。
      > 2. 不支持泛域名，仅支持输入数字、“-”、“.”、英文大小写字符。
  --configs.sni.status
    optional    string    body    是否开启回源SNI，on：打开，off：关闭。
  --configs.sources.[N].bucket_access_key
    optional    string    body    **参数解释：**
    第三方对象存储访问密钥ID，即AK
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.sources.[N].bucket_name
    optional    string    body    **参数解释：**
    第三方对象存储名称
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.sources.[N].bucket_region
    optional    string    body    **参数解释：**
    第三方对象存储区域
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.sources.[N].bucket_secret_key
    optional    string    body    **参数解释：**
    第三方对象存储私密访问密钥，即SK
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.sources.[N].host_name
    optional    string    body    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  --configs.sources.[N].http_port
    optional    integer    body    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  --configs.sources.[N].https_port
    optional    integer    body    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  --configs.sources.[N].obs_bucket_type
    optional    string    body    **参数解释：**
    OBS回源鉴权开关，适用于OBS桶源站场景，如果桶需要带鉴权访问，则需要打开OBS回源鉴权开关。如此，CDN节点回源时会携带鉴权信息，鉴权信息与OBS桶不匹配时，回源失败，避免非授权的请求盗刷流量
    **约束限制：**
    源站类型是“OBS桶域名”时需要传该参数
    **取值范围：**
    - private: 开启回源鉴权开关
    - public: 关闭回源鉴权开关
    
    **默认取值：**
    public: 关闭回源鉴权开关
  --configs.sources.[N].obs_web_hosting_status
    optional    string    body    **参数解释：**
    是否开启静态网站托管功能，如果您的源站是OBS桶域名且配置了静态网站托管，开启该功能后，客户端即可访问静态网站托管页面
    > 开启该功能后将自动给桶源站地址加上website字段，如果地址中已有website字段，该参数不生效
    **约束限制：**
    - 源站类型为obs_bucket时需要传该参数
    - 只有当源站OBS桶已经开启静态网站托管时，才可开启，否则将导致业务异常
    
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --configs.sources.[N].origin_addr
    optional    string    body    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.sources.[N].origin_type
    optional    string    body    **参数解释：**
    源站类型
    **约束限制：**
    不涉及
    **取值范围：**
    - ipaddr: 源站IP
    - domain: 源站域名
    - obs_bucket: OBS桶域名
    - third_bucket: 第三方桶，使用该源站类型需要提交工单申请
    
    **默认取值：**
    不涉及
  --configs.sources.[N].priority
    optional    integer    body    **参数解释：**
    源站优先级
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --configs.sources.[N].weight
    optional    integer    body    **参数解释：**
    权重
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  --configs.url_auth.backup_key
    optional    string    body    鉴权KEY（备）
    由6-32位大小写字母、数字构成。
  --configs.url_auth.expire_time
    optional    integer    body    过期时间：范围：0-31536000单位为秒。
  --configs.url_auth.inherit_config.inherit_time_type
    optional    string    body    鉴权继承的文件类型时间,
    sys_time：当前系统时间，parent_url_time：与m3u8和mpd访问链接保持一致。
     > 开启鉴权继承时，该参数必填。
  --configs.url_auth.inherit_config.inherit_type
    optional    string    body    **参数解释：**
    为m3u8/mpd索引文件下的ts/mp4文件添加鉴权参数，解决因鉴权不通过导致的ts/mp4文件无法播放的问题
    **约束限制：**
    - 输入多个参数时用“,”分隔，例如“m3u8,mpd”
    - 开启鉴权继承时，该参数必填
    
    **取值范围：**
    - m3u8
    - mpd
    
    **默认取值：**
    不涉及
  --configs.url_auth.inherit_config.status
    optional    string    body    是否开启鉴权继承，on：开启,off：关闭。
  --configs.url_auth.key
    optional    string    body    鉴权KEY
    由6-32位大小写字母、数字构成。
  --configs.url_auth.match_rule
    optional    string    body    鉴权文件匹配规则，当match_type为all时，置空。当match_type为include_file_extension或exclude_file_extension时，输入文件后缀，后缀以“.”为首字符，多个后缀以“,”分隔，如.jpg,.zip,.exe。
  --configs.url_auth.match_type
    optional    string    body    鉴权范围
    - all：所有文件
    - include_file_extension：指定后缀文件参与鉴权
    - exclude_file_extension：指定后缀文件不参与鉴权
  --configs.url_auth.sign_arg
    optional    string    body    鉴权参数：1-100位可以由大小写字母、数字、下划线构成（不能以数字开头）。
  --configs.url_auth.sign_method
    optional    string    body    加密的算法
    可选择md5或sha256。
  --configs.url_auth.status
    optional    string    body    是否开启URL鉴权，on：开启,off：关闭。
  --configs.url_auth.time_arg
    optional    string    body    时间参数名称：当type为“type_c2”时，该字段可选。由1-100个字符组成。必须以字母开头，后面可以衔接任意数字、字母和下划线，不允许出现其他特殊符号。鉴权方式为C2时，不传或传空默认设置为“timestamp”。
  --configs.url_auth.time_format
    optional    string    body    时间格式
    dec：十进制
    hex：十六进制
    鉴权方式A：只支持十进制
    鉴权方式B：只支持十进制
    鉴权方式C1：只支持十六进制鉴权方式
    鉴权方式C2：支持十进制/十六进制
  --configs.url_auth.type
    optional    string    body    鉴权方式
    type_a：鉴权方式A
    type_b：鉴权方式B
    type_c1：鉴权方式C1
    type_c2：鉴权方式C2
  --configs.user_agent_filter.include_empty
    optional    boolean    body    是否包含空User-Agent，true:包含，false：不包含。空User-Agent是指没有User-Agent字段或者该字段的值为空。如果黑名单且该字段值为true，则表示空User-Agent不允许访问，如果是白名单且该字段值为true，则表示空User-Agent允许访问。设置User-Agent黑名单时，默认值为false，设置User-Agent白名单时，默认值为true。
  --configs.user_agent_filter.type
    optional    string    body    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  --configs.user_agent_filter.ua_list.[N]
    optional    array<string>    body    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  --configs.user_agent_filter.value
    optional    string    body    配置UA黑白名单，当type=off时，非必传。最多配置50条规则，单条规则不超过100个字符，多条规则用“,”分割。
  --configs.video_seek.enable_flv_by_time_seek
    optional    boolean    body    flv时间拖拽开关，
    true：开启，false：关闭。
  --configs.video_seek.enable_video_seek
    optional    boolean    body    视频拖拽开关，
    true：开启，false：关闭
     > 当本字段设置为“false”时，查询域名配置接口将不会返回视频拖拽配置信息。
  --configs.video_seek.end_parameter
    optional    string    body    自定义用户请求URL中视频播放的结束参数，支持使用数字0-9、字符a-z、A-Z，及"_"，长度≤64个字符。
  --configs.video_seek.start_parameter
    optional    string    body    自定义用户请求URL中视频播放的开始参数，支持使用数字0-9、字符a-z、A-Z，及"_"，长度≤64个字符。
  --configs.websocket.status
    optional    string    body    开关，
    on 开启，off 关闭。
  --configs.websocket.timeout
    optional    integer    body    请求建立连接后，会话的保持时间：范围：1-300，单位：秒。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateDomainFullConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainFullConfig/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configs": {
      "access_area_filter": [
        {
          "area": "CN_IN,AF",
          "content_type": "file_directory",
          "content_value": "/test/folder01,/test/folder02",
          "exception_ip": "0.0.0.0",
          "type": "black"
        }
      ],
      "bandwidth_alarm_strategy": {
        "status": "string",
        "value": 0
      },
      "browser_cache_rules": [
        {
          "cache_type": "ttl",
          "condition": {
            "match_type": "full_path",
            "match_value": "/test/*.jpg",
            "priority": 10
          },
          "ttl": 20,
          "ttl_unit": "h"
        }
      ],
      "business_type": "web",
      "cache_rules": [
        {
          "follow_origin": "string",
          "force_cache": "string",
          "match_type": "string",
          "match_value": "string",
          "priority": 0,
          "stale_while_revalidate": "string",
          "ttl": 0,
          "ttl_unit": "string",
          "url_parameter_type": "string",
          "url_parameter_value": "string"
        }
      ],
      "cache_url_parameter_filter": {
        "type": "del_params",
        "value": "key1;key2"
      },
      "client_cert": {
        "hosts": "string",
        "sm_cert_hosts": "string",
        "sm_trusted_certs": [
          {
            "trusted_cert": "string"
          }
        ],
        "status": "string",
        "trusted_cert": "string",
        "trusted_certs": [
          {
            "trusted_cert": "string"
          }
        ]
      },
      "compress": {
        "compress_max_length": 0,
        "compress_min_length": 0,
        "file_type": "string",
        "status": "string",
        "type": "string"
      },
      "error_code_cache": [
        {
          "code": 403,
          "ttl": 60
        }
      ],
      "error_code_redirect_rules": [
        {
          "error_code": 400,
          "execution_mode": "redirect",
          "target_code": 301,
          "target_link": "https://www.example.com/error.html"
        }
      ],
      "flexible_origin": [
        {
          "back_sources": [
            {
              "host_name": "string",
              "http_port": 0,
              "https_port": 0,
              "ip_or_domain": "string",
              "obs_bucket_type": "string",
              "origin_protocol": "string",
              "sources_type": "string"
            }
          ],
          "match_pattern": "string",
          "match_type": "file_path",
          "priority": 1
        }
      ],
      "flow_limit_strategy": [
        {
          "alarm_percent_threshold": 0,
          "ban_time": 0,
          "item_type": "string",
          "limit_value": 0,
          "strategy_type": "string"
        }
      ],
      "force_redirect": {
        "redirect_code": 0,
        "status": "string",
        "type": "string"
      },
      "hsts": {
        "include_subdomains": "on",
        "max_age": 50,
        "status": "on"
      },
      "http_response_header": [
        {
          "action": "string",
          "name": "string",
          "value": "string"
        }
      ],
      "https": {
        "certificate_name": "string",
        "certificate_source": 0,
        "certificate_type": "string",
        "certificate_value": "string",
        "certificates": [
          {
            "certificate_name": "string",
            "certificate_source": 0,
            "certificate_type": "string",
            "certificate_value": "string",
            "enc_certificate_value": "string",
            "enc_private_key": "string",
            "private_key": "string",
            "scm_certificate_id": "string"
          }
        ],
        "enc_certificate_value": "string",
        "enc_private_key": "string",
        "http2_status": "string",
        "https_status": "string",
        "ocsp_stapling_status": "string",
        "private_key": "string",
        "scm_certificate_id": "string",
        "tls_version": "string"
      },
      "https_tls_version": {
        "cipher_suite": "string",
        "cipher_suite_group": "string",
        "tls_version": "string"
      },
      "ip_filter": {
        "type": "string",
        "value": "string"
      },
      "ip_frequency_limit": {
        "qps": 50,
        "status": "on"
      },
      "ipv6_accelerate": 0,
      "origin_follow302_status": "string",
      "origin_protocol": "string",
      "origin_range_status": "string",
      "origin_receive_timeout": 0,
      "origin_request_header": [
        {
          "action": "set",
          "name": "header",
          "value": "value"
        }
      ],
      "origin_request_url_rewrite": [
        {
          "match_type": "all",
          "priority": 1,
          "source_url": "string",
          "target_url": "string"
        }
      ],
      "quic": {
        "status": "on"
      },
      "referer": {
        "include_empty": true,
        "type": "string",
        "value": "string"
      },
      "remark": "test",
      "remote_auth": {
        "remote_auth_rules": {
          "add_custom_args_rules": [
            {
              "key": "string",
              "type": "string",
              "value": "string"
            }
          ],
          "add_custom_headers_rules": [
            {
              "key": "string",
              "type": "string",
              "value": "string"
            }
          ],
          "auth_failed_status": "string",
          "auth_server": "string",
          "auth_success_status": "string",
          "file_type_setting": "string",
          "request_method": "string",
          "reserve_args": "string",
          "reserve_args_setting": "string",
          "reserve_headers": "string",
          "reserve_headers_setting": "string",
          "response_status": "string",
          "specified_file_type": "string",
          "timeout": 0,
          "timeout_action": "string"
        },
        "remote_authentication": "string"
      },
      "request_limit_rules": [
        {
          "limit_rate_after": 1024,
          "limit_rate_value": 50,
          "limit_time": "1211-2400,2200-2400",
          "match_type": "all",
          "match_value": "/test",
          "priority": 50,
          "status": "string",
          "type": "size"
        }
      ],
      "request_url_rewrite": [
        {
          "condition": {
            "match_type": "full_path",
            "match_value": "/test/*.jpg",
            "priority": 10
          },
          "execution_mode": "redirect",
          "redirect_host": "http://www.example.com",
          "redirect_status_code": 301,
          "redirect_url": "/test/index.html"
        }
      ],
      "service_area": "mainland_china",
      "slice_etag_status": "string",
      "sni": {
        "server_name": "test.example.com",
        "status": "on"
      },
      "sources": [
        {
          "bucket_access_key": "string",
          "bucket_name": "string",
          "bucket_region": "string",
          "bucket_secret_key": "string",
          "host_name": "string",
          "http_port": 0,
          "https_port": 0,
          "obs_bucket_type": "string",
          "obs_web_hosting_status": "string",
          "origin_addr": "192.168.1.1",
          "origin_type": "ipaddr",
          "priority": 70,
          "weight": 50
        }
      ],
      "url_auth": {
        "backup_key": "string",
        "expire_time": 0,
        "inherit_config": {
          "inherit_time_type": "string",
          "inherit_type": "string",
          "status": "string"
        },
        "key": "string",
        "match_rule": "string",
        "match_type": "string",
        "sign_arg": "string",
        "sign_method": "string",
        "status": "string",
        "time_arg": "string",
        "time_format": "string",
        "type": "string"
      },
      "user_agent_filter": {
        "include_empty": true,
        "type": "string",
        "ua_list": [
          {}
        ],
        "value": "string"
      },
      "video_seek": {
        "enable_flv_by_time_seek": true,
        "enable_video_seek": true,
        "end_parameter": "string",
        "start_parameter": "string"
      },
      "websocket": {
        "status": "string",
        "timeout": 0
      }
    }
  },
  "path": {
    "domain_name": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN UpdateDomainFullConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
