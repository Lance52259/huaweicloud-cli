# CreateScenes2

新增场景(scenes)应用分析能力插件。
> 当前接口不对外开放，用作已孵化的场景分析能力新增，使用人员是内部运维或专业服务人员。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/scenes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scenes.[N].applications.[N].algorithm_requests.[N].api
    required    string    body    GES支持的actionid,取值[execute-cypher-query,execute-gremlin-query,execute-algorithm...]。
  --scenes.[N].applications.[N].algorithm_requests.[N].command
    required    string    body    与api对应的具体执行command。
  --scenes.[N].applications.[N].description
    required    string    body    应用算法描述。
  --scenes.[N].applications.[N].name
    required    string    body    application应用算法的名称。
  --scenes.[N].applications.[N].params.[N].default_value
    required    string    body    取值范围为空，或参数默认值，当为空是表示客户使用时必须传入此参数。
  --scenes.[N].applications.[N].params.[N].name
    required    string    body    参数名称。
  --scenes.[N].applications.[N].params.[N].type
    required    string    body    参数类型（当前仅支持string）。
  --scenes.[N].description
    required    string    body    场景描述。
  --scenes.[N].scene
    required    string    body    场景名称。
```

## 请求示例

1. 执行 `hcloud GES CreateScenes2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES CreateScenes2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "scenes": [
      {
        "applications": [
          {
            "algorithm_requests": [
              {
                "api": "value",
                "command": "value"
              }
            ],
            "description": "value",
            "name": "value",
            "params": [
              {
                "default_value": "value",
                "name": "value",
                "type": "value"
              }
            ]
          }
        ],
        "description": "value",
        "scene": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GES CreateScenes2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    新增场景(scenes)结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7016",
  "error_msg": "请求体或者请求头不合法。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
