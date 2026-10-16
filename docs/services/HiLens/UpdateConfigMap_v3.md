# UpdateConfigMap

根据配置项id更新配置项信息

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/configmaps/{{config_map_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_map_id
    required    string    path    配置项ID，从专业版HiLens控制台配置项管理[获取配置项列表](listConfigMapUsingGET.xml)获取
  --configmap.configs.[N].key
    required    string    body    配置项key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --configmap.configs.[N].value
    required    string    body    配置项value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --configmap.name
    required    string    body    名称
  --configmap.tags.[N].key
    required    string    body    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --configmap.tags.[N].value
    required    string    body    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --configmap.created_at
    optional    string    body    创建时间
  --configmap.description
    optional    string    body    描述
  --configmap.id
    optional    string    body    配置项ID
  --configmap.project_id
    optional    string    body    项目ID
  --configmap.type
    optional    string    body    类型
  --configmap.updated_at
    optional    string    body    更新时间
  --configmap.workspace_id
    optional    string    body    工作空间ID
  --workspace_id
    optional    string    body    工作空间ID，默认为注册账号/子账号的default工作空间，可通过专业版HiLens控制台展开工作空间列表获取到工作空间ID
```

## 请求示例

1. 执行 `hcloud HiLens UpdateConfigMap/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UpdateConfigMap/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configmap": {
      "configs": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "created_at": "value",
      "description": "value",
      "id": "value",
      "name": "value",
      "project_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value",
      "updated_at": "value",
      "workspace_id": "value"
    },
    "workspace_id": "value"
  },
  "path": {
    "config_map_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud HiLens UpdateConfigMap/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configmap.configs.[N].key
    string    配置项key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmap.configs.[N].value
    string    配置项value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmap.created_at
    string    创建时间
  configmap.description
    string    描述
  configmap.id
    string    配置项ID
  configmap.name
    string    名称
  configmap.project_id
    string    项目ID
  configmap.tags.[N].key
    string    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmap.tags.[N].value
    string    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  configmap.type
    string    类型
  configmap.updated_at
    string    更新时间
  configmap.workspace_id
    string    工作空间ID
  workspace_id
    string    工作空间ID，默认为注册账号/子账号的default工作空间，可通过专业版HiLens控制台展开工作空间列表获取到工作空间ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configmap": {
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
  },
  "workspace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
