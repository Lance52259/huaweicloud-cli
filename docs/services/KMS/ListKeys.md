# ListKeys

- 功能介绍：查询用户所有密钥列表。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/list-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。
    用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。
    此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件.
    - 取值为“all”
    - 取值为“0”
    - 满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --key_spec
    optional    string    body    密钥生成算法，默认为“AES_256”。查询所有（包含非对称）密钥需要指定参数“ALL”。
     - AES_256
     - SM4
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
     - SM2
     - ALL
  --key_state
    optional    string    body    密钥状态，满足正则匹配“^[1-5]{1}$”，枚举如下：
     - “1”表示待激活状态
     - “2”表示启用状态
     - “3”表示禁用状态
     - “4”表示计划删除状态
     - “5”表示等待导入状态
  --limit
    optional    string    body    指定查询返回记录条数，如果指定查询记录条数小于存在的条数，响应参数“truncated”将返回“true”，表示存在分页。取值在密钥最大个数范围以内。例如：100
  --marker
    optional    string    body    分页查询起始位置标识。分页查询收到的响应参数“truncated”为“true”时，可以发送连续的请求获取更多的记录条数，“marker”设置为响应的next_marker的值。例如：10
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

1. 执行 `hcloud KMS ListKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS ListKeys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "key_spec": "value",
    "key_state": "value",
    "limit": "value",
    "marker": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ListKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keys.[N]
    array<string>    密钥ID
  key_details.[N].key_id
    string    密钥ID。
  key_details.[N].domain_id
    string    用户域ID。
  key_details.[N].key_alias
    string    密钥别名。
  key_details.[N].realm
    string    密钥区域。
  key_details.[N].key_spec
    string    密钥生成算法。
     - AES_256
     - SM4
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
     - SM2
  key_details.[N].key_usage
    string    密钥用途。
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  key_details.[N].key_description
    string    密钥描述。
  key_details.[N].creation_date
    string    密钥创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_details.[N].scheduled_deletion_date
    string    密钥计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_details.[N].key_state
    string    密钥状态，满足正则匹配“^[1-5]{1}$”，枚举如下：
     - “1”表示待激活状态
     - “2”表示启用状态
     - “3”表示禁用状态
     - “4”表示计划删除状态
     - “5”表示等待导入状态
  key_details.[N].default_key_flag
    string    默认主密钥标识，默认主密钥标识为1，非默认标识为0。
  key_details.[N].key_type
    string    密钥类型。
  key_details.[N].expiration_time
    string    密钥材料失效时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_details.[N].origin
    string    密钥来源，默认为“kms”，枚举如下：
     - kms表示密钥材料由kms生成kms表示密钥材料由kms生成
     - external表示密钥材料由外部导入
  key_details.[N].key_rotation_enabled
    string    密钥轮换状态，默认为“false”，表示关闭密钥轮换功能。
  key_details.[N].sys_enterprise_project_id
    string    企业项目ID，默认为“0”。
     - 对于开通企业项目的用户，表示资源处于默认企业项目下。
     - 对于未开通企业项目的用户，表示资源未处于企业项目下。
  key_details.[N].keystore_id
    string    密钥库ID
  next_marker
    string    获取下一页所需要传递的“marker”值。当“truncated”为“false”时，“next_marker”为空。
  truncated
    string    是否还有下一页：
    - “true”表示还有数据。
    - “false”表示已经是最后一页。
  total
    integer    密钥总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_details": [
    {
      "creation_date": "1502799822000",
      "default_key_flag": "0",
      "domain_id": "00074811d5c27c4f8d48bb91e4a1dcfd",
      "expiration_time": "1501578672000",
      "key_alias": "test",
      "key_description": "key_description",
      "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "key_rotation_enabled": "true",
      "key_spec": "AES_256",
      "key_state": "2",
      "key_type": "1",
      "key_usage": "ENCRYPT_DECRYPT",
      "origin": "kms",
      "realm": "cn-north-7",
      "scheduled_deletion_date": "",
      "sys_enterprise_project_id": "0"
    },
    {
      "creation_date": "1502799822000",
      "default_key_flag": "0",
      "domain_id": "00074811d5c27c4f8d48bb91e4a1dcfd",
      "expiration_time": "1501578672000",
      "key_alias": "test",
      "key_description": "key_description",
      "key_id": "2e258389-bb1e-4568-a1d5-e1f50adf70ea",
      "key_rotation_enabled": "true",
      "key_spec": "AES_256",
      "key_state": "2",
      "key_type": "1",
      "key_usage": "ENCRYPT_DECRYPT",
      "origin": "kms",
      "realm": "realm",
      "scheduled_deletion_date": "",
      "sys_enterprise_project_id": "0"
    }
  ],
  "keys": [
    "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "2e258389-bb1e-4568-a1d5-e1f50adf70ea"
  ],
  "next_marker": "",
  "total": 2,
  "truncated": "false"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
