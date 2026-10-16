# ShowKmsKeyDetail

查询KMS秘钥详情。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/kms/{{kms_key_id}}/describe-key/{{kms_project_name}}`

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
  --kms_key_id
    required    string    path    **参数解释**:
    kms秘钥ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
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
hcloud GaussDBforopenGauss ShowKmsKeyDetail --cli-profile=profileName --project_id=value --kms_key_id=value --kms_project_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    **参数解释**:
    秘钥ID。
    **取值范围**:
    不涉及。
  key_alias
    string    **参数解释**:
    密钥别名。
    **取值范围**:
    不涉及。
  domain_id
    string    **参数解释**:
    用户域ID。
    **取值范围**:
    不涉及。
  key_state
    string    **参数解释**:
    秘钥状态。
    **取值范围**:
    - “1”表示待激活状态。
    - “2”表示启用状态。
    - “3”表示禁用状态。
    - “4”表示计划删除状态。
    - “5”表示等待导入状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "5cf7b58fe8f14bacaa1abe2ec01feb5f",
  "key_alias": "KMS-gaussdb-te",
  "key_id": "48891736-c787-4f17-8f6c-9e227e9ca4c7",
  "key_state": "2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
