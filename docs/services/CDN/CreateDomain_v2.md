# CreateDomain

创建加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain.business_type
    required    string    body    **参数解释：**
    域名业务类型
    **约束限制：**
    不涉及
    **取值范围：**
    - web: 网页加速
    - download: 文件下载加速
    - video: 点播加速
    - wholeSite: 全站加速
    
    **默认取值：**
    不涉及
  --domain.domain_name
    required    string    body    **参数解释：**
    加速域名
    > 添加泛域名后，该泛域名所有次级域名默认支持CDN加速
    
    **约束限制：**
    加速域名不允许重复添加
    **取值范围：**
    - 域名长度不能超过200个字符
    - 支持大小写字母、数字、"-"、"."，首尾字符不能是"-"或"."
    - 泛域名场景下支持"\*"，且"\*必须为首字符
    - 域名单节点长度不超过63个字符，即：\*\*\*.\*\*\*.com中，\*\*\*的字符数不超过63个字符
    
    **默认取值：**
    不涉及
  --domain.sources.[N].ip_or_domain
    required    string    body    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不能配置内网IP
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --domain.sources.[N].origin_type
    required    string    body    **参数解释：**
    源站类型
    **约束限制：**
    不涉及
    **取值范围：**
    - ipaddr: 源站IP
    - domain: 源站域名
    - obs_bucket: OBS桶域名
    
    **默认取值：**
    不涉及
  --domain.configs.bandwidth_alarm_strategy.status
    optional    string    body    **参数解释：**
    带宽告警开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  --domain.configs.bandwidth_alarm_strategy.value
    optional    integer    body    **参数解释：**
    带宽告警阈值，单位：bit/s
    **约束限制：**
    - status为on时必填
    
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  --domain.configs.error_code_cache.[N].code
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
  --domain.configs.error_code_cache.[N].ttl
    optional    integer    body    **参数解释：**
    错误码缓存时间
    **约束限制：**
    不涉及
    **取值范围：**
    0-31536000，单位：秒
    > 3XX及416状态码缓存时间范围为0-20s
    
    **默认取值：**
    不涉及
  --domain.configs.flow_limit_strategy.[N].alarm_percent_threshold
    optional    integer    body    **参数解释：**
    用量告警阈值，域名用量达到该阈值后，将会发送告警
    **约束限制：**
    不涉及
    **取值范围：**
    10-90
    **默认取值：**
    不涉及
  --domain.configs.flow_limit_strategy.[N].ban_time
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
  --domain.configs.flow_limit_strategy.[N].item_type
    optional    string    body    **参数解释：**
     用量封顶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - bandwidth: 带宽封顶，单位: bit/s
    - traffic: 流量封顶，单位: byte
    
    **默认取值：**
    不涉及
  --domain.configs.flow_limit_strategy.[N].limit_value
    optional    integer    body    **参数解释：**
    用量封顶阈值，域名用量达到该阈值后，将会停用域名
    **约束限制：**
    不涉及
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  --domain.configs.flow_limit_strategy.[N].strategy_type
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
  --domain.configs.ip_filter.type
    optional    string    body    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  --domain.configs.ip_filter.value
    optional    string    body    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  --domain.enterprise_project_id
    optional    string    body    **参数解释：**
    企业项目id。您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
    **约束限制：**
    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --domain.origin_protocol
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
  --domain.service_area
    optional    string    body    **参数解释：**
    域名服务范围
    **约束限制：**
    服务范围为中国大陆或全球时，加速域名需要到工信部备案
    **取值范围：**
    - mainland_china: 中国大陆
    - outside_mainland_china: 中国大陆境外
    - global: 全球
    
    **默认取值：**
    mainland_china: 中国大陆
  --domain.sources.[N].active_standby
    optional    integer    body    **参数解释：**
    设置主/备源站，主源站优先级高于备源站，CDN节点回源时优先回到主源站
    >- 主源站优先级默认为70，备源站优先级默认为30。
    
    **约束限制：**
    与priority二者至少传一个，同时存在时以priority为准
    **取值范围：**
    - 1: 主源站
    - 0: 备源站
    
    **默认取值：**
    不涉及
  --domain.sources.[N].domain_id
    optional    string    body    **参数解释：**
    加速域名ID，系统自动生成，创建域名时无需传入此参数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --domain.sources.[N].enable_obs_web_hosting
    optional    integer    body    **参数解释：**
    是否开启静态网站托管功能，如果您的源站是OBS桶域名且配置了静态网站托管，开启该功能后，客户端即可访问静态网站托管页面
    > 开启该功能后将自动给桶源站地址加上website字段，如果地址中已有website字段，该参数不生效
    **约束限制：**
    - 源站类型为obs_bucket时需要传该参数
    - 只有当源站OBS桶已经开启静态网站托管时，才可开启，否则将导致业务异常
    
    **取值范围：**
    - 0: 关闭
    - 1: 开启
    
    **默认取值：**
    0: 关闭
  --domain.sources.[N].host_name
    optional    string    body    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  --domain.sources.[N].http_port
    optional    integer    body    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  --domain.sources.[N].https_port
    optional    integer    body    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  --domain.sources.[N].obs_bucket_type
    optional    string    body    **参数解释：**
    OBS回源鉴权开关，适用于OBS桶源站场景，如果桶需要带鉴权访问，则需要打开OBS回源鉴权开关。如此，CDN节点回源时会携带鉴权信息，鉴权信息与OBS桶不匹配时，回源失败，避免非授权的请求盗刷流量
    **约束限制：**
    源站类型是“OBS桶域名”时需要传该参数
    **取值范围：**
    - private: 开启回源鉴权开关
    - public: 关闭回源鉴权开关
    
    **默认取值：**
    public: 关闭回源鉴权开关
  --domain.sources.[N].priority
    optional    integer    body    **参数解释：**
    源站优先级，数值越大优先级越高，创建域名时可用于替代active_standby指定源站优先级
    **约束限制：**
    - 与active_standby二者至少传一个，同时存在时以priority为准
    - 不同优先级数量不超过6个
    
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --domain.sources.[N].weight
    optional    integer    body    **参数解释：**
    权重，值越大回源到该源站的次数越多。多个优先级相同的源站，由权重决定回源到各个源站的比例
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    50
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN CreateDomain/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateDomain/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain": {
      "business_type": "web",
      "configs": {
        "bandwidth_alarm_strategy": {
          "status": "string",
          "value": 0
        },
        "error_code_cache": [
          {
            "code": 403,
            "ttl": 60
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
        "ip_filter": {
          "type": "string",
          "value": "string"
        }
      },
      "domain_name": "www.example2.com",
      "enterprise_project_id": "string",
      "origin_protocol": "string",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "host_name": "string",
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr",
          "priority": 70,
          "weight": 50
        }
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN CreateDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain.id
    string    加速域名ID。
  domain.domain_name
    string    加速域名。
  domain.business_type
    string    域名业务类型：
    - web:网站加速；
    - download:文件下载加速；
    - video:点播加速；
    - wholeSite:全站加速。
  domain.service_area
    string    域名服务范围，若为mainland_china，则表示服务范围为中国大陆；若为outside_mainland_china，则表示服务范围为中国大陆境外；若为global，则表示服务范围为全球。
  domain.user_domain_id
    string    域名所属用户的domain_id。
  domain.domain_status
    string    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  domain.cname
    string    加速域名对应的CNAME。
  domain.sources.[N].domain_id
    string    加速域名id。
  domain.sources.[N].ip_or_domain
    string    源站IP（非内网IP）或者域名。
  domain.sources.[N].origin_type
    string    源站类型取值：ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  domain.sources.[N].obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  domain.sources.[N].active_standby
    integer    主备状态，1代表主源站，0代表备源站。
  domain.sources.[N].enable_obs_web_hosting
    integer    是否开启OBS静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  domain.domain_origin_host.domain_id
    string    域名ID。
  domain.domain_origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名， customize：使用自定义的域名作为回源host域名。
  domain.domain_origin_host.customize_domain
    string    自定义回源host域名。
  domain.https_status
    integer    是否开启HTTPS加速。取值意义：
    - 0：未开启
    - 1：开启
  domain.create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.modify_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domain.locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domain.range_status
    string    range状态。取值意义：
    - on：开启
    - off：关闭
  domain.follow_status
    string    follow302状态。取值意义：
    - on：开启
    - off：关闭
  domain.origin_status
    string    是否暂停源站回。取值意义：
    - on：开启
    - off：关闭
  domain.auto_refresh_preheat
    integer    自动刷新预热（0代表关闭；1代表打开）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": {
    "auto_refresh_preheat": 0,
    "business_type": "web",
    "cname": "example1.example2.example3.com.c.example4.com",
    "create_time": 1513152634467,
    "disabled": 0,
    "domain_name": "example11.example2.example3.com",
    "domain_origin_host": {
      "customize_domain": "example5.example6.com",
      "domain_id": "ff80*************************07b",
      "origin_host_type": "customize"
    },
    "domain_status": "configuring",
    "follow_status": "off",
    "https_status": 0,
    "id": "ff80*************************07b",
    "locked": 0,
    "modify_time": 1513152634467,
    "origin_status": "on",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff80*************************07b",
        "ip_or_domain": "0.0.0.0",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "38***********************5024dcb"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
