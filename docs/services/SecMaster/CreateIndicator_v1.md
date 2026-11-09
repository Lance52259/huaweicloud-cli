# CreateIndicator

创建威胁情报

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --data_object.data_source.domain_id
    required    string    body    账号ID
  --data_object.data_source.product_feature
    required    string    body    数据源产品特性
  --data_object.data_source.product_name
    required    string    body    数据源产品名称
  --data_object.data_source.project_id
    required    string    body    项目ID
  --data_object.data_source.region_id
    required    string    body    局点ID
  --data_object.data_source.source_type
    required    integer    body    数据资产类型，取值范围[1-SecMaster, 2-HSS, 3-Compass, 4-第三方产品 5-租户私有产品]
  --data_object.defanged
    required    boolean    body    是否失效
  --data_object.environment.domain_id
    required    string    body    租户ID
  --data_object.environment.project_id
    required    string    body    项目ID
  --data_object.environment.region_id
    required    string    body    区域ID
  --data_object.environment.vendor_type
    required    string    body    环境供应商
  --data_object.first_report_time
    required    string    body    首次发生时间
  --data_object.granular_marking
    required    string    body    粒度（保密等级），由高到低：1（首次发现）、2（自产数据）、3（需购买）、4（外网直接查询）
  --data_object.indicator_type.id
    required    string    body    情报类型ID
  --data_object.indicator_type.indicator_type
    required    string    body    威胁情报类型
  --data_object.name
    required    string    body    威胁情报名称
  --data_object.value
    required    string    body    值
  --data_object.verdict
    required    string    body    威胁度
  --data_object.workspace_id
    required    string    body    工作空间ID
  --data_object.confidence
    optional    integer    body    置信度
  --data_object.create_time
    optional    string    body    创建时间
  --data_object.id
    optional    string    body    威胁情报ID
  --data_object.labels
    optional    string    body    标签
  --data_object.last_report_time
    optional    string    body    最近发生时间
  --data_object.project_id
    optional    string    body    项目ID
  --data_object.status
    optional    string    body    状态
  --data_object.update_time
    optional    string    body    更新时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateIndicator/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateIndicator/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_object": {
      "confidence": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 3
      },
      "defanged": true,
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "MyXXX"
      },
      "first_report_time": "2021-01-30T23:00:00Z+0800",
      "granular_marking": "1",
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "indicator_type": {
        "id": "ab814b2dfab9fe8c0676587301a636d3",
        "indicator_type": "indicator_type"
      },
      "labels": "OPEN",
      "last_report_time": "2021-01-30T23:00:00Z+0800",
      "name": "威胁情报名称",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "status": "OPEN",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "value": "{}",
      "verdict": "BLACK",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    }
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
hcloud SecMaster CreateIndicator/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.id
    string    威胁情报ID
  data.name
    string    威胁情报名称
  data.data_object.indicator_type.indicator_type
    string    情报类型
  data.data_object.indicator_type.id
    string    情报类型ID
  data.data_object.value
    string    值，如：ip url domain等
  data.data_object.update_time
    string    更新时间
  data.data_object.create_time
    string    创建时间
  data.data_object.environment.vendor_type
    string    环境供应商
  data.data_object.environment.domain_id
    string    租户ID
  data.data_object.environment.region_id
    string    区域ID
  data.data_object.environment.project_id
    string    项目ID
  data.data_object.data_source.source_type
    integer    数据源类型，取值范围如下：1 - 云上产品 2 - 第三方产品 3 - 租户私有产品
  data.data_object.data_source.domain_id
    string    租户ID
  data.data_object.data_source.project_id
    string    项目ID
  data.data_object.data_source.region_id
    string    区域ID
  data.data_object.data_source.product_name
    string    数据源产品名称
  data.data_object.data_source.product_feature
    string    数据源产品特性
  data.data_object.first_report_time
    string    首次发生时间
  data.data_object.is_deleted
    boolean    是否删除
  data.data_object.last_report_time
    string    最近发生时间
  data.data_object.granular_marking
    integer    粒度（保密等级），由高到低：1（首次发现）、2（自产数据）、3（需购买）、4（外网直接查询）
  data.data_object.name
    string    名称
  data.data_object.id
    string    威胁情报ID
  data.data_object.project_id
    string    项目ID
  data.data_object.revoked
    boolean    是否作废
  data.data_object.status
    string    状态， Open--打开，Closed--关闭, Revoked--作废
  data.data_object.verdict
    string    威胁度， Black--黑,White--白，Gray--灰
  data.data_object.workspace_id
    string    工作空间ID
  data.data_object.confidence
    integer    置信度，取值范围是80-100
  data.data_object.labels
    string    标签
  data.data_object.defanged
    boolean    是否失效
  data.workspace_id
    string    工作空间ID
  data.project_id
    string    项目ID
  data.dataclass_ref.id
    string    数据类ID
  data.dataclass_ref.name
    string    数据类名称
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2023-07-24T20:54:19Z+0800",
    "data_object": {
      "confidence": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 1
      },
      "defanged": false,
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "demo_vendor"
      },
      "first_report_time": "2021-01-30T23:00:00Z+0800",
      "granular_marking": "1",
      "indicator_type": {
        "id": "909494e3-558e-xxxxxx-07a8e18ca6xxx",
        "indicator_type": "ipv4"
      },
      "labels": "test",
      "last_report_time": "2021-01-30T23:00:00Z+0800",
      "name": "demo_indicator_name",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "status": "Open",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "value": "6.6.6.6",
      "verdict": "Black",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    },
    "dataclass_ref": {
      "id": "97ccf890-7480-31f6-a961-cf8da1f2f040",
      "name": "indicator"
    },
    "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "update_time": "2023-07-24T20:54:19Z+0800"
  },
  "message": "message"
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
