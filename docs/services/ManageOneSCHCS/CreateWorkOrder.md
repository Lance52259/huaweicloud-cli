# CreateWorkOrder

创建流程实例

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/workorder/v3.0/workorders`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateWorkOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateWorkOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateWorkOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
