# ListSecurityPolicies

查询自定义安全策略列表。[荷兰region不支持自定义安全策略功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/security-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ciphers
    optional    array<string>    query    **参数解释**：冒号分隔的自定义安全策略的加密套件。
    
    支持多值查询，查询条件格式：*ciphers=xxx&ciphers=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：自定义安全策略的描述信息。
    
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --id
    optional    array<string>    query    **参数解释**：自定义安全策略的ID。
    
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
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
  --name
    optional    array<string>    query    **参数解释**：自定义安全策略的名称。
    
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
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
  --protocols
    optional    array<string>    query    **参数解释**：空格分隔的自定义安全策略的TLS协议。
    
    支持多值查询，查询条件格式：*protocols=xxx&protocols=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListSecurityPolicies/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListSecurityPolicies/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ciphers": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "protocols": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListSecurityPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_policies.[N].id
    string    **参数解释**：自定义安全策略的ID。
    
    **取值范围**：不涉及
  security_policies.[N].project_id
    string    **参数解释**：自定义安全策略的项目ID。
    
    **取值范围**：不涉及
  security_policies.[N].name
    string    **参数解释**：自定义安全策略的名称。
    
    **取值范围**：不涉及
  security_policies.[N].description
    string    **参数解释**：自定义安全策略的描述。
    
    **取值范围**：不涉及
  security_policies.[N].listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  security_policies.[N].protocols.[N]
    array<string>    **参数解释**：自定义安全策略的TLS协议列表。
    
    **取值范围**：不涉及
  security_policies.[N].ciphers.[N]
    array<string>    **参数解释**：自定义安全策略的加密套件列表。
    
    **取值范围**：不涉及
  security_policies.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  security_policies.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  security_policies.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "04e5d426-628c-42db-867c-fcaefbed2cab",
    "previous_marker": "03cf511a-d130-445e-9b02-12d7049ddabf"
  },
  "request_id": "88424a61-6fa1-4850-aa8b-ce31d78abcf2",
  "security_policies": [
    {
      "ciphers": [
        "AES128-SHA",
        "TLS_AES_128_GCM_SHA256",
        "TLS_AES_256_GCM_SHA384",
        "TLS_CHACHA20_POLY1305_SHA256",
        "TLS_AES_128_CCM_SHA256",
        "TLS_AES_128_CCM_8_SHA256"
      ],
      "created_at": "2021-02-06T10:07:10Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "03cf511a-d130-445e-9b02-12d7049ddabf",
      "listeners": [
        {
          "id": "6f7c0d75-81c4-4735-87a0-dc5df0f27f5a"
        }
      ],
      "name": "test_security_policy",
      "project_id": "7a9941d34fc1497d8d0797429ecfd354",
      "protocols": [
        "TLSv1",
        "TLSv1.3"
      ],
      "updated_at": "2021-02-06T10:07:10Z"
    },
    {
      "ciphers": [
        "CAMELLIA128-SHA",
        "TLS_AES_256_GCM_SHA384",
        "TLS_CHACHA20_POLY1305_SHA256",
        "TLS_AES_128_CCM_SHA256",
        "TLS_AES_128_CCM_8_SHA256"
      ],
      "created_at": "2021-02-06T10:01:58Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "04e5d426-628c-42db-867c-fcaefbed2cab",
      "listeners": [
        {
          "id": "e19b7379-807e-47fb-b53d-46aff540580c"
        }
      ],
      "name": "update_securitypolicy",
      "project_id": "7a9941d34fc1497d8d0797429ecfd354",
      "protocols": [
        "TLSv1.2",
        "TLSv1.1",
        "TLSv1.3"
      ],
      "updated_at": "2021-03-20T07:18:59Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
