# ListKmsByTags

- 功能介绍：查询密钥实例。通过标签过滤，查询指定用户主密钥的详细信息。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/{{resource_instances}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_instances
    required    string    path    资源实例，固定值为resource_instances
  --action
    optional    string    body    操作标识（可设置为“filter”或者“count”）。
     - filter：表示过滤。
     - count：表示查询总条数。
  --limit
    optional    string    body    查询记录数（“action”为“count”时，无需设置此参数），如果“action”为“filter”，默认为“10”。
    limit的取值范围为“1-1000”。
  --matches.[N].key
    optional    string    body    键。
    最大长度36个unicode字符。 key不能为空。不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  --matches.[N].value
    optional    string    body    值。
    每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  --offset
    optional    string    body    索引位置。从offset指定的下一条数据开始查询。查询第一页数据时，将查询前一页数据时响应体中的值带入此参数（“action”为“count”时，无需设置此参数）。如果“action”为“filter”，offset默认为“0”。
    offset必须为数字，不能为负数。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
  --tags.[N].key
    optional    string    body    键。
    最大长度36个unicode字符。 key不能为空。不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值集合
```

## 请求示例

1. 执行 `hcloud KMS ListKmsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ListKmsByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "sequence": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_instances": "value"
  }
}
```

```bash
hcloud KMS ListKmsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_detail.key_id
    string    密钥ID。
  resources.[N].resource_detail.domain_id
    string    用户域ID。
  resources.[N].resource_detail.key_alias
    string    密钥别名。
  resources.[N].resource_detail.realm
    string    密钥区域。
  resources.[N].resource_detail.key_spec
    string    密钥生成算法。
     - AES_256
     - SM4
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
     - SM2
  resources.[N].resource_detail.key_usage
    string    密钥用途。
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  resources.[N].resource_detail.key_description
    string    密钥描述。
  resources.[N].resource_detail.creation_date
    string    密钥创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  resources.[N].resource_detail.scheduled_deletion_date
    string    密钥计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
  resources.[N].resource_detail.key_state
    string    密钥状态，满足正则匹配“^[1-5]{1}$”，枚举如下：
     - “1”表示待激活状态
     - “2”表示启用状态
     - “3”表示禁用状态
     - “4”表示计划删除状态
     - “5”表示等待导入状态
  resources.[N].resource_detail.default_key_flag
    string    默认主密钥标识，默认主密钥标识为1，非默认标识为0。
  resources.[N].resource_detail.key_type
    string    密钥类型。
  resources.[N].resource_detail.expiration_time
    string    密钥材料失效时间，时间戳，即从1970年1月1日至该时间的总秒数。
  resources.[N].resource_detail.origin
    string    密钥来源，默认为“kms”，枚举如下：
     - kms表示密钥材料由kms生成kms表示密钥材料由kms生成
     - external表示密钥材料由外部导入
  resources.[N].resource_detail.key_rotation_enabled
    string    密钥轮换状态，默认为“false”，表示关闭密钥轮换功能。
  resources.[N].resource_detail.sys_enterprise_project_id
    string    企业项目ID，默认为“0”。
     - 对于开通企业项目的用户，表示资源处于默认企业项目下。
     - 对于未开通企业项目的用户，表示资源未处于企业项目下。
  resources.[N].resource_detail.keystore_id
    string    密钥库ID
  resources.[N].resource_name
    string    资源名称，默认为空字符串。
  resources.[N].tags.[N].key
    string    键。
    最大长度36个unicode字符。 key不能为空。不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  resources.[N].tags.[N].value
    string    值。
    每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符“ASCII(0-31)”、“*”、“<”、“>”、“\”、“=”。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": [
        {
          "creation_date": 1521449277000,
          "default_key_flag": 0,
          "domain_id": "4B688Fb77412Aee5570E7ecdbeB5afdc",
          "expiration_time": "",
          "key_alias": "tagTest_xmdmi",
          "key_description": "123",
          "key_id": "90c03e67-5534-4ed0-acfa-89780e47a535",
          "key_rotation_enabled": false,
          "key_state": 2,
          "key_type": 1,
          "origin": "kms",
          "realm": "test",
          "scheduled_deletion_date": "",
          "sys_enterprise_project_id": "0"
        }
      ],
      "resource_id": "90c03e67-5534-4ed0-acfa-89780e47a535",
      "resource_name": "tagTest_xmdmi",
      "tags": [
        {
          "key": "key",
          "value": "testValue!"
        },
        {
          "key": "haha",
          "value": "testValue"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
