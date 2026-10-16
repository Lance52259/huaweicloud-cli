# ListScenes2

查询scenes场景下的应用分析能力详情，可以获得对应场景下的application、参数和功能介绍详情。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/scenes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_name
    optional    string    query    应用程序名字。
    当有且只有scene_name、application_name有值时，返回与application_name对应的application详情。
    当scene_name、application_name、graph_id均无值时,返回所有SceneApplication。
  --graph_id
    optional    string    query    图ID。
    当有且只有graph_id有值时，返回对应图id下所订阅的application详情。
    当scene_name、application_name、graph_id均无值时,返回所有SceneApplication。
  --scene_name
    optional    string    query    场景名称。
    当有且只有scene_name有值时，返回对应scene_name下的所有application详情。
    当有且只有scene_name、application_name有值时，返回与application_name对应的application详情。
    当scene_name、application_name、graph_id均无值时,返回所有SceneApplication
```

## 请求示例

```bash
hcloud GES ListScenes2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].scene
    string    场景名。
  results.[N].name
    string    application名称。
  results.[N].params.[N].name
    string    参数名称。
  results.[N].params.[N].type
    string    参数类型。取值范围["string","int"]，目前仅支持"string"
  results.[N].params.[N].default_value
    string    取值范围为空，或参数默认值，当为空是表示客户使用时必须传入此参数
  results.[N].description
    string    场景下应用的描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "description": "采用好友感兴趣的电影进行推荐。图谱约束: (user)-[friends]-\u003e(user), (user)-[rates]-\u003e(movie)",
      "name": "movie_recommendation",
      "params": [
        {
          "default_value": "",
          "name": "user",
          "type": "string"
        }
      ],
      "scene": "MovieSocialNetwork_V2"
    },
    {
      "description": "推荐可能感兴趣的人（同时考虑潜在人之间的关系和电影爱好）。图谱约束: (user)-[friends]-\u003e(user)，(user)-[rates]-\u003e(movie)",
      "name": "friend_recommendation",
      "params": [
        {
          "default_value": "",
          "name": "user",
          "type": "string"
        }
      ],
      "scene": "MovieSocialNetwork_V2"
    }
  ]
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
