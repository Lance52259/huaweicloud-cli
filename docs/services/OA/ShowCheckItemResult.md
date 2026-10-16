# ShowCheckItemResult

获取可用性检查项详情

- 云服务：OA（OA）
- 接口版本：v3
- 请求方式：`GET /v3/optimization-advisor/check-item-result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    required    string    header    环境语言
  --check_item_id
    required    string    query    检查项ID
  --check_num
    required    string    query    检查项记录编号
  --page_no
    required    integer    query    页码
  --page_size
    required    integer    query    一页展示数量
```

## 请求示例

1. 执行 `hcloud OA ShowCheckItemResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OA ShowCheckItemResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "check_item_id": "value",
    "check_num": "value",
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud OA ShowCheckItemResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    状态码
  error_msg
    string    响应信息
  data.check_item_result_summary.check_item_id
    string    检查项唯一编号
  data.check_item_result_summary.check_item_dimension
    string    检查项维度
  data.check_item_result_summary.check_item_service
    string    所属云服务
  data.check_item_result_summary.check_item_risk_level
    string    检查项风险等级
  data.check_item_result_summary.check_item_status
    string    检查项状态
  data.check_item_result_summary.check_item_name
    string    检查项名称
  data.check_item_result_summary.check_item_description
    string    检查项描述
  data.check_item_result_summary.check_item_advice
    string    检查项描述
  data.check_item_result_summary.resources_summary.risk_resource_count
    integer    风险资源数
  data.check_item_result_summary.resources_summary.checked_resource_count
    integer    检查资源数
  data.check_item_result_summary.resources_summary.ignored_resources_count
    integer    信息不可用被忽略资源数
  data.check_item_result_summary.resources_summary.suppressed_resource_count
    integer    无需检查资源数
  data.check_item_result_summary.end_time
    integer    结束时间
  data.detail
    string    检查详情
  data.resources.[N].id
    string    资源ID
  data.resources.[N].name
    string    资源名称
  data.resources.[N].domain_id
    string    租户ID
  data.resources.[N].member_name
    string    租户名称
  data.resources.[N].region_id
    string    区域ID
  data.resources.[N].service_type_code
    string    云服务计费编码
  data.resources.[N].resource_type_code
    string    资源计费编码
  data.resources.[N].status
    string    状态
  data.resources.[N].tags
    string    资源tag信息
  data.resources.[N].enterprise_project_id
    string    企业项目ID
  data.resources.[N].extended_properties
    string    扩展字段
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "check_item_result_summary": {
      "check_item_advice": "建议优化设计方案，管理实例的数量和规格来降低成本",
      "check_item_description": "14 天之内,超过7天(含7天) CPU使用率小于5 %",
      "check_item_dimension": "Cost",
      "check_item_id": "abc7sgabc7sgabc7sg",
      "check_item_name": "ECS CPU低负载",
      "check_item_risk_level": "medium",
      "check_item_service": "ECS",
      "check_item_status": "risk",
      "end_time": 1694573815000,
      "resources_summary": {
        "checked_resource_count": 3500,
        "risk_resource_count": 50
      }
    },
    "resources": {
      "domain_id": "c925735842b24d64b5ff82c3ba54a4d7",
      "enterprise_project_id": "d6ae7120-1f57-43cb-8377-5e292667d4bc",
      "extended_properties": "{\"flavor\":\"\",\"cpu_usage_max\":\"3\",\"cpu_usage_max_time\":\"1694573815000\"}",
      "id": "34bc6af0-056f-4615-9cb0-3a5659cjb201",
      "name": "DRS-CEWP",
      "region_id": "cn-north-1",
      "status": "risk",
      "tags": null
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
