# ExportSecurityCheckReport

按查询结果导出配置检测报告，生成Excel文件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/risk-config/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    optional    string    query    **参数解释** :
    "配置检查（基线）的名称，例如SSH、CentOS 7、Windows"。
    **约束限制** :
    不涉及
    **取值范围** :
    字符长度1-256位
    **默认取值** :
    不涉及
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
  --group_id
    optional    string    query    服务器组的唯一标识ID
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --scan_result
    optional    string    query    **参数解释**:
    检查结果。
    **约束限制**:
    不涉及
    **取值范围**:
    - pass : 检查通过
    - failed : 检查未通过
    
    **默认取值**:
    不涉及
  --severity
    optional    string    query    **参数解释**:
    风险级别。
    **约束限制**:
    不涉及
    **取值范围**:
    - Low : 低危
    - Medium : 中危
    - High : 高危
    
    **默认取值**:
    不涉及
  --standard
    optional    string    query    **参数解释**:
    标准类型。
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard : 通用安全标准
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ExportSecurityCheckReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportSecurityCheckReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "host_id": "value",
    "scan_result": "value",
    "severity": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ExportSecurityCheckReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    配置检测信息总数
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].host_public_ip
    string    服务器公网IP
  data_list.[N].host_private_ip
    string    服务器私网IP
  data_list.[N].check_type
    string    配置检查（基线）的类型,Linux系统支持的基线一般check_type和check_name相同,例如SSH、CentOS 7。 Windows系统支持的基线一般check_type和check_name不相同，例如check_name为Windows的配置检查（基线），它的check_type包含Windows Server 2019 R2、Windows Server 2016 R2等。
  data_list.[N].check_name
    string    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
  data_list.[N].standard
    string    基线标准 - cn_standard#等保合规标准 - hw_standard#云安全实践标准
  data_list.[N].check_rule_name
    string    检查项（检查规则）名称
  data_list.[N].executable_file_path
    string    配置检查（基线）的路径信息
  data_list.[N].severity
    string    风险等级，包含如下:
      - Low : 低危
      - Medium : 中危
      - High : 高危
  data_list.[N].scan_result
    string    检测结果 
    - pass
    - failed
  data_list.[N].status
    string    状态 
    - safe : 无需处理
    - ignored : 已忽略
    - unhandled : 未处理
  data_list.[N].check_rule_desc
    string    规则描述
  data_list.[N].audit
    string    审计描述
  data_list.[N].remediation
    string    修改建议
  data_list.[N].check_info_list
    string    检测用例信息
  data_list.[N].create_time
    integer    首次扫描时间，时间戳单位：毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "audit": "xxx",
      "check_info_list": "xxx",
      "check_name": "xxx",
      "check_rule_desc": "xxx",
      "check_rule_name": "xxx",
      "check_type": "xxx",
      "create_time": 253,
      "executable_file_path": "xxx",
      "host_id": "xxx",
      "host_name": "xxx",
      "host_private_ip": "xxx",
      "host_public_ip": "xxx",
      "remediation": "xxx",
      "scan_result": "pass",
      "severity": "Medium",
      "standard": "hw_standard",
      "status": "safe"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
