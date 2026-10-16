# ListDashboardInfos

查询监控看板列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/dashboards`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dashboard_id
    optional    string    query    **参数解释**：
    监控看板id。
    **约束限制**：
    不涉及。
    **取值范围**：
    以db开头，包含22个字母和数字，长度为24个字符
    **默认取值**：
    不涉及。
  --dashboard_name
    optional    string    query    **参数解释**：
    监控看板名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,128]个字符，只允许中文、英文、数字0-9、_和-         
    **默认取值**：
    不涉及。
  --dashboard_type
    optional    string    query    **参数解释**：
    监控看板类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - monitor_dashboard:表示监控大盘
    - other:表示自定义看板
    **默认取值**：
    不涉及。
  --enterprise_id
    optional    string    query    **参数解释**：
    企业项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含小写字母、数字、“-”、“_”，可以自定义企业项目ID，长度为36个字符。也可以为0（代表默认企业项目ID），all_granted_eps（代表所有企业项目ID）。          
    **默认取值**：
    不涉及。
  --is_favorite
    optional    boolean    query    **参数解释**：
    指定企业项目下监控看板是否收藏。
    **约束限制**：
    填此参数时，enterprise_id必填。
    **取值范围**：
    - true:收藏
    - false:未收藏         
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListDashboardInfos/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListDashboardInfos/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dashboard_id": "value",
    "dashboard_name": "value",
    "dashboard_type": "value",
    "enterprise_id": "value",
    "is_favorite": true
  }
}
```

```bash
hcloud CES ListDashboardInfos/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dashboards.[N]
    array<string>    **参数解释**：
    监控看板列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dashboards": [
    {
      "create_time": 1111111111111,
      "creator_name": "creator_name",
      "dashboard_id": "dbxxxxxxxxxxxxxxxxxxxxxx",
      "dashboard_name": "dashboard_name",
      "enterprise_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "is_favorite": false,
      "row_widget_num": 3,
      "widget_num": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
