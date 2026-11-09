# ShowAppliedTemplateRecord

查询域名模板应用记录。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/tml-apply-records`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页应用记录的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-10000
    **默认取值：**
    30
  --offset
    optional    integer    query    **参数解释：**
    查询的页码
    **约束限制：**
    不涉及
    **取值范围：**
    0-65535
    **默认取值：**
    0
  --operator_id
    optional    string    query    **参数解释：**
    域名模板操作ID，可以通过本接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_id
    optional    string    query    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_name
    optional    string    query    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 10,
    "offset": 0,
    "operator_id": "baf0a4e5118c41aea9dde6979ddf467b",
    "tml_id": "d7477d43ab704d0e91a818e906bc9899",
    "tml_name": "tml_name"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    查询域名模板总数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].status
    string    **参数解释：**
    应用模板结果
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  elements.[N].operator_id
    string    **参数解释：**
    操作ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].tml_name
    string    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
  elements.[N].remark
    string    **参数解释：**
    域名模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].tml_id
    string    **参数解释：**
    域名模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].apply_time
    integer    **参数解释：**
    域名模板应用时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].type
    integer    **参数解释：**
    域名模板类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 1: 系统预置模板
    - 2: 租户自定义模板
    
    **默认取值：**
    不涉及
  elements.[N].account_id
    string    **参数解释：**
    账户ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].resources.[N].status
    string    **参数解释：**
    应用模板状态（域名粒度）
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  elements.[N].resources.[N].domain_name
    string    **参数解释：**
    域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].resources.[N].error_msg
    string    **参数解释：**
    错误信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.http_response_header.[N].name
    string    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  elements.[N].configs.http_response_header.[N].value
    string    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  elements.[N].configs.http_response_header.[N].action
    string    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  elements.[N].configs.cache_rules.[N].match_type
    string    匹配类型:
    - all：匹配所有文件，
    - file_extension：按文件后缀匹配，
    - catalog：按目录匹配，
    - full_path：全路径匹配，
    - home_page：按首页匹配。
      > 配置单条缓存规则时，可不传，默认为all。
      > 配置多条缓存规则时，此参数必传。
  elements.[N].configs.cache_rules.[N].match_value
    string    缓存匹配设置， 当match_type为all时，为空。当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”进行分隔， 如.jpg,.zip,.exe，并且输入的文 件名后缀总数不超过20个。 当match_type为catalog时，为目录，输入要求以“/”作为首字符， 以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个。  当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件， 如/test/index.html,/test/\*.jpg。 当match_type为home_page时，为空。
  elements.[N].configs.cache_rules.[N].ttl
    integer    缓存过期时间，最大支持365天。
     > 默认值为0。
  elements.[N].configs.cache_rules.[N].ttl_unit
    string    缓存过期时间单位，s：秒；m：分；h：小时；d：天。
  elements.[N].configs.cache_rules.[N].priority
    integer    此条缓存规则的优先级, 默认值1，数值越大，优先级越高，取值范围为1-100，优先级不能相同。
  elements.[N].configs.cache_rules.[N].follow_origin
    string    缓存遵循源站开关，on：打开，off：关闭。
     > 默认值为off。
  elements.[N].configs.cache_rules.[N].force_cache
    string    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段，默认关闭强制缓存功能。强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节。on：打开强制缓存，off：关闭强制缓存
  elements.[N].configs.cache_rules.[N].url_parameter_type
    string    URL参数：
    - del_params：忽略指定URL参数，
    - reserve_params：保留指定URL参数，
    - ignore_url_params：忽略全部URL参数，
    - full_url：使用完整URL参数。
      > 不传此参数时，默认为full_url。
  elements.[N].configs.cache_rules.[N].url_parameter_value
    string    URL参数值，最多设置10条，以","分隔。
     > 当url_parameter_type为del_params或reserve_params时必填。
  elements.[N].configs.origin_follow302_status
    string    **参数解释：**
    开启回源跟随，当源站地址因业务需求做了301/302 重定向，CDN节点会先跳转到301/302对应地址获取资源，缓存后再返回给用户
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  elements.[N].configs.compress.status
    string    智能压缩开关（on：开启，off：关闭）。
  elements.[N].configs.compress.type
    string    智能压缩类型（gzip：gzip压缩，br：brotli压缩）。
  elements.[N].configs.compress.file_type
    string    压缩格式，内容总长度不可超过200个字符，
     多种格式用“,”分割，每组内容不可超过50个字符，
    开启状态下，首次传空时默认值为.js,.html,.css,.xml,.json,.shtml,.htm，否则为上次设置的结果。
  elements.[N].configs.compress.compress_min_length
    integer    压缩区间最小范围
  elements.[N].configs.compress.compress_max_length
    integer    压缩区间最大范围
  elements.[N].configs.origin_range_status
    string    **参数解释：**
    Range回源，开启后，源站在收到CDN节点回源请求时，根据HTTP请求头中的Range信息返回指定范围的数据给CDN节点
    **约束限制：**
    开启Range回源的前提是您的源站支持Range请求，即HTTP请求头中包含Range字段，否则可能导致回源失败
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  elements.[N].configs.ip_filter.type
    string    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  elements.[N].configs.ip_filter.value
    string    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  elements.[N].configs.referer.type
    string    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  elements.[N].configs.referer.value
    string    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过500个，端口取值范围1-65535。
  elements.[N].configs.referer.include_empty
    boolean    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，true:包含空，false：不包含空，默认值false。
  elements.[N].configs.user_agent_filter.type
    string    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  elements.[N].configs.user_agent_filter.value
    string    配置UA黑白名单，当type=off时，非必传。最多配置50条规则，单条规则不超过100个字符，多条规则用“,”分割。
  elements.[N].configs.user_agent_filter.include_empty
    boolean    是否包含空User-Agent，true:包含，false：不包含。空User-Agent是指没有User-Agent字段或者该字段的值为空。如果黑名单且该字段值为true，则表示空User-Agent不允许访问，如果是白名单且该字段值为true，则表示空User-Agent允许访问。设置User-Agent黑名单时，默认值为false，设置User-Agent白名单时，默认值为true。
  elements.[N].configs.user_agent_filter.ua_list.[N]
    array<string>    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  elements.[N].configs.flow_limit_strategy.[N].strategy_type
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
  elements.[N].configs.flow_limit_strategy.[N].item_type
    string    **参数解释：**
     用量封顶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - bandwidth: 带宽封顶，单位: bit/s
    - traffic: 流量封顶，单位: byte
    
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].limit_value
    integer    **参数解释：**
    用量封顶阈值，域名用量达到该阈值后，将会停用域名
    **约束限制：**
    不涉及
    **取值范围：**
    必须为正整数
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].alarm_percent_threshold
    integer    **参数解释：**
    用量告警阈值，域名用量达到该阈值后，将会发送告警
    **约束限制：**
    不涉及
    **取值范围：**
    10-90
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].ban_time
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "account_id": "example****************accountid",
      "apply_time": 1700000000000,
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "operator_id": "example********************tmlid",
      "resources": [
        {
          "domain_name": "www.example.com",
          "error_msg": "",
          "status": "success"
        }
      ],
      "status": "success",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
