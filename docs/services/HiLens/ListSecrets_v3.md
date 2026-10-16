# ListSecrets

专业版HiLens控制台密钥管理，根据用户请求条件筛选，查询用户创建的 密钥信息，以列表形式返回。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/secrets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --name
    optional    string    query    设备名称，模糊匹配，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --provider
    optional    string    query    服务提供者：ief或hilens。不传会查询全部服务类型的设备列表
  --sort
    optional    string    query    排序方式，可根据名称、创建时间、更新时间排序枚举值：name，created_at，updated_at。sort默认升序，如sort=name，降序：sort=name%3Adesc。不填默认为sort=created_at%3Adesc。
  --tags
    optional    string    query    标签的key和value通过点连接，多个标签通过逗号连接，如：tags=key1.value1,key2.value2
  --workspace_id
    optional    string    query    工作空间ID，默认为注册账号子账号的default工作空间，可通过专业版HiLens控制台展开工作空间列表获取到工作空间ID
```

## 请求示例

1. 执行 `hcloud HiLens ListSecrets/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ListSecrets/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider": "value",
    "sort": "value",
    "tags": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud HiLens ListSecrets/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  secrets.[N].id
    string    密钥ID
  secrets.[N].name
    string    密钥名称
  secrets.[N].description
    string    密钥描述
  secrets.[N].workspace_id
    string    工作空间ID
  secrets.[N].project_id
    string    项目ID
  secrets.[N].created_at
    string    密钥创建时间
  secrets.[N].updated_at
    string    密钥更新时间
  secrets.[N].secrets.[N].key
    string    密钥key，最大长度63个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secrets.[N].secrets.[N].value
    string    密钥value，每个值最大长度10000个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secrets.[N].tags.[N].key
    string    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secrets.[N].tags.[N].value
    string    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": "string",
  "data": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
