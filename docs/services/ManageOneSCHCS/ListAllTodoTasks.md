# ListAllTodoTasks

管理员查询全部待办列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/todo/v1.0/all-todos`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，取值1~50，默认值：10。
  --object_type
    optional    string    query    待办对象类型，order即订单，workorder即工单。
  --scope_key
    optional    string    query    分域范围key，all即全部可见范围、domain即租户范围、user即用户范围，默认值all。
  --scope_value
    optional    string    query    分域范围value，参数最大长度36。 scope_key为all时scope_value传固定值all，scope_key为domain时scope_value传对应租户domain_id，scope_key为user时scope_value传对应用户user_id，默认值all。
  --search_key
    optional    string    query    模糊匹配字段，name即待办名称，creator_name即待办申请人名称，object_id即待办对象编号。
  --search_words
    optional    string    query    模糊匹配内容，参数最大长度128，和search_key组合使用，传入需要匹配的内容。
  --service_type
    optional    string    query    任务类型，包含申请资源、事件工单等，参数最大长度64。
  --sort_dir
    optional    string    query    排序方向，asc即升序，desc即降序。
  --sort_key
    optional    string    query    排序字段，create_time即申请时间，task_create_time即到达时间，update_time即处理时间，stay_time即停留时长。
  --start
    optional    string    query    分页查询，起始值，0~999999999，默认值：0。
  --status
    optional    string    query    任务状态，handling即待处理，completed即已处理。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAllTodoTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAllTodoTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": "value",
    "object_type": "value",
    "scope_key": "value",
    "scope_value": "value",
    "search_key": "value",
    "search_words": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAllTodoTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "todos": [
    {
      "create_time": "1728873327111",
      "creator_name": "bss_admin",
      "detail_uri": "/moserviceaccesswebsite/#/userCenter/manager/approvalDetail?orderId=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026objectId=20241014023523589937422\u0026operateType=modify\u0026status=approving\u0026currentStepId=1\u0026userStatus=approving\u0026objectType=order\u0026task_id=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026has_parameter=0\u0026serviceType=VDC",
      "handle_parameter": "b6e088bd-b4a9-4c7e-b108-4b4410ba4d98",
      "handle_type": "SimpleApproval",
      "handle_unique_key": null,
      "handle_uri": "/moserviceaccesswebsite/#/userCenter/manager/approvalDetail?orderId=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026objectId=20241014023523589937422\u0026operateType=modify\u0026status=approving\u0026currentStepId=1\u0026userStatus=approving\u0026objectType=order\u0026task_id=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026has_parameter=0\u0026serviceType=VDC",
      "handler_id": "c0ced4d972dc48e09143e68d119c5b71",
      "handler_name": "approval_admin",
      "id": "ce86bca1-2891-4785-89d1-da525735fb03",
      "name": "VDC Quota_L1",
      "name_en": "VDC Quotas_L1",
      "object_id": "20241014023523589937422",
      "object_type": "order",
      "organization_id": "3579b96854474651b171aac69e88e9b3",
      "service_type": "modify",
      "service_type_name": "modifyResource（order）",
      "source_system": "sc",
      "status": "handling",
      "task_create_time": "1728873327379",
      "task_id": "1",
      "task_stay_time": "3715453206",
      "update_time": null
    }
  ],
  "total": 27
}
```

## 常见错误码

该云服务暂无内置错误码数据。
