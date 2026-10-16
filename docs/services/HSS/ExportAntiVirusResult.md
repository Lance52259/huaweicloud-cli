# ExportAntiVirusResult

导出病毒扫描结果列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/antivirus/result/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**：
    资产重要性
    **约束限制**：
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    **默认取值**：
    无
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
  --export_size
    optional    integer    query    导出条数
  --file_hash
    optional    string    query    **参数解释**：
    文件hash，当前为sha256
    **约束限制**：
    需为合法的SHA256哈希值
    **取值范围**：
    字符长度64位
    **默认取值**：
    不涉及
  --file_path
    optional    string    query    文件路径
  --handle_status
    optional    string    query    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下:
      - unhandled：未处理
      - handled：已处理
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --malware_name
    optional    string    query    病毒名称
  --manual_isolate
    optional    boolean    query    **参数解释**:
    是否使用手动隔离按钮
    **约束限制**:
    不涉及
    **取值范围**:
    true（已使用手动隔离）、false（未使用手动隔离）
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --severities
    optional    string    query    威胁等级，包含如下:
      - Low : 低危
      - Medium : 中危
      - High : 高危
      - Critical : 危急
  --severity_list
    optional    array<string>    query    **参数解释**:
    威胁等级，已废弃
    **约束限制**:
    不涉及
    **取值范围**:
    威胁等级，包含如下:
      - Low：低危
      - Medium：中危
      - High：高危
      - Critical：致命
    **默认取值**:
    不涉及
  --task_name
    optional    string    query    **参数解释**:
    任务名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --export_headers.[N].[N]
    optional    array<string>    body    表头
```

## 请求示例

1. 执行 `hcloud HSS ExportAntiVirusResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportAntiVirusResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "export_headers": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "enterprise_project_id": "value",
    "export_size": 1,
    "file_hash": "value",
    "file_path": "value",
    "handle_status": "value",
    "host_name": "value",
    "limit": 1,
    "malware_name": "value",
    "manual_isolate": true,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "task_name": "value"
  }
}
```

```bash
hcloud HSS ExportAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务ID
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
