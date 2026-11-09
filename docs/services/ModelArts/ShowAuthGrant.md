# ShowAuthGrant

查询委托授权状态接口用于查询ModelArts服务的委托授权是否已开通。该接口适用于以下场景：当用户需要确认是否已开通ModelArts委托授权以进行后续操作（如模型训练、部署等）时，可通过此接口查询当前授权状态。使用该接口的前提条件是用户已登录系统且具有相应的查询权限。查询结果将返回委托授权的当前状态（已开通或未开通），若用户无权限查询或服务异常，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/auth/grant`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowAuthGrant --cli-profile=profileName --project_id=value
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
