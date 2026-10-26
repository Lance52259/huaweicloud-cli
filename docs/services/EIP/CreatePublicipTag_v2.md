# CreatePublicipTag

给指定弹性IP资源实例增加标签信息。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/publicips/{{publicip_id}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicip_id
    required    string    path    资源ID
  --tag.key
    required    string    body    标签名称。不能为空。长度不超过36个字符。由英文字母、数字、下划线、中划线、中文字符组成。同一资源的key值不能重复。
  --tag.value
    required    string    body    值列表。长度不超过43个字符。由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

```bash
hcloud EIP CreatePublicipTag/v2 --cli-profile=profileName --project_id=value --publicip_id=value --tag.key=value --tag.value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
