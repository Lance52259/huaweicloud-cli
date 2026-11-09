# ListIndicators

查询威胁情报列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    required    integer    body    分页查询参数，用于指定一次查询最多的结果数，从1开始。
  --offset
    required    integer    body    分页查询参数。用于指定查询结果的起始位置，从0开始。
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --dataclass_id
    optional    string    body    数据类ID
  --from_date
    optional    string    body    查询起始时间，例如：2024-01-20T00:00:00.000Z+0800
  --ids.[N]
    optional    array<string>    body    威胁情报ID
  --sort_by
    optional    string    body    排序字段
  --to_date
    optional    string    body    查询截止时间，例如：2024-01-26T23:59:59.999Z+0800
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListIndicators/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListIndicators/v1 --skeleton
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
    "dataclass_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "from_date": "2024-01-20T00:00:00.000Z+0800",
    "ids": [
      {}
    ],
    "limit": 10,
    "offset": 0,
    "sort_by": "create_time",
    "to_date": "2024-01-26T23:59:59.999Z+0800"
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
hcloud SecMaster ListIndicators/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    总数
  size
    integer    分页大小
  page
    integer    分页的页码
  data.[N].id
    string    威胁情报ID
  data.[N].name
    string    威胁情报名称
  data.[N].data_object.indicator_type.indicator_type
    string    情报类型
  data.[N].data_object.indicator_type.id
    string    情报类型ID
  data.[N].data_object.value
    string    值，如：ip url domain等
  data.[N].data_object.update_time
    string    更新时间
  data.[N].data_object.create_time
    string    创建时间
  data.[N].data_object.environment.vendor_type
    string    环境供应商
  data.[N].data_object.environment.domain_id
    string    租户ID
  data.[N].data_object.environment.region_id
    string    区域ID
  data.[N].data_object.environment.project_id
    string    项目ID
  data.[N].data_object.data_source.source_type
    integer    数据源类型，取值范围如下：1 - 云上产品 2 - 第三方产品 3 - 租户私有产品
  data.[N].data_object.data_source.domain_id
    string    租户ID
  data.[N].data_object.data_source.project_id
    string    项目ID
  data.[N].data_object.data_source.region_id
    string    区域ID
  data.[N].data_object.data_source.product_name
    string    数据源产品名称
  data.[N].data_object.data_source.product_feature
    string    数据源产品特性
  data.[N].data_object.first_report_time
    string    首次发生时间
  data.[N].data_object.is_deleted
    boolean    是否删除
  data.[N].data_object.last_report_time
    string    最近发生时间
  data.[N].data_object.granular_marking
    integer    粒度（保密等级），由高到低：1（首次发现）、2（自产数据）、3（需购买）、4（外网直接查询）
  data.[N].data_object.name
    string    名称
  data.[N].data_object.id
    string    威胁情报ID
  data.[N].data_object.project_id
    string    项目ID
  data.[N].data_object.revoked
    boolean    是否作废
  data.[N].data_object.status
    string    状态， Open--打开，Closed--关闭, Revoked--作废
  data.[N].data_object.verdict
    string    威胁度， Black--黑,White--白，Gray--灰
  data.[N].data_object.workspace_id
    string    工作空间ID
  data.[N].data_object.confidence
    integer    置信度，取值范围是80-100
  data.[N].data_object.labels
    string    标签
  data.[N].data_object.defanged
    boolean    是否失效
  data.[N].workspace_id
    string    工作空间ID
  data.[N].project_id
    string    项目ID
  data.[N].dataclass_ref.id
    string    数据类ID
  data.[N].dataclass_ref.name
    string    数据类名称
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2023-07-24T20:54:19Z+0800",
      "data_object": {
        "confidence": 80,
        "create_time": "2023-07-24T20:54:19.038Z+0800",
        "data_source": {
          "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
          "project_id": "15645222e8744afa985c93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "environment": {
          "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
          "project_id": "15645222e8744afa985c93dab6341da6",
          "region_id": "xxx",
          "vendor_type": "xxx"
        },
        "first_report_time": "2023-07-31T20:54:12.000Z+0800",
        "granular_marking": 1,
        "id": "ff61d1f8-0de4-4077-9e9b-e312f6829c6d",
        "indicator_type": {
          "id": "ac794b2dfab9fe8c0676587301a636d3",
          "indicator_type": "ipv4"
        },
        "last_report_time": "2023-07-25T20:54:15.000Z+0800",
        "name": "test",
        "project_id": "15645222e8744afa985c93dab6341da6",
        "revoked": false,
        "status": "Open",
        "update_time": "2023-07-24T20:54:19.038Z+0800",
        "value": "6.6.6.6",
        "verdict": "Black",
        "workspace_id": "d5baeef8-3e75-4e91-9826-fb208ac58987"
      },
      "dataclass_ref": {
        "id": "97ccf890-7480-31f6-a961-cf8da1f2f040",
        "name": "indicator"
      },
      "id": "ff61d1f8-0de4-4077-9e9b-e312f6829c6d",
      "update_time": "2023-07-24T20:54:19Z+0800"
    }
  ],
  "message": "",
  "page": 0,
  "size": 10,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
