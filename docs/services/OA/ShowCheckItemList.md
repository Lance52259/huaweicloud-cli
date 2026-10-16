# ShowCheckItemList

获取可用性检查项列表

- 云服务：OA（OA）
- 接口版本：v3
- 请求方式：`GET /v3/optimization-advisor/check-items`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    required    string    header    环境语言
```

## 请求示例

```bash
hcloud OA ShowCheckItemList --cli-profile=profileName --X-Language=value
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
  data.[N].id
    string    检查项ID
  data.[N].dimension
    string    检查项维度
  data.[N].name
    string    检查项名称
  data.[N].service_type_code
    string    检查项所属云服务
  data.[N].risk_level
    string    检查项风险等级
  data.[N].description
    string    检查项描述
  data.[N].advice
    string    建议描述
  data.[N].metadata
    string    检查结果元数据
  data.[N].is_refresh
    boolean    是否支持触发刷新
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "advice": "建议优化设计方案，管理实例的数量和规格来降低成本。",
      "description": "14 天之内,超过7天(含7天) CPU使用率小于5 %",
      "dimension": "Cost",
      "id": "abc7sg",
      "is_refresh": true,
      "metadata": "{'fixed_properties':['id','name','region_id','domain_id','type','service_type_code','resource_type_code','status','enterprise_project_id','tags'],'extended_properties':['flavor','cpu_usage_max','cpu_usage_max_time']}",
      "name": "ECS CPU低负载",
      "risk_level": "high",
      "service_type_code": "ECS"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "OA.15000005",
  "error_msg": "customer account status restricted",
  "provider_code": "024",
  "trace_id": "d38322d9a6f742a50f2b3e32a389c492"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "OA.00010003",
  "error_msg": "identity fail,token parse fail",
  "provider_code": "024",
  "trace_id": "d38322d9a6f742a50f2b3e32a389c492"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "OA.00000001",
  "error_msg": "internal error",
  "provider_code": "024",
  "trace_id": "d38322d9a6f742a50f2b3e32a389c492"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
