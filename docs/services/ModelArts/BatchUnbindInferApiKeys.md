# BatchUnbindInferApiKeys

本接口用于将已绑定的apikey从指定服务中批量解绑，适用于需要撤销多个apikey对特定服务的访问权限的场景。调用此接口前，确保已获取到需要解绑的多个apikey，并确认这些apikey当前绑定在指定服务上。解绑成功后，这些apikey将不再对指定服务生效，但仍可继续用于其他服务。如果尝试解绑不存在或未绑定到指定服务的apikey，将返回相应的异常信息，提示用户检查apikey的有效性和绑定状态。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/{{service_id}}/api-keys/batch-unbind`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --key_ids.[N].key_id
    optional    string    body    **参数解释：**
    apikey_id，在创建API_KEY时即可在返回体中获取，也可通过查询api-keys列表获取当前用户拥有的apikey，其中key_id字段即为apikey_id。
    **约束限制：**
    不涉及。
    **取值范围：**
    apikey_id只能由英文小写字母、数字组成，且长度为32个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud ModelArts BatchUnbindInferApiKeys --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    请求解绑apikey总个数。
    **取值范围：**
    不涉及。
  success_count
    integer    **参数解释：**
    解绑apikey成功个数。
    **取值范围：**
    不涉及。
  success_items.[N].key_id
    string    **参数解释：**
    api-key的ID，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的api-key，其中id字段即为api-key的ID。
    **取值范围：**
    UUID格式。
  success_items.[N].name
    string    **参数解释：**
    api-key的名称，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-64个字符，可以包含字母、汉字、数字、连字符和下划线。
  success_items.[N].description
    string    **参数解释：**
    api-key的描述，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-256个字符，可以包含字母、汉字、数字、连字符和下划线。
  success_items.[N].create_time
    string    **参数解释：**
    api-key的创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字，如1609459200000。
  success_items.[N].scope
    string    **参数解释：**
    api-key生效范围。
    **取值范围：**
    - USER：表示生效范围为用户级别，可以访问该用户创建的所有在线服务。
    - SERVICE：表示生效范围为单个服务，可以访问绑定该api-key的在线服务。
  success_items.[N].domain_id
    string    **参数解释：**
    用户domain ID。获取方法请参见[获取账号名和账号ID](modelarts_03_0148.xml)。
    **取值范围：**
    账号ID。
  success_items.[N].project_id
    string    **参数解释：**
    [用户项目ID](tag:hws,hws_hk,fcs,fcs_super)[资源空间ID](tag:hcs,hcs_sm)。获取方法请参见[[获取项目ID和名称](tag:hws,hws_hk,fcs,fcs_super)[获取资源空间ID和名称](tag:hcs,hcs_sm)](modelarts_03_0147.xml)。
    **取值范围：**
    账号的项目ID。
  success_items.[N].services.[N].id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    服务ID。
  success_items.[N].services.[N].name
    string    **参数解释：**
    服务名。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
  success_items.[N].workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    工作空间ID。
  failure_count
    integer    **参数解释：**
    解绑apikey失败个数。
    **取值范围：**
    不涉及。
  failure_items.[N].key_id
    string    **参数解释：**
    api-key的ID，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的api-key，其中id字段即为api-key的ID。
    **取值范围：**
    UUID格式。
  failure_items.[N].error_code
    string    **参数解释：**
    ModelArts错误码。
    **取值范围：**
    不涉及。
  failure_items.[N].error_msg
    string    **参数解释：**
    具体错误信息。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure_count": 1,
  "failure_items": [
    {
      "error_code": "ModelArts.8024",
      "error_msg": "bd689f90-bbf5-4638-a96b-f****example service not found",
      "key_id": "8a0e4a2d95e088ea01****example"
    }
  ],
  "success_count": 1,
  "success_items": [
    {
      "create_time": 1743228962325,
      "description": "test",
      "domain_id": "04f258c83e00d****example",
      "key_id": "8a0e4a2d95e088ea****example",
      "name": "testttt",
      "project_id": "04f258c84780d5a****example",
      "scope": "SERVICE",
      "services": [
        {
          "id": "bd689f90-bbf5-4638-a96b-f3****example",
          "name": "service_name***example"
        }
      ],
      "workspace_id": "eab57afd5e8a4fc9a6****example"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
