# UpdateTenantStatus

## 典型场景 ##
  更新租户状态。

## 接口功能 ##
  更新租户状态。

## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/services/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --effect
    optional    integer    body    云服务根据该字段，实现相应的效果。
    - 1:冻结可释放；
    - 2：冻结不可释放；
    - 3：冻结后不可续费；
    
    默认值：1
  --resources.[N].resourceInfos.[N].resourceId
    optional    string    body    资源Id
  --resources.[N].resourceInfos.[N].resourceType
    optional    string    body    资源类型
  --resources.[N].tenantId
    optional    string    body    租户Id
  --scene
    optional    string    body    云服务状态的业务场景。只作为场景描述，CBC不使用这个字段去控制云服务操作。
    - ARREAR：欠费
    - POLICE：公安冻结
    - ILLEGAL：违规冻结
    - VERIFY：客户未实名认证
    - PARTNER：合作伙伴冻结
    
    默认值：ARREAR
  --status
    optional    integer    body    租户状态。
    - 0：解冻正常；
    - 1：冻结；
    - 2：删除/终止
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC UpdateTenantStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC UpdateTenantStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "effect": 0,
    "resources": [
      {
        "resourceInfos": [
          {
            "resourceId": "string",
            "resourceType": "string"
          }
        ],
        "tenantId": "string"
      }
    ],
    "scene": "string",
    "status": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC UpdateTenantStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId
    string    任务Id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "string"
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
