# BatchCreateServiceOpens

一键开通依赖服务接口用于一键开通AOM、CCE、CES、SWR-EE等依赖服务。该接口适用于以下场景：当用户首次使用ModelArts服务或需要批量开通相关依赖服务时，可通过此接口一键完成多个依赖服务的开通操作。使用该接口的前提条件是用户已登录系统、具有相应操作权限且账号余额充足。执行一键开通后，系统将自动为用户开通指定的依赖服务，服务开通后即可正常使用。若用户无权限操作、账号余额不足或服务开通失败，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/services/batch-open`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_list.[N].service_name
    optional    string    body    **参数解释**：服务编码。
    **约束限制**：不涉及。
    **取值范围**：长度限制64个字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts BatchCreateServiceOpens --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_list.[N].service_name
    string    **参数解释**：服务编码。
    **取值范围**：长度限制64个字符。
  service_list.[N].status
    boolean    **参数解释**：服务开通状态。
    **取值范围**：不涉及。
    - true：已开通。
    - false：未开通。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_list": [
    {
      "service_name": "aom",
      "status": true
    },
    {
      "service_name": "cce",
      "status": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
