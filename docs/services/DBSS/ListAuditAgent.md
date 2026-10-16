# ListAuditAgent

查询数据库Agent列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{instance_id}}/audit/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --db_id
    required    string    query    数据库ID,可在查询数据库列表接口ID字段获取。
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于10000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_id": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DBSS ListAuditAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agents.[N].agent_id
    string    agent ID
  agents.[N].agent_type
    string    agent 类型
    - DB：数据库端
    - APP：应用端
  agents.[N].agent_os
    string    agent OS
  agents.[N].agent_ip
    string    agent安装节点IP
  agents.[N].mem_threshold
    integer    内存阈值
  agents.[N].cpu_threshold
    integer    cpu阈值
  agents.[N].status
    integer    agent状态
    - 1：开启
    - 0：关闭
  agents.[N].agent_nic
    string    agent网卡
  agents.[N].db_name
    string    数据库名称
  agents.[N].datacap_status
    integer    数据流量抓取状态
    - 1：运行中
    - 2：休眠中
    - 3：已停止
    - 4：异常
  agents.[N].agent_url
    string    agent安装地址
  agents.[N].universal
    boolean    是否CCE场景
  agents.[N].sha256
    string    sha256值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agents": [
    {
      "agent_id": "X1miCo8BDdIO3rwSbhug",
      "agent_ip": "2407:c080:11f0:23b:59d5:7ddf:5650:447b",
      "agent_nic": "",
      "agent_os": "LINUX64_X86",
      "agent_type": "DB",
      "agent_url": "/opt/dbss_audit/audit_server/agent/",
      "cpu_threshold": 80,
      "datacap_status": 1,
      "db_name": "",
      "mem_threshold": 80,
      "sha256": "2619a4fc8ff3b3dda48c4347630bc8d7ece2e1f046eab7ac044e7d0df49886e3",
      "status": 1,
      "universal": false
    }
  ]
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
