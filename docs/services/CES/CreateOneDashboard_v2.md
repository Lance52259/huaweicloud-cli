# CreateOneDashboard

创建/复制监控看板

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/dashboards`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dashboard_id
    optional    string    body    **参数解释**：
    监控看板id
    **约束限制**
    不涉及
    **取值范围**
    以db开头，包含22个字母和数字，长度为24个字符
    **默认取值**
    不涉及
  --dashboard_name
    optional    string    body    **参数解释**：
    自定义监控看板名称
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符，只允许中文、英文、数字0-9、_和-
    **默认取值**
    不涉及
  --enterprise_id
    optional    string    body    **参数解释**
    企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    只能包含小写字母、数字、“-”、“_”，可以自定义企业项目ID，长度为36个字符。也可以为0（代表默认企业项目ID）。
    **默认取值**
    不涉及
  --row_widget_num
    optional    integer    body    **参数解释**：
    监控视图展示模式
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - 0:表示自定义坐标
    - 1:代表每行1个监控视图
    - 2:代表每行2个监控视图
    - 3:代表每行3个监控视图
    - 4:代表每行4个监控视图
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud CES CreateOneDashboard/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateOneDashboard/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dashboard_id": "value",
    "dashboard_name": "value",
    "enterprise_id": "value",
    "row_widget_num": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES CreateOneDashboard/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  dashboard_id
    string    **参数解释**：
    监控看板id
    **取值范围**
    以db开头，包含22个字母和数字，长度为24个字符
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "dashboard_id": "dbxxxxxxxxxxxxxxxxxxxxxx"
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
