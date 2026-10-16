# ListGeneralImageVuls

查看所有类型镜像的漏洞。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/images/vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --handle_status
    required    string    query    **参数解释**:
    漏洞的处理状态
    **约束限制**:
    不涉及
    **取值范围**:：
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像
    - registry：仓库镜像
    - cicd：CI/CD镜像
    - cluster：集群镜像
    
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - app_vul：应用漏洞
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --cve_id
    optional    string    query    **参数解释**:
    漏洞编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
  --label_list
    optional    array<string>    query    **参数解释**:
    漏洞标签列表
    **取值范围**:
    最小值0，最大值10
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --severity_level
    optional    string    query    **参数解释**:
    漏洞的风险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical：严重
    - High：高危
    - Medium：中危
    - Low：低危
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    漏洞当前状态
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    **默认取值**:
    不涉及
  --vul_id
    optional    string    query    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --vul_name
    optional    string    query    **参数解释**:
    漏洞名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListGeneralImageVuls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListGeneralImageVuls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cve_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "image_type": "value",
    "label_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ListGeneralImageVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].vul_id
    string    **参数解释**：
    漏洞ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].type
    string    **参数解释**：
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**：
    - linux_vul：linux漏洞
    - app_vul：应用漏洞
    **默认取值**:
    不涉及
  data_list.[N].image_type
    string    **参数解释**：
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**：
    - local：本地镜像
    - registry：仓库镜像
    - cicd：CI/CD镜像
    - cluster：集群镜像
    **默认取值**:
    不涉及
  data_list.[N].label_list.[N]
    array<string>    **参数解释**：
    漏洞标签列表
    **取值范围**：
    最小值0，最大值10
  data_list.[N].severity_level
    string    **参数解释**：
    漏洞的风险程度
    **约束限制**:
    不涉及
    **取值范围**：
    - Critical：严重
    - High：高危
    - Medium：中危
    - Low：低危
    **默认取值**:
    不涉及
  data_list.[N].image_num
    integer    **参数解释**：
    受影响镜像总数
    **取值范围**：
    字符长度0-2147483547位
  data_list.[N].cve_list.[N].cve_id
    string    **参数解释**：
    CVE ID
    **取值范围**：
    字符长度1-32位
  data_list.[N].cve_list.[N].cvss
    number    **参数解释**：
    CVSS分值
    **取值范围**：
    字符长度1-10
  data_list.[N].max_cvss_score
    number    **参数解释**：
    镜像最大CVSS分值
    **取值范围**：
    字符长度0-10位
  data_list.[N].scan_time
    integer    **参数解释**：
    最近扫描时间，时间单位：毫秒（ms）
    **取值范围**：
    字符长度0-4070880000000位
  data_list.[N].description
    string    **参数解释**：
    漏洞描述
    **取值范围**：
    字符长度0-128位
  data_list.[N].url
    string    **参数解释**：
    漏洞修复参考链接
    **取值范围**：
    字符长度0-128位
  data_list.[N].solution_detail
    string    **参数解释**：
    修复建议
    **取值范围**：
    字符长度0-128位
  data_list.[N].cluster_num
    integer    **参数解释**：
    受影响集群总数
    **取值范围**：
    字符长度0-2147483547位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cve_list": [
        {
          "cve_id": "CVE-2013-7397",
          "cvss": 4.3
        }
      ],
      "description": "xxx",
      "image_num": 1,
      "image_type": "local",
      "label_list": [
        "远程网络攻击"
      ],
      "scan_time": 1736476402048,
      "severity_level": "High",
      "solution_detail": "正式修复方案",
      "type": "app_vul",
      "url": "https://bitbucket.org/asomov/snakeyaml/issues/377/allow-configuration-for-preventing-billion\\",
      "vul_id": "HCVD-APP-CVE-2013-7397",
      "vul_name": "CVE-2013-7397"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
