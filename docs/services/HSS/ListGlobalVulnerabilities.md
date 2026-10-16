# ListGlobalVulnerabilities

租户的漏洞信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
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
  --repair_necessity
    optional    string    query    **参数解释**:
    修复紧急度
    **取值范围**:
    - immediate_repair：需尽快修复。
    - delay_repair：可延后修复。
    - not_needed_repair：暂可不修复。
    
    **约束限制**:
    不涉及
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞。
    - app_vul：应用漏洞。
    
    **默认取值**:
    不涉及
  --vul_id
    optional    string    query    **参数解释**:
    漏洞ID（支持模糊查询）
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListGlobalVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListGlobalVulnerabilities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "repair_necessity": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListGlobalVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    漏洞总数
    **取值范围**
    取值0-65535
  data_list.[N].vul_name
    string    漏洞名称
  data_list.[N].vul_id
    string    **参数解释**
    漏洞ID
    **取值范围**
    字符长度0-65535位
  data_list.[N].repair_necessity
    string    **参数解释**:
    修复紧急度
    **取值范围**:
    - immediate_repair：需尽快修复。
    - delay_repair：可延后修复。
    - not_needed_repair：暂可不修复。
  data_list.[N].decription
    string    **参数解释**
    漏洞描述（已废弃，请使用description）
    **取值范围**
    字符长度0-65535位
  data_list.[N].description
    string    **参数解释**
    漏洞描述
    **取值范围**
    字符长度0-65535位
  data_list.[N].solution
    string    **参数解释**
    解决方案
    **取值范围**
    字符长度0-65535位
  data_list.[N].url
    string    **参数解释**
    URL链接
    **取值范围**
    字符长度0-65535位
  data_list.[N].history_number
    integer    **参数解释**
    历史受影响镜像的个数
    **取值范围**
    取值0-65535
  data_list.[N].undeal_number
    integer    **参数解释**
    未处理镜像的格式
    **取值范围**
    取值0-65535
  data_list.[N].data_list.[N].cve_id
    string    **参数解释**
    CVE id
    **取值范围**
    字符长度0-128位
  data_list.[N].data_list.[N].cvss_score
    number    **参数解释**
    CVSS分数
    **取值范围**
    取值0-100
  data_list.[N].data_list.[N].publish_time
    integer    **参数解释**
    CVE公布时间，时间单位：毫秒（ms）
    **取值范围**
    取值0-3857960855552
  data_list.[N].data_list.[N].description
    string    **参数解释**
    CVE描述
    **取值范围**
    字符长度0-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "data_list": [
        {
          "cve_id": "cve_id"
        }
      ],
      "repair_necessity": "immediate_repair",
      "vul_id": "vul_id",
      "vul_name": "vul_name"
    }
  ],
  "total_num": 16
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
