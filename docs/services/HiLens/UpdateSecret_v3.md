# UpdateSecret

更新密钥

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/secrets/{{secret_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_id
    required    string    path    密钥ID，从专业版HiLens控制台密钥管理[获取密钥列表](getSecretsListUsingGET.xml)获取
  --secret.name
    required    string    body    密钥名称，以小写英文字母开头，4-64位，可以使用小写英文、数字、中划线（-），不能以中划线结尾。
  --secret.secrets.[N].key
    required    string    body    密钥key，最大长度63个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.secrets.[N].value
    required    string    body    密钥value，每个值最大长度10000个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.tags.[N].key
    required    string    body    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.tags.[N].value
    required    string    body    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.description
    optional    string    body    密钥描述,最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \。
  --workspace_id
    optional    string    body    工作空间ID。默认为default。
```

## 请求示例

1. 执行 `hcloud HiLens UpdateSecret/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UpdateSecret/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "secret": {
      "description": "value",
      "name": "value",
      "secrets": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

```bash
hcloud HiLens UpdateSecret/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间ID
  secret.id
    string    密钥ID
  secret.name
    string    密钥名称
  secret.description
    string    密钥描述
  secret.project_id
    string    项目ID
  secret.created_at
    string    密钥创建时间
  secret.updated_at
    string    密钥更新时间
  secret.secrets.[N].key
    string    密钥key，最大长度63个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.secrets.[N].value
    string    密钥value，每个值最大长度10000个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.tags.[N].key
    string    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.tags.[N].value
    string    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "description": "string",
  "id": "string",
  "name": "string",
  "project_id": "string",
  "secrets": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "updated_at": "string",
  "workspace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
