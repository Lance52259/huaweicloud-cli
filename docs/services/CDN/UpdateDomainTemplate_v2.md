# UpdateDomainTemplate

修改域名模板。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/configuration/templates/{{tml_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tml_id
    required    string    path    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_name
    required    string    body    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
  --configs.cache_rules.[N].follow_origin
    optional    string    body    缓存遵循源站开关，on：打开，off：关闭。
     > 默认值为off。
  --configs.cache_rules.[N].force_cache
    optional    string    body    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段，默认关闭强制缓存功能。强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节。on：打开强制缓存，off：关闭强制缓存
  --configs.cache_rules.[N].match_type
    optional    string    body    匹配类型:
    - all：匹配所有文件，
    - file_extension：按文件后缀匹配，
    - catalog：按目录匹配，
    - full_path：全路径匹配，
    - home_page：按首页匹配。
      > 配置单条缓存规则时，可不传，默认为all。
      > 配置多条缓存规则时，此参数必传。
  --configs.cache_rules.[N].match_value
    optional    string    body    缓存匹配设置， 当match_type为all时，为空。当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”进行分隔， 如.jpg,.zip,.exe，并且输入的文 件名后缀总数不超过20个。 当match_type为catalog时，为目录，输入要求以“/”作为首字符， 以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个。  当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件， 如/test/index.html,/test/\*.jpg。 当match_type为home_page时，为空。
  --configs.cache_rules.[N].priority
    optional    integer    body    此条缓存规则的优先级, 默认值1，数值越大，优先级越高，取值范围为1-100，优先级不能相同。
  --configs.cache_rules.[N].ttl
    optional    integer    body    缓存过期时间，最大支持365天。
     > 默认值为0。
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    缓存过期时间单位，s：秒；m：分；h：小时；d：天。
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    URL参数：
    - del_params：忽略指定URL参数，
    - reserve_params：保留指定URL参数，
    - ignore_url_params：忽略全部URL参数，
    - full_url：使用完整URL参数。
      > 不传此参数时，默认为full_url。
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    URL参数值，最多设置10条，以","分隔。
     > 当url_parameter_type为del_params或reserve_params时必填。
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
    必须为正整数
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
  --configs.http_response_header.[N].action
    optional    string    body    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  --configs.http_response_header.[N].name
    optional    string    body    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  --configs.http_response_header.[N].value
    optional    string    body    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  --configs.ip_filter.type
    optional    string    body    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  --configs.ip_filter.value
    optional    string    body    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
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
  --configs.referer.include_empty
    optional    boolean    body    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，true:包含空，false：不包含空，默认值false。
  --configs.referer.type
    optional    string    body    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  --configs.referer.value
    optional    string    body    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过500个，端口取值范围1-65535。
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
  --remark
    optional    string    body    **参数解释：**
    域名模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CDN UpdateDomainTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainTemplate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configs": {
      "cache_rules": [
        {
          "follow_origin": "value",
          "force_cache": "value",
          "match_type": "value",
          "match_value": "value",
          "priority": 1,
          "ttl": 1,
          "ttl_unit": "value",
          "url_parameter_type": "value",
          "url_parameter_value": "value"
        }
      ],
      "compress": {
        "compress_max_length": 1,
        "compress_min_length": 1,
        "file_type": "value",
        "status": "value",
        "type": "value"
      },
      "flow_limit_strategy": [
        {
          "alarm_percent_threshold": 1,
          "ban_time": 1,
          "item_type": "value",
          "limit_value": 1,
          "strategy_type": "value"
        }
      ],
      "http_response_header": [
        {
          "action": "value",
          "name": "value",
          "value": "value"
        }
      ],
      "ip_filter": {
        "type": "value",
        "value": "value"
      },
      "origin_follow302_status": "value",
      "origin_range_status": "value",
      "referer": {
        "include_empty": true,
        "type": "value",
        "value": "value"
      },
      "user_agent_filter": {
        "include_empty": true,
        "type": "value",
        "ua_list": [
          {}
        ],
        "value": "value"
      }
    },
    "remark": "value",
    "tml_name": "value"
  },
  "path": {
    "tml_id": "value"
  }
}
```

```bash
hcloud CDN UpdateDomainTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
