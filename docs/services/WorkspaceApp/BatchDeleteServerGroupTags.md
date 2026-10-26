# BatchDeleteServerGroupTags

此接口为幂等接口：
同时对多个服务器组批量删除标签，最大支持100个服务器组，每个服务器组最大20个标签。
删除时，如果删除的标签不存在，默认处理成功，删除时不对标签字符集范围做校验。
删除时tags结构体不能缺失，key不能为空，或者空字符串。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/server-group/tags/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --items.[N].server_group_id
    optional    string    body    服务器组唯一标识。
  --items.[N].tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
    2. 两头不能有空白字符
  --items.[N].tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
```

## 请求示例

```bash
hcloud WorkspaceApp BatchDeleteServerGroupTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
