# CheckBillStatus

## 典型场景 ##
  SDR插件查询话单是否已统计完。

## 接口功能 ##
  SDR插件查询话单是否已统计完。

## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1.0/bills/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --end_time
    required    string    query    统计结束时间
  --resource_type
    required    string    query    话单资源类型
  --start_time
    required    string    query    统计开始时间
```

## 请求示例

1. 执行 `hcloud MPC CheckBillStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CheckBillStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": "value",
    "resource_type": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud MPC CheckBillStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bills_status
    integer    话单状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bills_status": 0
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
