# CreateInferTempApiKey

本接口用于在系统中创建一个新的临时API_KEY，适用于需要为用户或应用程序生成临时访问凭证的场景。调用此接口前，确保已具备相应的创建权限，并提供必要的参数，如用户ID或应用程序ID。创建成功后，系统将生成一个唯一的API_KEY，并返回该API_KEY的详细信息，包括临时API_KEY值、创建时间等。如果提供的参数无效，将返回相应的异常信息，提示用户检查输入数据的有效性。
临时API KEY使用方法：
**预测接口**加上两个header：
X-Api-Key-Type=temp
Authorization=临时API KEY
**取值范围：**
- normal：普通API KEY
- temp：临时API KEY
**默认取值：**
normal。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/api-keys/temp`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --expire_time
    optional    integer    body    **参数解释：**
    过期时间。
    **约束限制：**
    不能是小数。
    **取值范围：**
    最少1小时，最多24小时。
    **默认取值：**
    不涉及。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ModelArts CreateInferTempApiKey --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_key
    string    **参数解释：**
    临时apikey。
    **取值范围：**不涉及。
  expire_time
    integer    **参数解释：**
    临时apikey超时时间。
    **取值范围：**不涉及。
  create_time
    integer    **参数解释：**
    临时apikey创建时间。
    **取值范围：**不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_key": "eyJkb21haW5faWQiOiIwNGYyNThjODN****example",
  "create_time": 1783044280635,
  "expire_time": 1783051480635
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
