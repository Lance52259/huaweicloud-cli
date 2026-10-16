# CreateSecret

创建密钥

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/secrets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --secret.name
    required    string    body    密钥名称，以小写英文字母开头，4-64位，可以使用小写英文、数字、中划线（-），不能以中划线结尾
  --secret.secrets.{*}
    required    string    body    secrets是一个字典，由多个键值对组成，json化后最大总长度为1048576，key和value均为字符串。键值对中key由大小写字母或中划线开头，由数字、大小写字母、点号（.）、中划线（-）、下划线（_）组成，最小长度为1，最大长度63个字符， 键值对中的value必须为base64字符。
    注：secrets字典的长度即字典转为标准的字符串后的长度，例如字典{"a": "b"}转为标准字符串后为'{"a": "b"}'，长度为10
  --secret.description
    optional    string    body    密钥描述,最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --secret.type
    optional    string    body    密钥类型，目前只支持“Opaque”类型
```

## 请求示例

1. 执行 `hcloud IEF CreateSecret --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateSecret --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "secret": {
      "description": "value",
      "name": "value",
      "secrets": {
        "{*}": "value"
      },
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  secret.id
    string    密钥ID
  secret.name
    string    密钥名称，以小写英文字母开头，4-64位，可以使用小写英文、数字、中划线（-），不能以中划线结尾
  secret.description
    string    密钥描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  secret.secrets.{*}
    string    secrets是一个字典，由多个键值对组成，json化后最大总长度为1048576，key和value均为字符串。键值对中key由大小写字母或中划线开头，由数字、大小写字母、点号（.）、中划线（-）、下划线（_）组成，最小长度为1，最大长度63个字符， 键值对中的value必须为base64字符。
    注：secrets字典的长度即字典转为标准的字符串后的长度，例如字典{"a": "b"}转为标准字符串后为'{"a": "b"}'，长度为10
  secret.project_id
    string    项目ID
  secret.created_at
    string    创建时间
  secret.updated_at
    string    更新时间
  secret.type
    string    密钥类型，目前只支持“Opaque”类型
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "secret": {
    "created_at": "2018-07-16T13:41:25.347335",
    "description": "this is a test secret",
    "id": "12ns9eb6cc0d49a0941df2f31283mds8 ",
    "name": "test-secret",
    "project_id": "d16e6eb6cc0d49a0941df2f31285757a",
    "secrets": {
      "key1": "val-1",
      "key2": "val-2"
    },
    "type": "Opaque",
    "updated_at": "2018-07-18T13:41:25.347335"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
