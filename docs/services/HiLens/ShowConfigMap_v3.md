# ShowConfigMap

根据配置项id查询某个配置项详情

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/configmaps/{{config_map_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_map_id
    required    string    path    配置项ID，从专业版HiLens控制台配置项管理[获取配置项列表](listConfigMapUsingGET.xml)获取
```

## 请求示例

```bash
hcloud HiLens ShowConfigMap/v3 --cli-profile=profileName --project_id=value --config_map_id=value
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
