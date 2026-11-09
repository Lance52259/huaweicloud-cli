# AddAuditAgentNew

添加审计数据库Agent

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/audit/{{instance_id}}/agents`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --agent_os
    required    string    body    agent OS类型:
    - LINUX64_X86：LINUX64_X86
    - LINUX64_ARM：LINUX64_ARM
    - WINDOWS64：WINDOWS64
  --agent_type
    required    string    body    agent类型
    - APP：应用端
    - DB：数据库端
  --db_id
    required    string    body    数据库ID, 可在查询数据库列表接口的ID字段获取。
  --mode
    required    integer    body    模式
    - 0：创建agent
    - 1：选择已有agent
  --agent_id
    optional    string    body    选择已有agent时必输
  --agent_ip
    optional    string    body    agent IP，安装节点类型为应用端时必输。
  --agent_nic
    optional    string    body    agent审计网卡名称
  --cpu_threshold
    optional    integer    body    CPU阈值
  --mem_threshold
    optional    integer    body    内存阈值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS AddAuditAgentNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS AddAuditAgentNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id": "string",
    "agent_ip": "string",
    "agent_nic": "string",
    "agent_os": "LINUX64_X86",
    "agent_type": "DB",
    "cpu_threshold": 80,
    "db_id": "Gadr-Y4B51p4J06s5s5B",
    "mem_threshold": 80,
    "mode": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS AddAuditAgentNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    操作结果 
    - SUCCESS：成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "SUCCESS"
}
```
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
