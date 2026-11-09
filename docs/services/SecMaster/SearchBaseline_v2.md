# SearchBaseline

搜索基线检查结果列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，参考值：zh-cn、en-us
    **约束限制：**
    不涉及
    **取值范围：**
    zh-cn：中文环境
    en-us：英文环境
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --from_date
    optional    string    body    起始时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --limit
    optional    integer    body    分页大小
  --offset
    optional    integer    body    偏移量，表示查询该偏移量后面的记录
  --order
    optional    string    body    降序或升序, DESC|ASC
  --sort_by
    optional    string    body    排序关键字
  --to_date
    optional    string    body    截止时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster SearchBaseline/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster SearchBaseline/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2024-01-03T19:28:52.023+08:00",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "last_observed_time",
    "to_date": "2024-01-03T19:28:52.023+08:00"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster SearchBaseline/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  total
    integer    查询结果总数
  size
    integer    分页大小
  page
    integer    偏移量
  success
    boolean    是否成功
  data.[N]
    array<object>    查询结果列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2024-01-03T01:16:21.666+08:00",
      "data_object": {
        "arrive_time": "2024-01-03T11:28:03.993Z+0800",
        "baseline_type": {
          "baseline_type": "Compliance Check",
          "baseline_type_en": "Compliance Check",
          "baseline_type_zh": "Compliance Check",
          "category": "",
          "category_en": "",
          "category_zh": "",
          "id": "23f48a58cXXX162846076cd0"
        },
        "catalog_id": "9378d1e8-XXX-4aae-XXX-c41cf6829ede",
        "checkitem_id": "13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
        "compliance_package_id": "39488f96-XXX-4cc6-XXX-ad3c29b3a6c2",
        "create_time": "2024-01-02T17:16:21.666Z+0800",
        "data_source": {
          "company_name": "xxx",
          "domain_id": "ac7438b990efXXXb45e8bf4",
          "product_feature": "SA",
          "product_module": "Base-line",
          "product_name": "SecMaster",
          "project_id": "15645222e8XXX93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "dataclass_id": "f846c8e0-XXX-XXX-bcbf-f77190847f08",
        "domain_id": "ac7438b990eXXX1004eb45e8bf4",
        "domain_name": "ac7438b99XXX1004eb45e8bf4",
        "end_time": "2024-01-03T11:28:51.564Z+0800",
        "execitem_id": "ca2a1361-5738-479c-8c40-d078e775a23a",
        "execitem_version": 1,
        "first_observed_time": "2024-01-03T11:28:50.955Z+0800",
        "handle_status": "qualified",
        "id": "39c56d70a9c2492XXXd91934cb5cb_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
        "is_deleted": false,
        "last_observed_time": "2024-01-03T11:28:51.564Z+0800",
        "method": 1,
        "origin_id": "",
        "project_id": "15645222e874XXX93dab6341da6",
        "region_id": "xxx",
        "region_name": "xxx",
        "resource": {
          "domain_id": "ac7438b990eXXX04eb45e8bf4",
          "id": "39c56d70a9cXXX1934cb5cb",
          "name": "adfasd",
          "project_id": "15645222XXXc93dab6341da6",
          "provider": "xxx",
          "region_id": "xxx",
          "type": "agency"
        },
        "severity": "informational",
        "start_time": "2024-01-03T11:28:50.955Z+0800",
        "task_id": "10da8403-XXX-442d-XXX-fa2fdf42a3a1",
        "title": "项目服务中的委托权限配置检查",
        "trigger_flag": false,
        "update_time": "2024-01-03T11:28:51.887Z+0800",
        "workspace_id": "1350a050-XXX-45e2-XXX-9cbfef116de7"
      },
      "dataclass_ref": {
        "id": "f846c8e0-XXX-3767-XXX-f77190847f08"
      },
      "format_version": 0,
      "id": "39c56d7XXX278fXXX934cb5cb_13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
      "update_time": "2024-01-03T19:28:51.887+08:00",
      "version": 0
    },
    {
      "create_time": "2024-01-03T01:16:21.821+08:00",
      "data_object": {
        "arrive_time": "2024-01-03T11:28:03.993Z+0800",
        "baseline_type": {
          "baseline_type": "Compliance Check",
          "baseline_type_en": "Compliance Check",
          "baseline_type_zh": "Compliance Check",
          "category": "",
          "category_en": "",
          "category_zh": "",
          "id": "23f48a58c5b2fXXX162846076cd0"
        },
        "catalog_id": "9378d1e8-XXX-4aae-XXX-c41cf6829ede",
        "checkitem_id": "13fcc967-cb49-XXX-811a-9f72ce6ce8ac",
        "compliance_package_id": "39488f96-XXX-4cc6-XXX-ad3c29b3a6c2",
        "create_time": "2024-01-02T17:16:21.821Z+0800",
        "data_source": {
          "company_name": "xxx",
          "domain_id": "ac7438b990efXXX004eb45e8bf4",
          "product_feature": "SA",
          "product_module": "Base-line",
          "product_name": "SecMaster",
          "project_id": "15645222XXX5c93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "dataclass_id": "f846c8e0-XXX-3767-bcbf-f77190847f08",
        "domain_id": "ac7438b990eXXXb741004eb45e8bf4",
        "domain_name": "ac7438bXXX37b741004eb45e8bf4",
        "end_time": "2024-01-03T11:28:51.701Z+0800",
        "execitem_id": "ca2a1361-XXX-479c-XXX-d078e775a23a",
        "execitem_version": 1,
        "first_observed_time": "2024-01-03T11:28:51.565Z+0800",
        "handle_status": "qualified",
        "id": "f295575ab57XXX977d9be93ca9fe_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
        "is_deleted": false,
        "last_observed_time": "2024-01-03T11:28:51.701Z+0800",
        "method": 1,
        "origin_id": "",
        "project_id": "15645222e8XXXa985c93dab6341da6",
        "region_id": "xxx",
        "region_name": "xxx",
        "resource": {
          "domain_id": "ac7438b99XXX1004eb45e8bf4",
          "id": "f295575ab57bXXXd9be93ca9fe",
          "name": "apigw_admin_trust_secmaster",
          "project_id": "15645222e8XXX93dab6341da6",
          "provider": "xxx",
          "region_id": "xxx",
          "type": "agency"
        },
        "severity": "informational",
        "start_time": "2024-01-03T11:28:51.565Z+0800",
        "task_id": "10da8403-4955XXXd-a974-faXXX2a3a1",
        "title": "Entrusted Permission Configuration Check in Project Services",
        "trigger_flag": false,
        "update_time": "2024-01-03T11:28:52.023Z+0800",
        "workspace_id": "1350a050-d09a-4XXX-9503-9cbfef116de7"
      },
      "dataclass_ref": {
        "id": "f846c8e0-cf0e-XXX-bcbf-XXX7f08"
      },
      "format_version": 0,
      "id": "f295575ab57b49XXXe93ca9fe_13fcc967-XXX-494b-XXX-9f72ce6ce8ac",
      "update_time": "2024-01-03T19:28:52.023+08:00",
      "version": 0
    }
  ],
  "page": 0,
  "size": 10,
  "success": true,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
