# ListFeatures

查询当前用户指定特性的开关及配额接口用于获取指定特性在当前用户下的开关状态及配额信息。该接口适用于以下场景：当用户需要了解特定特性是否已开启、查看配额限制或监控已使用的资源情况时，可通过此接口查询相关信息。使用该接口的前提条件是用户已登录且具有查询权限，同时指定的特性必须存在。调用该接口后，系统将返回该特性是否已开启、配额总量及已使用的资源情况等详细信息。若用户无权限查询、特性不存在或系统出现异常，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/authoring/features/{{feature}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --feature
    required    string    path    **参数解释**：特性名称。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：用户显式创建的Notebook实例。
    
    **默认取值**：NOTEBOOK。
```

## 请求示例

```bash
hcloud ModelArts ListFeatures --cli-profile=profileName --project_id=value --feature=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    integer    **参数解释**：实例创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  enabled
    boolean    **参数解释**：特性开关。
    **取值范围**：布尔类型：
    - true：开启。
    - false：未开启。
  id
    string    **参数解释**：特性ID。
    **取值范围**：不涉及。
  name
    string    **参数解释**：特性名称。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：用户显式创建的Notebook实例。
  quota
    integer    **参数解释**：特性配额。
    **取值范围**：不涉及。
  used
    integer    **参数解释**：特性已使用额度。
    **取值范围**：不涉及。
  update_at
    integer    **参数解释**：实例最后更新的时间，UTC毫秒。
    **取值范围**：不涉及。
  user_id
    string    **参数解释**：用户ID。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1597119549430,
  "enabled": true,
  "id": "432hkjk3424kh432nb432km543m423m32",
  "name": "NOTEBOOK",
  "quota": 1000,
  "update_at": 1735818559236,
  "used": 300,
  "user_id": "43278947598432457983257243532"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
