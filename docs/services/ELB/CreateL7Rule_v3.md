# CreateL7Rule

创建七层转发规则。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy_id
    required    string    path    **参数解释**：转发策略ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --rule.compare_type
    required    string    body    **参数解释**：转发匹配方式。
    
    **约束限制**：
    - type为HOST_NAME时仅支持EQUAL_TO，支持通配符*。
    - type为PATH时可以为REGEX，STARTS_WITH，EQUAL_TO。
    - type为METHOD、SOURCE_IP，仅支持EQUAL_TO。
    - type为HEADER、QUERY_STRING，仅支持EQUAL_TO，支持通配符*、？。
    
    **取值范围**：
    - EQUAL_TO 表示精确匹配。
    - REGEX 表示正则匹配。
    - STARTS_WITH 表示前缀匹配。
    
    **默认取值**：不涉及
  --rule.type
    required    string    body    **参数解释**：转发规则类别。
    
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
    [只支持取值为HOST_NAME，PATH。](tag:hcso_dt)
    
    **默认取值**：不涉及
  --rule.value
    required    string    body    **参数解释**：匹配项的值。比如转发规则匹配类型是域名匹配，则value表示域名的值。
    
    **约束限制**：仅当conditions空时该字段生效。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME时，字符串只能包含英文字母、数字、-、.或*，必须以字母、数字或*开头。若域名中包含\*，则\*只能出现在开头且必须以\*.开始。当\*开头时表示通配0~任一个字符。
    - 当转发规则类别type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以/开头。
    - 当转发规则类别type为METHOD、SOURCE_IP、HEADER、QUERY_STRING时，该字段无意义，使用conditions来指定key/value。
    
    **默认取值**：不涉及
  --rule.admin_state_up
    optional    boolean    body    **参数解释**：转发规则的管理状态。
    
    **约束限制**：只支持设置为true。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --rule.conditions.[N].key
    optional    string    body    **参数解释**：匹配项的名称。
    
    **约束限制**：同一个rule内的conditions列表中所有key必须相同。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME、PATH、METHOD、SOURCE_IP时，该字段固定为空字符串。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。key的长度限制1-40字符，只允许包含字母、数字和-_。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。key的长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写。
    
    **默认取值**：不涉及
  --rule.conditions.[N].value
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
  --rule.invert
    optional    boolean    body    **参数解释**：是否反向匹配。
    
    **约束限制**：不涉及
    
    **取值范围**：true、false
    
    **默认取值**：false
    
    不支持该字段，请勿使用。
  --rule.key
    optional    string    body    **参数解释**：匹配项的名称，比如转发规则匹配类型是请求头匹配，则key表示请求头参数的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --rule.project_id
    optional    string    body    **参数解释**：转发规则所在的项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB CreateL7Rule/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateL7Rule/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule": {
      "admin_state_up": true,
      "compare_type": "value",
      "conditions": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "invert": true,
      "key": "value",
      "project_id": "value",
      "type": "value",
      "value": "value"
    }
  },
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateL7Rule/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  rule.admin_state_up
    boolean    **参数解释**：转发规则的管理状态。
    
    **取值范围**：固定为true。
    
    不支持该字段，请勿使用。
  rule.compare_type
    string    **参数解释**：转发规则的匹配方式。
    
    **取值范围**：type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX，STARTS_WITH，EQUAL_TO。
  rule.key
    string    **参数解释**：匹配内容的键值。
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  rule.project_id
    string    **参数解释**：转发规则所在的项目ID。
    
    **取值范围**：不涉及
  rule.type
    string    **参数解释**：转发规则类别。
    
    **取值范围**：
    - HOST_NAME：匹配域名。
    - PATH：匹配请求路径。
    - METHOD：匹配请求方法。
    - HEADER：匹配请求头。
    - QUERY_STRING：匹配请求查询参数。
    - SOURCE_IP：匹配请求源IP地址。
    - COOKIE: 匹配cookie信息。
  rule.value
    string    **参数解释**：匹配内容的值。
    
    **取值范围**：
    - 当type为HOST_NAME时，字符串只能包含英文字母、数字、-.*，必须以字母、数字或*开头。若域名中包含*，则*只能出现在开头且必须以*.开始。当*开头时表示通配0~任一个字符。
    - 当type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以/开头。
    - 当type为METHOD、SOURCE_IP、HEADER、QUERY_STRING时，该字段无意义，使用conditions来指定key，value。
  rule.provisioning_status
    string    **参数解释**：provisioning状态。该字段无效，默认为ACTIVE。
    
    **取值范围**：
    - ACTIVE：已生效。
    - PENDING_CREATE：创建中。
    - ERROR：当前配置有误。
  rule.invert
    boolean    **参数解释**：是否反向匹配。
    
    **取值范围**：不涉及
  rule.id
    string    **参数解释**：规则ID。
    
    **取值范围**：不涉及
  rule.conditions.[N].key
    string    **参数解释**：匹配项的名称。
    
    **约束限制**：同一个rule内的conditions列表中所有key必须相同。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME、PATH、METHOD、SOURCE_IP时，该字段固定为空字符串。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。key的长度限制1-40字符，只允许包含字母、数字和-_。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。key的长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写。
    
    **默认取值**：不涉及
  rule.conditions.[N].value
    string    **参数解释**：匹配项的值。
    
    **约束限制**：同一个rule内的conditions列表中所有value不允许重复。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME时，key固定为空字符串，value表示域名的值。value长度1-128字符，字符串只能包含英文字母、数字、-.\*，必须以字母、数字或\*开头，\*只能出现在开头且必须以\*.开始。
    - 当转发规则类别type为PATH时，key固定为空字符串，value表示请求路径的值。value长度1-128字符。当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以"/"开头。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。value长度限制1-128字符，不支持空格，双引号，支持以下通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。value长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写，支持通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）
    - 当转发规则类别type为METHOD时，key固定为空字符串，value表示请求方式。value取值范围为：GET, PUT,POST,DELETE, PATCH, HEAD, OPTIONS。
    
    - 当转发规则类别type为SOURCE_IP时，key固定为空字符串，value表示请求源地址。value为CIDR格式，支持ipv4，ipv6。例如192.168.0.2/32，2049::49/64。
    
    **默认取值**：不涉及
  rule.created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  rule.updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "3639f1b7-f04b-496e-9218-ec5a9e493f69",
  "rule": {
    "admin_state_up": true,
    "compare_type": "EQUAL_TO",
    "conditions": null,
    "created_at": "2025-04-29T14:53:09Z",
    "id": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7",
    "invert": false,
    "key": null,
    "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "provisioning_status": "ACTIVE",
    "type": "PATH",
    "updated_at": "2025-04-29T14:53:09Z",
    "value": "/bbb.html"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
