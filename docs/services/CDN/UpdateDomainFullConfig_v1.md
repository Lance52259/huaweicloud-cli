# UpdateDomainFullConfig

修改域名配置接口，
支持修改回源请求头、HTTP header配置、URL鉴权、证书、源站、回源协议、强制重定向、智能压缩、IPv6开关、状态码缓存时间、Range回源、User-Agent黑白名单、改写回源URL、自定义错误页面、缓存规则、IP黑白名单、防盗链、强制跳转。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    加速域名
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。
     > 当使用子帐号调用接口时，该参数必传。
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --configs.cache_rules.[N].follow_origin
    optional    string    body    缓存遵循源站开关，on：打开，off：关闭。
  --configs.cache_rules.[N].match_type
    optional    string    body    类型,all：匹配所有文件， file_extension：按文件后缀匹配， catalog：按目录匹配， full_path：全路径匹配， home_page：按首页匹配。
  --configs.cache_rules.[N].match_value
    optional    string    body    缓存匹配设置， 当match_type为all时，为空。当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”进行分隔， 如.jpg,.zip,.exe，并且输入的文 件名后缀总数不超过20个。 当match_type为catalog时，为目录，输入要求以“/”作为首字符， 以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个。  当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件， 如/test/index.html,/test/\*.jpg。 当match_type为home_page时，为空。
  --configs.cache_rules.[N].priority
    optional    integer    body    此条配置的优先级, 默认值1，数值越大，优先级越高，取值范围为1-100，优先级不能相同。
  --configs.cache_rules.[N].ttl
    optional    integer    body    缓存过期时间，最大支持365天。
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    缓存过期时间单位，s：秒；m：分；h：小时；d：天。
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    URL参数， del_params：忽略指定URL参数， reserve_params：保留指定URL参数， ignore_url_params：忽略全部URL参数， full_url：使用完整URL参数。
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    URL参数值，最多设置10条，以","分隔。
  --configs.cache_url_parameter_filter.type
    optional    string    body    缓存URL参数操作类型（full_url：缓存所有参数，ignore_url_params：忽略所有参数，del_params：忽略指定URL参数，reserve_params：保留指定URL参数）。
    
    
    >   本接口参数有调整，参数替换如下：
    >   - del_params替代del_args。
    >   - reserve_params替代reserve_args。
  --configs.cache_url_parameter_filter.value
    optional    string    body    参数值，多个参数使用分号分隔
  --configs.compress.file_type
    optional    string    body    压缩格式，内容总长度不可超过200个字符，
     多种格式用“,”分割，每组内容不可超过50个字符，
    开启状态下，首次传空时默认值为.js,.html,.css,.xml,.json,.shtml,.htm，否则为上次设置的结果。
  --configs.compress.status
    optional    string    body    智能压缩开关（on：开启，off：关闭）。
  --configs.compress.type
    optional    string    body    智能压缩类型（gzip：gzip压缩，br：brotli压缩）。
  --configs.error_code_cache.[N].code
    optional    integer    body    允许配置的错误码: 400, 403, 404, 405, 414, 500, 501, 502, 503, 504
  --configs.error_code_cache.[N].ttl
    optional    integer    body    错误码缓存时间，单位为秒，范围0-31,536,000(一年默认为365天)
  --configs.error_code_redirect_rules.[N].error_code
    optional    integer    body    重定向的错误码，当前支持以下状态码
    4xx:400, 403, 404, 405, 414, 416, 451
    5xx:500, 501, 502, 503, 504
  --configs.error_code_redirect_rules.[N].target_code
    optional    integer    body    重定向状态码，取值为301或302
  --configs.error_code_redirect_rules.[N].target_link
    optional    string    body    重定向的目标链接
  --configs.force_redirect.redirect_code
    optional    integer    body    重定向跳转码301,302。
  --configs.force_redirect.status
    optional    string    body    强制跳转开关（on：打开，off：关闭）。
  --configs.force_redirect.type
    optional    string    body    强制跳转类型（http：强制跳转HTTP，https：强制跳转HTTPS）。
  --configs.http_response_header.[N].action
    optional    string    body    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  --configs.http_response_header.[N].name
    optional    string    body    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1~100，以字母开头，可以使用字母、数字和短横杠。
  --configs.http_response_header.[N].value
    optional    string    body    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1~256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  --configs.https.certificate_name
    optional    string    body    证书名字，长度限制为3-64字符。
     > 当证书开启时必传。
  --configs.https.certificate_source
    optional    integer    body    证书来源,0：自有证书。
     > 证书开启时必传
  --configs.https.certificate_value
    optional    string    body    HTTPS协议使用的证书内容，当证书开启时必传。
     > PEM编码格式。
  --configs.https.http2_status
    optional    string    body    是否使用HTTP2.0，on：是，off：否。
     > 默认关闭，https_status=off时，该值不生效。
  --configs.https.https_status
    optional    string    body    HTTPS证书是否启用，on：开启，off：关闭。
  --configs.https.private_key
    optional    string    body    HTTPS协议使用的私钥，当证书开启时必传。
     > PEM编码格式。
  --configs.https.tls_version
    optional    string    body    传输层安全性协议，
    目前支持TLSv1.0/1.1/1.2/1.3四个版本的协议，CDN默认开启TLS1.1/1.2/1.3，不可全部关闭。
     > 1.需开启连续或单个版本号，例：不可仅开启TLS1.0/1.2而关闭TLS1.1。
     > 2.多版本开启时，使用逗号拼接传输，例：TLSv1.1,TLSv1.2。
  --configs.ip_filter.type
    optional    string    body    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  --configs.ip_filter.value
    optional    string    body    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置150个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  --configs.ipv6_accelerate
    optional    integer    body    ipv6设置，1：打开；0：关闭。
  --configs.origin_follow302_status
    optional    string    body    回源跟随，on：开启，off：关闭。
  --configs.origin_protocol
    optional    string    body    回源协议，follow：协议跟随回源，http：HTTP回源(默认)，https：https回源。
  --configs.origin_range_status
    optional    string    body    Range回源，即分片回源，开启: on，关闭: off。
     > 开启Range回源的前提是您的源站支持Range请求，即HTTP请求头中包含Range字段，否则可能导致回源失败。
  --configs.origin_request_header.[N].action
    optional    string    body    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  --configs.origin_request_header.[N].name
    optional    string    body    设置回源请求头参数。格式要求：由数字，大小写字母，中划线-组成，只能以字母开头。
  --configs.origin_request_header.[N].value
    optional    string    body    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1~512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  --configs.origin_request_url_rewrite.[N].match_type
    optional    string    body    匹配类型，
    all：所有文件，
    file_path：URL路径，
    wildcard：通配符，
    full_path: 全路径。
  --configs.origin_request_url_rewrite.[N].priority
    optional    integer    body    回源URL改写规则的优先级。
    优先级设置具有唯一性，不支持多条回源URL改写规则设置同一优先级，且优先级不能输入为空。
    多条规则下，不同规则中的相同资源内容，CDN按照优先级高的规则执行URL改写。
    取值为1~100之间的整数，数值越大优先级越高。
  --configs.origin_request_url_rewrite.[N].source_url
    optional    string    body    需要替换的URI。
    以正斜线（/）开头的URI，不含http(s)://头及域名。
    长度不超过512个字符。
    支持通配符\*匹配，如：/test/\*/\*.mp4。
    匹配方式为“所有文件”时，不支持配置参数。
  --configs.origin_request_url_rewrite.[N].target_url
    optional    string    body    以正斜线（/）开头的URI，不含http(s)://头及域名。
    长度不超过256个字符。
    通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）。
  --configs.referer.include_empty
    optional    boolean    body    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，默认值false。
  --configs.referer.type
    optional    string    body    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  --configs.referer.value
    optional    string    body    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过400个，端口取值范围1-65535。
  --configs.sources.[N].bucket_access_key
    optional    string    body    第三方对象存储访问密钥。
     > 源站类型为第三方桶时必填
  --configs.sources.[N].bucket_name
    optional    string    body    第三方对象存储名称。
     > 源站类型为第三方桶时必填
  --configs.sources.[N].bucket_region
    optional    string    body    第三方对象存储区域。
     > 源站类型为第三方桶时必填
  --configs.sources.[N].bucket_secret_key
    optional    string    body    第三方对象存储密钥。
     > 源站类型为第三方桶时必填
  --configs.sources.[N].host_name
    optional    string    body    回源HOST，默认加速域名。
  --configs.sources.[N].http_port
    optional    integer    body    HTTP端口，默认80,端口取值取值范围1-65535。
  --configs.sources.[N].https_port
    optional    integer    body    HTTPS端口，默认443,端口取值取值范围1-65535。
  --configs.sources.[N].obs_bucket_type
    optional    string    body    OBS桶源站类型：
    - “private” 私有桶；
    - “public” 公有桶，默认为公有桶。
  --configs.sources.[N].obs_web_hosting_status
    optional    string    body    是否开启OBS静态网站托管，源站类型为obs_bucket时传递，off：关闭，on：开启。
  --configs.sources.[N].origin_addr
    optional    string    body    源站IP或者域名。
  --configs.sources.[N].origin_type
    optional    string    body    源站类型，
    - ipaddr：源站IP；
    - domain：源站域名；
    - obs_bucket：OBS桶域名；
    - third_bucket：第三方桶。
  --configs.sources.[N].priority
    optional    integer    body    源站优先级，70：主，30：备。
  --configs.sources.[N].weight
    optional    integer    body    权重，取值范围1-100。
  --configs.url_auth.expire_time
    optional    integer    body    过期时间：范围：0-31536000单位为秒。
  --configs.url_auth.key
    optional    string    body    鉴权KEY
    由6-32位大小写字母、数字构成。
  --configs.url_auth.status
    optional    string    body    A/B/C类防盗链开关（"off"/"on"）。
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
  --configs.user_agent_filter.type
    optional    string    body    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  --configs.user_agent_filter.ua_list.[N]
    optional    array<string>    body    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  --configs.user_agent_filter.value
    optional    string    body    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符，多条规则用“,”分割。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateDomainFullConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainFullConfig/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configs": {
      "cache_rules": [
        {
          "follow_origin": "string",
          "match_type": "string",
          "match_value": "string",
          "priority": 0,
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
      "compress": {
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
          "target_code": 301,
          "target_link": "https://www.example.com/error.html"
        }
      ],
      "force_redirect": {
        "redirect_code": 0,
        "status": "string",
        "type": "string"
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
        "certificate_value": "string",
        "http2_status": "string",
        "https_status": "string",
        "private_key": "string",
        "tls_version": "string"
      },
      "ip_filter": {
        "type": "string",
        "value": "string"
      },
      "ipv6_accelerate": 0,
      "origin_follow302_status": "string",
      "origin_protocol": "string",
      "origin_range_status": "string",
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
      "referer": {
        "include_empty": true,
        "type": "string",
        "value": "string"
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
        "expire_time": 0,
        "key": "string",
        "status": "string",
        "time_format": "string",
        "type": "string"
      },
      "user_agent_filter": {
        "type": "string",
        "ua_list": [
          {}
        ],
        "value": "string"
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
hcloud CDN UpdateDomainFullConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
