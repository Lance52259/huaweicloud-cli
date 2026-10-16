# ListKeyDetail

- 功能介绍：查询密钥详细信息。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/describe-key`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS ListKeyDetail --cli-profile=profileName --project_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_info.key_id
    string    密钥ID。
  key_info.domain_id
    string    用户域ID。
  key_info.key_alias
    string    密钥别名。
  key_info.realm
    string    密钥区域。
  key_info.key_spec
    string    密钥生成算法。
     - AES_256
     - SM4
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
     - SM2
  key_info.key_usage
    string    密钥用途。
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  key_info.key_description
    string    密钥描述。
  key_info.creation_date
    string    密钥创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_info.scheduled_deletion_date
    string    密钥计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_info.key_state
    string    密钥状态，满足正则匹配“^[1-5]{1}$”，枚举如下：
     - “1”表示待激活状态
     - “2”表示启用状态
     - “3”表示禁用状态
     - “4”表示计划删除状态
     - “5”表示等待导入状态
  key_info.default_key_flag
    string    默认主密钥标识，默认主密钥标识为1，非默认标识为0。
  key_info.key_type
    string    密钥类型。
  key_info.expiration_time
    string    密钥材料失效时间，时间戳，即从1970年1月1日至该时间的总秒数。
  key_info.origin
    string    密钥来源，默认为“kms”，枚举如下：
     - kms表示密钥材料由kms生成kms表示密钥材料由kms生成
     - external表示密钥材料由外部导入
  key_info.key_rotation_enabled
    string    密钥轮换状态，默认为“false”，表示关闭密钥轮换功能。
  key_info.sys_enterprise_project_id
    string    企业项目ID，默认为“0”。
     - 对于开通企业项目的用户，表示资源处于默认企业项目下。
     - 对于未开通企业项目的用户，表示资源未处于企业项目下。
  key_info.keystore_id
    string    密钥库ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_info": {
    "creation_date": "1502799822000",
    "default_key_flag": "0",
    "domain_id": "00074811d5c27c4f8d48bb91e4a1dcfd",
    "expiration_time": "1501578672000",
    "key_alias": "test",
    "key_description": "key_description",
    "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "key_rotation_enabled": "false",
    "key_spec": "AES_256",
    "key_state": "2",
    "key_type": "1",
    "key_usage": "ENCRYPT_DECRYPT",
    "origin": "kms",
    "realm": "test",
    "scheduled_deletion_date": "",
    "sys_enterprise_project_id": "0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
