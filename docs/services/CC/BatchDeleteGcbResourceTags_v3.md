# BatchDeleteGcbResourceTags

批量删除账户全域互联带宽资源标签

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcb/{{resource_id}}/tags/delete`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源唯一标识符。
  --tags.[N].key
    required    string    body    键
  --tags.[N].value
    required    string    body    值
```

## 请求示例

```bash
hcloud CC BatchDeleteGcbResourceTags/v3 --cli-profile=profileName --resource_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
