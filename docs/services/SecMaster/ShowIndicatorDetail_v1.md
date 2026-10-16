# ShowIndicatorDetail

查询威胁情报详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators/{{indicator_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --indicator_id
    required    string    path    威胁情报ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowIndicatorDetail/v1 --cli-profile=profileName --project_id=value --indicator_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
