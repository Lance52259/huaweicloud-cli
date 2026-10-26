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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CheckBillStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CheckBillStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "end_time": "value",
    "resource_type": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CheckBillStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
