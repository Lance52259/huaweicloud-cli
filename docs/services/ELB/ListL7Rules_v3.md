# ListL7Rules

查询转发规则列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy_id
    required    string    path    **参数解释**：策略ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --admin_state_up
    optional    boolean    query    **参数解释**：转发规则的管理状态。
    不支持该字段，请勿使用。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --compare_type
    optional    array<string>    query    **参数解释**：转发匹配方式。
    支持多值查询，查询条件格式：*compare_type=xxx&compare_type=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - EQUAL_TO 表示精确匹配。
    - REGEX 表示正则匹配。
    - STARTS_WITH 表示前缀匹配。
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:l7rules:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：转发规则ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --invert
    optional    boolean    query    **参数解释**：是否反向匹配。
    
    **约束限制**：不涉及
    
    **取值范围**：false
    
    **默认取值**：不涉及
  --key
    optional    array<string>    query    **参数解释**：匹配内容的键值，用于标识规则。
    支持多值查询，查询条件格式：*key=xxx&key=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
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
  --provisioning_status
    optional    array<string>    query    **参数解释**：转发规则的配置状态。
    支持多值查询，查询条件格式：*provisioning_status=xxx&provisioning_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ACTIVE：已生效。
    - PENDING_CREATE：创建中。
    - ERROR：当前配置有误。
    
    **默认取值**：不涉及
  --type
    optional    array<string>    query    **参数解释**：匹配类别。
    支持多值查询，查询条件格式：*type=xxx&type=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - HOST_NAME：匹配域名。
    - PATH：匹配请求路径。
    
    **默认取值**：不涉及
  --value
    optional    array<string>    query    **参数解释**：匹配内容的值。
    支持多值查询，查询条件格式：*value=xxx&value=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListL7Rules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListL7Rules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "compare_type": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "invert": true,
    "key": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "provisioning_status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "value": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListL7Rules/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  rules.[N].admin_state_up
    boolean    **参数解释**：转发规则的管理状态。
    
    **取值范围**：固定为true。
    
    不支持该字段，请勿使用。
  rules.[N].compare_type
    string    **参数解释**：转发规则的匹配方式。
    
    **取值范围**：type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX，STARTS_WITH，EQUAL_TO。
  rules.[N].key
    string    **参数解释**：匹配内容的键值。
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  rules.[N].project_id
    string    **参数解释**：转发规则所在的项目ID。
    
    **取值范围**：不涉及
  rules.[N].type
    string    **参数解释**：转发规则类别。
    
    **取值范围**：
    - HOST_NAME：匹配域名。
    - PATH：匹配请求路径。
    - METHOD：匹配请求方法。
    - HEADER：匹配请求头。
    - QUERY_STRING：匹配请求查询参数。
    - SOURCE_IP：匹配请求源IP地址。
    - COOKIE: 匹配cookie信息。
  rules.[N].value
    string    **参数解释**：匹配内容的值。
    
    **取值范围**：
    - 当type为HOST_NAME时，字符串只能包含英文字母、数字、-.*，必须以字母、数字或*开头。若域名中包含*，则*只能出现在开头且必须以*.开始。当*开头时表示通配0~任一个字符。
    - 当type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以/开头。
    - 当type为METHOD、SOURCE_IP、HEADER、QUERY_STRING时，该字段无意义，使用conditions来指定key，value。
  rules.[N].provisioning_status
    string    **参数解释**：provisioning状态。该字段无效，默认为ACTIVE。
    
    **取值范围**：
    - ACTIVE：已生效。
    - PENDING_CREATE：创建中。
    - ERROR：当前配置有误。
  rules.[N].invert
    boolean    **参数解释**：是否反向匹配。
    
    **取值范围**：不涉及
  rules.[N].id
    string    **参数解释**：规则ID。
    
    **取值范围**：不涉及
  rules.[N].conditions.[N].key
    string    **参数解释**：匹配项的名称。
    
    **约束限制**：同一个rule内的conditions列表中所有key必须相同。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME、PATH、METHOD、SOURCE_IP时，该字段固定为空字符串。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。key的长度限制1-40字符，只允许包含字母、数字和-_。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。key的长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写。
    
    **默认取值**：不涉及
  rules.[N].conditions.[N].value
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
  rules.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  rules.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7"
  },
  "request_id": "ae4dbd7d-9271-4040-98b6-3bfe45bb15ee",
  "rules": [
    {
      "admin_state_up": true,
      "compare_type": "STARTS_WITH",
      "conditions": null,
      "created_at": "2025-04-29T14:53:09Z",
      "id": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7",
      "invert": false,
      "key": null,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "provisioning_status": "ACTIVE",
      "type": "PATH",
      "updated_at": "2025-04-29T14:53:09Z",
      "value": "/ccc.html"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
