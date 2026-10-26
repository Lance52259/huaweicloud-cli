# DeleteComponent

该接口用于删除组件。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`DELETE /v1/components/{{component_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --component_id
    required    string    path    组件id
```

## 请求示例

```bash
hcloud AOM DeleteComponent/v3 --cli-profile=profileName --component_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
