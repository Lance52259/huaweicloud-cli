# ListApplys

查询符合条件的申请列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/apply/v1.0/apply`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值, 取值1~50，默认值：10。
  --name
    optional    string    query    申请名称，参数最大长度128。（已弃用，推荐使用search_key+search_words组合参数实现）
  --object_type
    optional    string    query    申请对象类型，order即订单，workorder即工单。
  --search_key
    optional    string    query    模糊匹配字段，name即待办名称，object_id即待办对象编号。
  --search_words
    optional    string    query    模糊匹配内容，参数最大长度128，和search_key组合使用，传入需要匹配的内容。
  --service_type
    optional    string    query    申请类型，包含申请资源、事件工单等，参数最大长度64。
  --sort_dir
    optional    string    query    排序方向，asc即升序，desc即降序。
  --sort_key
    optional    string    query    排序字段，create_time即申请时间。
  --source_system
    optional    string    query    来源系统，参数最大长度10。
  --start
    optional    string    query    分页查询，起始值，0~999999999，默认值：0。
  --status
    optional    string    query    申请任务状态，参数最大长度50。可传入多个由英文逗号分隔的值，状态列表：approving即审批中，handling即处理中，completed即已完成，closed即已关闭，canceled即已撤销，draft即草稿。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "object_type": "value",
    "search_key": "value",
    "search_words": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "source_system": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applys": [
    {
      "cancel_req_body": "",
      "cancel_uri": "/rest/cancel",
      "create_time": "1732584602660",
      "creator_id": "a236bac9c36c403f96a8158b0fcf3665",
      "creator_name": "bss_admin",
      "detail_uri": "/mobasicframework",
      "finish_time": "1732584719748",
      "handler_name": "",
      "id": "9dc4421c-f11d-4f2c-9b92-354e0ba12c01",
      "last_remind_time": null,
      "name": "Account usage",
      "name_en": "Account usage",
      "object_id": "202411260930000868265",
      "object_type": "workorder",
      "organization_id": "e5ea561edc6646e087bed9e2fc1db9d6",
      "remind_flag": 1,
      "service_type": "31bd6653-43b2-45ba-a16c-e1eda86e9335",
      "service_type_name": "Account Management Ticket(Work Order)",
      "source_system": "sc",
      "status": "completed"
    }
  ],
  "total": 394
}
```

## 常见错误码

该云服务暂无内置错误码数据。
