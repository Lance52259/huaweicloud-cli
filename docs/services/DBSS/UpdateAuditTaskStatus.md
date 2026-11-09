# UpdateAuditTaskStatus

更新租户审计信息汇总任务状态

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/summary/{{busi_type}}/task-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --busi_type
    required    string    path    **参数解释**：
    业务类型。
    **约束限制**：
    区分大小写，以取值范围为准
    **取值范围**：
    - risk：风险 
    - audit：审计实例
    **默认取值**：
    不涉及
  --oper_type
    required    string    body    操作类型 
    - switch：任务开关 
    - execute：立即刷新
  --code
    optional    string    body    操作码，operType为switch时必输入 
    - on：开启 
    - off：关闭
  --query_begin_time
    optional    integer    body    查询条件：开始时间
  --query_end_time
    optional    integer    body    查询条件：结束时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS UpdateAuditTaskStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS UpdateAuditTaskStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "code": "on",
    "oper_type": "switch",
    "query_begin_time": 1752974753000,
    "query_end_time": 1753427733000
  },
  "path": {
    "busi_type": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS UpdateAuditTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
