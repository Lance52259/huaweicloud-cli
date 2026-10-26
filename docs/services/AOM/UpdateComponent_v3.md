# UpdateComponent

该接口用于修改组件。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`PUT /v1/components/{{component_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --component_id
    required    string    path    组件id
  --name
    required    string    body    组件名称
  --description
    optional    string    body    组件描述
```

## 请求示例

```bash
hcloud AOM UpdateComponent/v3 --cli-profile=profileName --component_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
