# ExportWebTamperHost

导出网页防篡改防护目录列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/webtamper/host/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --export_headers.[N].[N]
    required    array<string>    body    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称
  --export_size
    required    integer    body    **参数解释**:
    导出数据条数上限
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值200000
    **默认取值**:
    不涉及
  --agent_id
    optional    string    body    **参数解释**:
    Agent ID。（已废弃，请使用host_id）
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --agent_status
    optional    string    body    **参数解释**:
    Agent状态。
    **约束限制**:
    不涉及
    **取值范围**:
    - not_installed：未安装。
    - online：在线。
    - offline：离线。
    
    **默认取值**:
    不涉及。
  --asset_value
    optional    string    body    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  --group_name
    optional    string    body    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度0-256位
  --host_id
    optional    string    body    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  --host_id_list.[N]
    optional    array<string>    body    **参数解释**:
    服务器ID列表
    **取值范围**:
    不涉及
  --host_name
    optional    string    body    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  --limit
    optional    integer    body    每页显示个数。（已废弃，请使用export_size）
  --offset
    optional    integer    body    偏移量。（已废弃，请使用export_size）
  --os_type
    optional    string    body    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  --private_ip
    optional    string    body    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  --protect_status
    optional    string    body    防护状态。（已废弃，请使用wtp_status）
  --public_ip
    optional    string    body    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  --rasp_protect_status
    optional    string    body    动态网页防篡改防护状态
      - opened : 防护中
      - closed : 未防护
  --wtp_status
    optional    string    body    **参数解释**:
    网页防篡改防护状态
    **取值范围**:
    - opening : 开启中。
    - opened : 防护中。
    - open_failed : 防护失败。
    - partial_protection : 部分防护。
    - protection_interruption : 防护中断。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ExportWebTamperHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportWebTamperHost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
    "agent_status": "string",
    "asset_value": "common",
    "export_headers": [
      {}
    ],
    "export_size": 0,
    "group_name": "服务器组名称",
    "host_id": "string",
    "host_id_list": [
      {}
    ],
    "host_name": "string",
    "limit": 0,
    "offset": 0,
    "os_type": "Linux",
    "private_ip": "string",
    "protect_status": "string",
    "public_ip": "string",
    "rasp_protect_status": "opened",
    "wtp_status": "opened"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ExportWebTamperHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    导出任务的ID
    **取值范围**：
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "9e8***4-d26b-426d-a2be-765930242984"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
