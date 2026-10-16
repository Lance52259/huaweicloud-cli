# ListResDatasources

查询当前工作空间下的数据源列表。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id。
```

## 请求示例

```bash
hcloud RES ListResDatasources --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasources.[N].datasource_id
    string    数据源id。
  datasources.[N].datasource_name
    string    名称。
  datasources.[N].status
    string    状态。
  datasources.[N].structure
    string    结构。
  datasources.[N].workspace_id
    string    工作空间编号。
  datasources.[N].data_config.offline.user_url
    string    用户数据url。
  datasources.[N].data_config.offline.item_url
    string    物品数据url。
  datasources.[N].data_config.offline.behavior_url
    string    行为数据url。
  datasources.[N].data_config.nearline.item_topic.name
    string    名称。
  datasources.[N].data_config.nearline.item_topic.id
    string    id。
  datasources.[N].data_config.nearline.user_topic.name
    string    名称。
  datasources.[N].data_config.nearline.user_topic.id
    string    id。
  datasources.[N].data_config.nearline.behavior_topic.name
    string    名称。
  datasources.[N].data_config.nearline.behavior_topic.id
    string    id。
  datasources.[N].specs_config.offline
    string    离线计算规格。
  datasources.[N].specs_config.nearline
    string    实时计算规格。
  datasources.[N].specs_config.rank
    string    深度学习计算规格。
  datasources.[N].specs_config.online_tps
    integer    在线服务最大并发数。
  datasources.[N].created_at
    integer    创建时间。
  datasources.[N].update_at
    integer    更新时间。
  is_success
    boolean    是否成功。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasources": [
    {
      "created_at": 1588850804912,
      "data_config": {
        "offline": {
          "behavior_url": "\u003cOBS path for storing behavior data\u003e",
          "item_url": "\u003cOBS path for storing item data\u003e",
          "user_url": "\u003cOBS path for storing user data\u003e"
        }
      },
      "datasource_id": "51d48ed2da324cefa1c8336136b36557",
      "datasource_name": "test",
      "specs_config": {
        "offline": "4CU"
      },
      "status": "Draft",
      "update_at": 1588850804912,
      "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
    },
    {
      "created_at": 1587953962684,
      "data_config": {
        "offline": {
          "behavior_url": "\u003cOBS path for storing behavior data\u003e",
          "item_url": "\u003cOBS path for storing item data\u003e",
          "user_url": "\u003cOBS path for storing user data\u003e"
        }
      },
      "datasource_id": "aa6d657026de42a2927a50400ae69a4b",
      "datasource_name": "test-cyz",
      "specs_config": {
        "offline": "4CU"
      },
      "status": "Succeed",
      "structure": "{\"user_attrs\":[{\"name\":\"age\",\"data_type\":\"long\"},{\"name\":\"extend_float\",\"data_type\":\"float\"},{\"name\":\"extend_long\",\"data_type\":\"long\"},{\"name\":\"extend_strArray\",\"data_type\":\"strArray\"},{\"name\":\"extend_string\",\"data_type\":\"string\"},{\"name\":\"gender\",\"data_type\":\"string\"},{\"name\":\"location\",\"data_type\":\"location\"},{\"name\":\"tags\",\"data_type\":\"strArray\"},{\"name\":\"userId\",\"data_type\":\"string\"}],\"item_attrs\":[{\"name\":\"author\",\"data_type\":\"strArray\"},{\"name\":\"category\",\"data_type\":\"string\"},{\"name\":\"expireTime\",\"data_type\":\"long\"},{\"name\":\"extend_float\",\"data_type\":\"float\"},{\"name\":\"extend_long\",\"data_type\":\"long\"},{\"name\":\"extend_strArray\",\"data_type\":\"strArray\"},{\"name\":\"extend_string\",\"data_type\":\"string\"},{\"name\":\"itemId\",\"data_type\":\"string\"},{\"name\":\"itemType\",\"data_type\":\"string\"},{\"name\":\"location\",\"data_type\":\"location\"},{\"name\":\"publishTime\",\"data_type\":\"long\"},{\"name\":\"score\",\"data_type\":\"long\"},{\"name\":\"status\",\"data_type\":\"long\"},{\"name\":\"tags\",\"data_type\":\"strArray\"}],\"behaviors\":{\"positive_behaviors\":[{\"behavior_type\":\"click\",\"weight\":0.3},{\"behavior_type\":\"like\",\"weight\":0.8}],\"negative_behaviors\":[{\"behavior_type\":\"view\",\"weight\":0.1},{\"behavior_type\":\"dislike\",\"weight\":0.8}]}}",
      "update_at": 1587953962684,
      "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
    }
  ],
  "is_success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
