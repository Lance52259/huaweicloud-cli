# ShowUserPrivileges

查询用户在项目下的权限

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v3/user/{{project_id}}/privileges`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowUserPrivileges --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**: 
    请求成功、失败状态。
    **取值范围**:
    success: 请求成功。
    error: 请求失败。
  traceId
    string    **参数解释**: 
    请求id，当前请求唯一标识。
    **取值范围**:
    数字及中划线(-)组成的字符串。
  result.operations
    string    **参数解释**: 
    操作列表。
    **取值范围**:
    英文字符串，使用英文逗号分隔。
  result.operationsIndex.[N]
    array<integer>    **参数解释**: 
    操作序列号。
    **取值范围**:
    数字。
  result.role_id
    string    **参数解释**: 
    角色id。
    **取值范围**:
    32位英文、数字随机字符串。
  result.role_name
    string    **参数解释**: 
    角色英文名称。
    **取值范围**:
      Project manager，Product manager，Test manager，Operation manager，System engineer，Committer，Developer，Testter，Participant，Viever及自定义角色。
  result.role_chinese_name
    string    **参数解释**: 
    角色中文名称。
    **取值范围**:
    项目经理，产品经理，测试经理，运维经理，系统工程师，Committer，开发人员，测试人员，参与者，浏览者及自定义角色。
  result.project_id
    string    项目id。
    **取值范围**:
    32位英文、数字随机字符串。
  result.area_service_id
    string    **参数解释**: 
    服务。
    **取值范围**:
    32位英文、数字随机字符串。
  result.granted_object_path
    string    **参数解释**: 
    授权对象路径。
    **取值范围**:
    英文、数字、斜线（/）、星号（*）字符串
  result.granted_object_type_id
    string    **参数解释**: 
    授权对象类型id。
    **取值范围**:
    32位英文、数字随机字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "area_service_id": "string",
    "granted_object_path": "string",
    "granted_object_type_id": "string",
    "operations": "string",
    "operationsIndex": [
      0
    ],
    "project_id": "string",
    "role_chinese_name": "string",
    "role_id": "string",
    "role_name": "string"
  },
  "status": "string",
  "traceId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
