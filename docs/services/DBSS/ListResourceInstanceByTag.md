# ListResourceInstanceByTag

根据标签查询资源实例列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    **参数解释**：
     资源类型。
    **约束限制**：
    不涉及
    **取值范围**：
     - auditInstance：审计 
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于10000
    **默认取值**：
    默认值为1000
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
  --matches.[N].key
    optional    string    body    键，目前仅支持：resource_name
  --matches.[N].value
    optional    string    body    值，需要匹配的资源名称
  --not_tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系
  --not_tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系
  --tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段
```

## 请求示例

1. 执行 `hcloud DBSS ListResourceInstanceByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListResourceInstanceByTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DBSS ListResourceInstanceByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_name
    string    资源名称，资源没有名称时默认为空字符串，eip返回ip地址。
  resources.[N].resource_detail
    object    资源详情。 资源对象，用于扩展，默认为空。
  resources.[N].tags.[N].key
    string    键。最大长度128个字符。
  resources.[N].tags.[N].value
    string    值
  resources.[N].sys_tags.[N].key
    string    键。最大长度128个字符。
  resources.[N].sys_tags.[N].value
    string    值。每个值最大长度255个字符。
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resource1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "5aa119a8-d25b-45a7-8d1b-88e127885635"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
