# DeleteInferApiKey

本接口用于删除指定的apikey，适用于管理员需要撤销对某个应用程序或用户的访问权限的场景。调用此接口前，确保已获取到需要删除的apikey，并确认apikey未在其他服务中使用。删除成功后，该apikey将无法再用于访问任何相关服务。如果尝试删除不存在或已删除的apikey，将返回相应的异常信息，提示用户检查apikey的有效性。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/services/api-keys/{{key_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    path    **参数解释：**
    apikey_id，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的apikey，其中key_id字段即为apikey_id。
    **约束限制：**
    不涉及。
    **取值范围：**
    apikey_id只能由英文小写字母、数字组成，且长度为32个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud ModelArts DeleteInferApiKey --cli-profile=profileName --project_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    **参数解释：**
    api-key的ID，在[创建API_KEY](CreateInferApiKey.xml)时即可在返回体中获取，也可通过[查询api-keys列表](ListInferApiKeys.xml)获取当前用户拥有的api-key，其中id字段即为api-key的ID。
    **取值范围：**
    UUID格式。
  name
    string    **参数解释：**
    api-key的名称，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-64个字符，可以包含字母、汉字、数字、连字符和下划线。
  description
    string    **参数解释：**
    api-key的描述，在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **取值范围：**
    支持1-256个字符，可以包含字母、汉字、数字、连字符和下划线。
  create_time
    string    **参数解释：**
    api-key的创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字，如1609459200000。
  scope
    string    **参数解释：**
    api-key生效范围。
    **取值范围：**
    - USER：表示生效范围为用户级别，可以访问该用户创建的所有在线服务。
    - SERVICE：表示生效范围为单个服务，可以访问绑定该api-key的在线服务。
  domain_id
    string    **参数解释：**
    用户domain ID。获取方法请参见[获取账号名和账号ID](modelarts_03_0148.xml)。
    **取值范围：**
    账号ID。
  project_id
    string    **参数解释：**
    [用户项目ID](tag:hws,hws_hk,fcs,fcs_super)[资源空间ID](tag:hcs,hcs_sm)。获取方法请参见[[获取项目ID和名称](tag:hws,hws_hk,fcs,fcs_super)[获取资源空间ID和名称](tag:hcs,hcs_sm)](modelarts_03_0147.xml)。
    **取值范围：**
    账号的项目ID。
  services.[N].id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    服务ID。
  services.[N].name
    string    **参数解释：**
    服务名。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
  workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    工作空间ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1743494875405,
  "description": "test",
  "domain_id": "04f258c83e00d5****example",
  "key_id": "8a0e847095f063aa0****example",
  "name": "api-keys-name-test",
  "project_id": "04f258c84780d5****example",
  "scope": "SERVICE",
  "services": [],
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
