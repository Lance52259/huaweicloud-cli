# ListConfigMaps

获取配置项详情，以列表形式返回。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/configmaps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~1000，默认值为1000。
  --name
    optional    string    query    配置项名称，模糊匹配。
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0。
  --provider
    optional    string    query    服务提供者：ief或hilens，默认为hilens。
  --sort
    optional    string    query    排序方式，可根据名称、创建时间、更新时间排序枚举值：name，created_at，updated_at。sort默认升序，如sort=name，降序：sort=name%3Adesc。不填默认为sort=created_at%3Adesc。
  --tag_key
    optional    string    query    格式为{tag_key}={tag_value}，支持多对tag或查询。
  --workspace_id
    optional    string    query    工作空间ID，默认为注册账号/子账号的default工作空间，可通过专业版HiLens控制台展开工作空间列表获取到工作空间ID
```

## 请求示例

1. 执行 `hcloud HiLens ListConfigMaps/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ListConfigMaps/v3 --skeleton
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
    "tag_key": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud HiLens ListConfigMaps/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    配置项数量
  configmaps.[N].configs.[N].key
    string    配置项key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmaps.[N].configs.[N].value
    string    配置项value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmaps.[N].created_at
    string    创建时间
  configmaps.[N].description
    string    描述
  configmaps.[N].id
    string    配置项ID
  configmaps.[N].name
    string    名称
  configmaps.[N].project_id
    string    项目ID
  configmaps.[N].tags.[N].key
    string    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmaps.[N].tags.[N].value
    string    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmaps.[N].type
    string    类型
  configmaps.[N].updated_at
    string    更新时间
  configmaps.[N].workspace_id
    string    工作空间ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configmaps": [
    {
      "configs": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "created_at": "string",
      "description": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "string",
      "updated_at": "string",
      "workspace_id": "string"
    }
  ],
  "count": "integer"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
