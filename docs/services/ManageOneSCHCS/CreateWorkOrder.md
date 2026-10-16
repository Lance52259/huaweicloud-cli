# CreateWorkOrder

创建流程实例

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/workorder/v3.0/workorders`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    body    服务ID，全局唯一
  --order_title
    required    string    body    流程实例标题
  --process_id
    required    string    body    流程标识符
  --type
    required    string    body    当前请求类型，此处统一为service
  --app_id
    optional    string    body    应用ID
  --description
    optional    string    body    描述
  --is_default
    optional    integer    body    是否预置：1-预置；0-非预置
  --order_title_en
    optional    string    body    流程实例英文标题
  --order_variables.[N].is_modify
    optional    boolean    body    是否变更
  --order_variables.[N].key
    optional    string    body    变量名称
  --order_variables.[N].value
    optional    string    body    变量值
  --organization_id
    optional    string    body    组织ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateWorkOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateWorkOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_id": "value",
    "description": "value",
    "id": "value",
    "is_default": 1,
    "order_title": "value",
    "order_title_en": "value",
    "order_variables": [
      {
        "is_modify": true,
        "key": "value",
        "value": "value"
      }
    ],
    "organization_id": "value",
    "process_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateWorkOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "20240708171035133224",
  "process_instance_id": "cae977bf-5a02-4601-89c3-646e5eb732cb"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
