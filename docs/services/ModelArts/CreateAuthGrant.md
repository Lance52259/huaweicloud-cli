# CreateAuthGrant

一键授权或重置授权接口用于一键创建ModelArts委托授权或重置已有委托。该接口适用于以下场景：当用户首次使用ModelArts服务需要开通委托授权时，或当现有委托授权出现异常、过期需要重新配置时，可通过此接口一键完成授权操作。使用该接口的前提条件是用户已登录系统且具有相应的操作权限。执行一键授权后，系统将自动创建委托授权关系；执行重置操作后，原有委托将被替换为新的授权。若用户无权限操作或服务异常，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/auth/grant`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_reset
    optional    boolean    body    **参数解释**：是否重置授权。
    **约束限制**：不涉及。
    **取值范围**：
    - true：重置已有委托（先删除再创建）。
    - false：普通授权。
    **默认取值**：false。
```

## 请求示例

```bash
hcloud ModelArts CreateAuthGrant --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    **参数解释**：服务名称。
    **取值范围**：不涉及。
  status
    boolean    **参数解释**：授权状态，true表示已授权，false表示未授权。
    **取值范围**：
    - true：已授权。
    - false：未授权。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_name": "ModelArts",
  "status": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
