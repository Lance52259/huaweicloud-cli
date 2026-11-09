# ListServiceStatuses

查询依赖服务开通状态接口用于查询AOM、CCE、CES、SWR-EE等依赖服务的开通状态。该接口适用于以下场景：当用户需要确认ModelArts相关依赖服务是否已开通时，可通过此接口批量查询各依赖服务的当前状态。使用该接口的前提条件是用户已登录系统且具有相应的查询权限。查询结果将返回各依赖服务的开通状态（已开通或未开通），若用户无权限查询或服务异常，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_codes
    required    string    query    **参数解释**：服务编码列表，逗号分隔，如aom,cce,ces,swr-ee。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListServiceStatuses --cli-profile=profileName --project_id=value --service_codes=value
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
