# ShowKmsKey

查询主题下密钥ID。执行绑定KMS密钥时，用户需要先在IAM处创建名为smn_kms_agency的委托，并将资源操作权限授权给SMN服务。SMN会使用该委托进行查询密钥信息操作。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/kms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识。可以通过[查看主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ShowKmsKey --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    在DEW服务上创建的用户主密钥对应的密钥ID，具体参考在DEW服务上创建密钥章节。
  status
    string    密钥的状态字段，为枚举类型。
    - ENABLED状态为密钥启用状态，此时发布的消息均使用该主密钥创建的数据密钥进行加解密。
    - TO_BE_ACTIVATED状态为密钥待激活状态，当密钥未激活时，发布主题消息会返回失败，请前往DEW服务对密钥进行操作。
    - DISABLED状态为密钥禁用状态，当密钥已被禁用时，发布主题消息会返回失败，请前往DEW服务对密钥进行操作。
    - PENDING_DELETION状态为密钥计划删除状态，当密钥已被计划删除时，发布主题消息仍能正常使用该密钥。
    - PENDING_IMPORT状态为密钥计划导入状态，当密钥计划导入时，发布主题消息会返回失败，请前往DEW服务对密钥进行操作。
    - DELETED状态为密钥已删除状态，当密钥已删除后，SMN无法从DEW服务处获取有效的密钥，此时发布主题消息会返回失败，请重新在主题下配置可用的密钥。
  id
    string    密钥对应的资源ID，该ID由SMN服务生成。
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "d39453da9d6c4026ba0bb3ed1a6efc2d",
  "key_id": "9a618041-a917-49e0-bb3a-1a90163e97fe",
  "request_id": "c16810962f1140da82abcd9e783cf4e2",
  "status": "ENABLED"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": "SMN.0001",
  "message": "No permission to request resources.",
  "request_id": "c7da9c96193c4017b6d2250477107416"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00010008",
  "error_msg": "Topic information is not found.",
  "request_id": "135be5478b594200be295f6603f223bd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
