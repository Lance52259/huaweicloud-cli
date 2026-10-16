# ListKmsTdeKey

查询当前可使用的kms秘钥列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/kms/list-keys/{{kms_project_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --kms_project_name
    required    string    path    **参数解释**:
    GaussDB使用透明加密的KMS主密钥ID所在资源空间名称。
    获取方法请参见[获取项目名称](https://support.huaweicloud.com/api-gaussdb/gaussdb_api_196.html)。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListKmsTdeKey --cli-profile=profileName --project_id=value --kms_project_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_details.[N].key_id
    string    **参数解释**:
    秘钥ID。
    **取值范围**:
    不涉及。
  key_details.[N].default_key_flag
    string    **参数解释**:
    默认主密钥标识。
    **取值范围**:
    默认主密钥标识为1，非默认标识为0。
  key_details.[N].key_alias
    string    **参数解释**:
    密钥别名。
    **取值范围**:
    不涉及。
  key_details.[N].key_spec
    string    **参数解释**:
    密钥生成算法。
    **取值范围**:
    - AES_256
    - SM4
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
    - ALL
  key_details.[N].domain_id
    string    **参数解释**:
    用户域ID。
    **取值范围**:
    不涉及。
  key_details.[N].key_state
    string    **参数解释**:
    秘钥状态。
    **取值范围**:
    - “1”表示待激活状态。
    - “2”表示启用状态。
    - “3”表示禁用状态。
    - “4”表示计划删除状态。
    - “5”表示等待导入状态。
  authorized_id
    string    **参数解释**:
    授权用户ID，在开启透明加密能力时，必须对当前用户ID进行授权。
    授权操作参考创建授权接口 https://support.huaweicloud.com/api-dew/CreateGrant.html。
    **取值范围**:
    不涉及。
  authorized_name
    string    **参数解释**:
    授权用户名称。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorized_id": "6a4ace47839542ff841520769123131",
  "authorized_name": "default_kms_user",
  "key_details": [
    {
      "default_key_flag": "0",
      "domain_id": "0611e0475e00d5d10fabc017d8af04a0",
      "key_alias": "KMS-hwx627992",
      "key_id": "1df79795-a726-460a-baed-2585309b7566",
      "key_spec": "AES_256",
      "key_state": "2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
