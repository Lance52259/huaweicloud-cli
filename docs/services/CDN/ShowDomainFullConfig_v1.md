# ShowDomainFullConfig

查询域名配置接口，
支持查询回源请求头、HTTP header配置、URL鉴权、证书、源站、回源协议、强制重定向、智能压缩、IPv6开关、状态码缓存时间、Range回源、User-Agent黑白名单、改写回源URL、自定义错误页面、缓存规则、IP黑白名单、防盗链、强制跳转。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    加速域名。
  --enterprise_project_id
    optional    string    query    企业项目ID，
    all：所有项目。
```

## 请求示例

```bash
hcloud CDN ShowDomainFullConfig/v1 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    string    域名备注。
  configs.origin_request_header.[N].name
    string    设置回源请求头参数。格式要求：由数字，大小写字母，中划线-组成，只能以字母开头。
  configs.origin_request_header.[N].value
    string    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1~512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  configs.origin_request_header.[N].action
    string    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  configs.http_response_header.[N].name
    string    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1~100，以字母开头，可以使用字母、数字和短横杠。
  configs.http_response_header.[N].value
    string    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1~256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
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
    string    鉴权继承配置，
    m3u8：M3U8,mpd：MPD,“m3u8,mpd”。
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
  configs.https.https_status
    string    HTTPS证书是否启用，on：开启，off：关闭。
  configs.https.certificate_name
    string    证书名字。
  configs.https.certificate_value
    string    HTTPS协议使用的证书内容，PEM编码格式。
  configs.https.expire_time
    integer    证书过期时间。
     > UTC时间。
  configs.https.certificate_source
    integer    证书来源,1：华为云托管证书,0：自有证书。
  configs.https.certificate_type
    string    证书类型。server：国际证书；server_sm：国密证书。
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
    string    OBS桶源站类型：
    - “private” 私有桶；
    - “public” 公有桶，默认为公有桶。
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
    string    类型,all：匹配所有文件， file_extension：按文件后缀匹配， catalog：按目录匹配， full_path：全路径匹配， home_page：按首页匹配。
  configs.cache_rules.[N].match_value
    string    缓存匹配设置， 当match_type为all时，为空。当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”进行分隔， 如.jpg,.zip,.exe，并且输入的文 件名后缀总数不超过20个。 当match_type为catalog时，为目录，输入要求以“/”作为首字符， 以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个。  当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件， 如/test/index.html,/test/\*.jpg。 当match_type为home_page时，为空。
  configs.cache_rules.[N].ttl
    integer    缓存过期时间，最大支持365天。
  configs.cache_rules.[N].ttl_unit
    string    缓存过期时间单位，s：秒；m：分；h：小时；d：天。
  configs.cache_rules.[N].priority
    integer    此条配置的优先级, 默认值1，数值越大，优先级越高，取值范围为1-100，优先级不能相同。
  configs.cache_rules.[N].follow_origin
    string    缓存遵循源站开关，on：打开，off：关闭。
  configs.cache_rules.[N].url_parameter_type
    string    URL参数， del_params：忽略指定URL参数， reserve_params：保留指定URL参数， ignore_url_params：忽略全部URL参数， full_url：使用完整URL参数。
  configs.cache_rules.[N].url_parameter_value
    string    URL参数值，最多设置10条，以","分隔。
  configs.ip_filter.type
    string    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  configs.ip_filter.value
    string    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置150个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  configs.referer.type
    string    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  configs.referer.value
    string    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过400个，端口取值范围1-65535。
  configs.referer.include_empty
    boolean    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，默认值false。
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
  configs.cache_url_parameter_filter.type
    string    缓存URL参数操作类型（full_url：缓存所有参数，ignore_url_params：忽略所有参数，del_params：忽略指定URL参数，reserve_params：保留指定URL参数）。
    
    
    >   本接口参数有调整，参数替换如下：
    >   - del_params替代del_args。
    >   - reserve_params替代reserve_args。
  configs.cache_url_parameter_filter.value
    string    参数值，多个参数使用分号分隔
  configs.ipv6_accelerate
    integer    ipv6设置，1：打开；0：关闭。
  configs.error_code_cache.[N].code
    integer    允许配置的错误码: 400, 403, 404, 405, 414, 500, 501, 502, 503, 504
  configs.error_code_cache.[N].ttl
    integer    错误码缓存时间，单位为秒，范围0-31,536,000(一年默认为365天)
  configs.origin_range_status
    string    Range回源，开启: on，off:关闭。
  configs.user_agent_filter.type
    string    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  configs.user_agent_filter.value
    string    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符，多条规则用“,”分割。
  configs.user_agent_filter.ua_list.[N]
    array<string>    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  configs.origin_request_url_rewrite.[N].priority
    integer    回源URL改写规则的优先级。
    优先级设置具有唯一性，不支持多条回源URL改写规则设置同一优先级，且优先级不能输入为空。
    多条规则下，不同规则中的相同资源内容，CDN按照优先级高的规则执行URL改写。
    取值为1~100之间的整数，数值越大优先级越高。
  configs.origin_request_url_rewrite.[N].match_type
    string    匹配类型，
    all：所有文件，
    file_path：URL路径，
    wildcard：通配符，
    full_path: 全路径。
  configs.origin_request_url_rewrite.[N].source_url
    string    需要替换的URI。
    以正斜线（/）开头的URI，不含http(s)://头及域名。
    长度不超过512个字符。
    支持通配符\*匹配，如：/test/\*/\*.mp4。
    匹配方式为“所有文件”时，不支持配置参数。
  configs.origin_request_url_rewrite.[N].target_url
    string    以正斜线（/）开头的URI，不含http(s)://头及域名。
    长度不超过256个字符。
    通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）。
  configs.flexible_origin.[N].match_type
    string    URI的匹配方式，支持文件后缀（file_extension）和路径前缀（file_path）。
  configs.flexible_origin.[N].match_pattern
    string    file_extension（文件后缀）：
    支持所有格式的文件类型。
    输入首字符为“.”，以“;”进行分隔。
    输入的文件后缀名总数不能超过20个。
    file_path（目录路径）：输入要求以“/”作为首字符，以“;”进行分隔，输入的目录路径总数不能超过20个。
  configs.flexible_origin.[N].priority
    integer    优先级取值范围为1~100，数值越大优先级越高。
  configs.flexible_origin.[N].back_sources.[N].sources_type
    string    源站类型,
    ipaddr：源站IP，domain：源站域名，obs_bucket：OBS桶域名。
  configs.flexible_origin.[N].back_sources.[N].ip_or_domain
    string    源站IP或者域名。
  configs.flexible_origin.[N].back_sources.[N].obs_bucket_type
    string    OBS桶类型：
    - “private”， 私有桶：
    - “public”，公有桶。
  configs.flexible_origin.[N].back_sources.[N].http_port
    integer    HTTP端口，取值范围：1-65535。
  configs.flexible_origin.[N].back_sources.[N].https_port
    integer    HTTPS端口，取值范围：1-65535。
  configs.slice_etag_status
    string    回源是否校验ETag，on：开启，off：关闭。
  configs.origin_receive_timeout
    integer    回源超时时间，单位：秒。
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
    integer    设置鉴权超时时间，即从CDN转发鉴权请求开始，到CDN节点收到远程鉴权服务器返回的结果的时间。单位为毫秒，值为0或50~3000。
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
    string    status只支持on，off无效。
     > request_limit_rules字段置空时代表关闭请求限速功能。
     > 旧接口中的参数，后续将下线。
  configs.request_limit_rules.[N].priority
    integer    优先级，值越大，优先级越高,取值范围：1-100。
  configs.request_limit_rules.[N].match_type
    string    匹配类型，all：所有文件，catalog：目录。
  configs.request_limit_rules.[N].match_value
    string    匹配类型值。
    当match_type为all时传空值，例如：""；
    当match_type为catalog时传目录地址，以“/”作为首字符,例如："/test"。
     > 值为catalog的时候必填
  configs.request_limit_rules.[N].type
    string    限速方式，当前仅支持按流量大小限速，取值为size。
  configs.request_limit_rules.[N].limit_rate_after
    integer    限速条件,type=size,limit_rate_after=50表示从传输表示传输50个字节后开始限速且限速值为limit_rate_value，
    单位byte，取值范围：0-1073741824。
  configs.request_limit_rules.[N].limit_rate_value
    integer    限速值,单位Bps，取值范围 0-104857600。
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
    integer    重定向的错误码，当前支持以下状态码
    4xx:400, 403, 404, 405, 414, 416, 451
    5xx:500, 501, 502, 503, 504
  configs.error_code_redirect_rules.[N].target_code
    integer    重定向状态码，取值为301或302
  configs.error_code_redirect_rules.[N].target_link
    string    重定向的目标链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": {
    "cache_url_parameter_filter": {
      "type": "del_params",
      "value": "key1;key2"
    },
    "compress": {
      "status": "off"
    },
    "force_redirect": {
      "status": "on",
      "type": "http"
    },
    "http_response_header": [],
    "https": {
      "https_status": "off"
    },
    "origin_protocol": "follow",
    "origin_request_header": [],
    "sources": [
      {
        "http_port": 80,
        "https_port": 443,
        "origin_addr": "192.168.1.1",
        "origin_type": "ipaddr",
        "priority": 70
      }
    ],
    "url_auth": {
      "status": "off"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
