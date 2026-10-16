# CreateInferApiKey

本接口用于在系统中创建一个新的API_KEY，适用于需要为用户或应用程序生成访问凭证的场景。调用此接口前，确保已具备相应的创建权限，并提供必要的参数，如用户ID或应用程序ID。创建成功后，系统将生成一个唯一的API_KEY，并返回该API_KEY的详细信息，包括API_KEY值、创建时间等。如果提供的参数无效或系统中已存在相同的API_KEY，将返回相应的异常信息，提示用户检查输入数据的有效性。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/api-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释：**
    api-key名称，用户在[创建API_KEY](CreateInferApiKey.xml)时自定义。
    **约束限制：**
    api-key在删除之前名字不能重复。
    **取值范围：**
    支持1-64个字符，可以包含字母、汉字、数字、连字符和下划线。
    **默认取值：**
    不涉及。
  --scope
    required    string    body    **参数解释：**
    api-key生效范围。
    **约束限制：**
    不涉及。
    **取值范围：**
    - USER：表示生效范围为用户级别，可以访问该用户创建的所有在线服务。
    - SERVICE：表示生效范围为单个服务，可以访问绑定该api-key的在线服务。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    api-key描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不可以超过256，不能包含感叹号，大于号，小于号，等号，与，单引号，双引号。
    **默认取值：**
    默认为空。
```

## 请求示例

```bash
hcloud ModelArts CreateInferApiKey --cli-profile=profileName --project_id=value --name=value --scope=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        应用密钥文件。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"id,api_key,scope,workspace_id,create_time,domain_id,project_id\n2c9080f097****example,******,SERVICE,0,2025-05-28T10:04:53.272696578,e57495061d744****example,b33fd65d96474****example\n"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
