# ShowComponentByName

该接口用于查询组件详情。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`GET /v1/components/application/{{application_id}}/name/{{component_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    required    string    path    应用id
  --component_name
    required    string    path    组件名称
```

## 请求示例

```bash
hcloud AOM ShowComponentByName/v3 --cli-profile=profileName --application_id=value --component_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    组件名称
  id
    string    组件id
  aom_id
    string    aomId
  app_id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aom_id": null,
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "id": "28c600be47374b9697404b0f58263d1c",
  "name": "component1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
