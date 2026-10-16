# ListUrgentVulnerabilities

查询应急漏洞列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/urgent-vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    **参数解释**：
    集群Id
    **取值范围**：
    字符长度0-256位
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
  --handle_status
    optional    string    query    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --is_container
    optional    boolean    query    **参数解释**：
    是否是容器场景
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --max_scan_time
    optional    integer    query    **参数解释**：
    扫描任务开始时间的最大值
    **取值范围**：
    字符长度0-9223372036854775807位
  --min_scan_time
    optional    integer    query    **参数解释**：
    扫描任务开始时间的最小值
    **取值范围**：
    字符长度0-9223372036854775807位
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
    危险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
    
    **默认取值**:
    不涉及
  --vul_name
    optional    string    query    **参数解释**：
    漏洞名称
    **取值范围**：
    字符长度0-256位
```

## 请求示例

1. 执行 `hcloud HSS ListUrgentVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListUrgentVulnerabilities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "is_container": true,
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "offset": 1,
    "severity_level": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ListUrgentVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    总数
    **取值范围**：
    字符长度0-2147483647位
  data_list.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    字符长度0-256位
  data_list.[N].vul_id
    string    **参数解释**：
    漏洞ID
    **取值范围**：
    字符长度0-64位
  data_list.[N].label_list.[N]
    array<string>    **参数解释**：
    漏洞标签
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].hosts_num.important
    integer    **参数解释**:
    重要主机数量
    **取值范围**:
    取值0-10000
  data_list.[N].hosts_num.common
    integer    **参数解释**:
    一般主机数量
    **取值范围**:
    取值0-10000
  data_list.[N].hosts_num.test
    integer    **参数解释**:
    测试主机数量
    **取值范围**:
    取值0-10000
  data_list.[N].scan_time
    integer    **参数解释**：
    最近扫描时间
    **取值范围**：
    字符长度0-9223372036854775807
  data_list.[N].publish_time
    integer    **参数解释**：
    漏洞披露时间
    **取值范围**：
    字符长度0-9223372036854775807
  data_list.[N].solution_detail
    string    **参数解释**：
    解决方案
    **取值范围**：
    字符长度0-65534位
  data_list.[N].description
    string    **参数解释**：
    漏洞描述
    **取值范围**：
    字符长度0-2048位
  data_list.[N].scan_status
    string    **参数解释**：
    漏洞扫描状态
    **约束限制**:
    不涉及
    **取值范围**：
    - never_scan : 未扫描
    - scanning : 扫描中
    - finished : 扫描完成
    
    **默认取值**:
    不涉及
  data_list.[N].severity_level
    string    **参数解释**：
    危险程度
    **约束限制**:
    不涉及
    **取值范围**：
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
    
    **默认取值**:
    不涉及
  data_list.[N].scanning_host_num
    integer    **参数解释**：
    处于扫描中状态的主机数量
    **取值范围**：
    字符长度0-2147483647
  data_list.[N].success_host_num
    integer    **参数解释**：
    已扫描成功的主机数量
    **取值范围**：
    字符长度0-2147483647
  data_list.[N].failed_host_num
    integer    **参数解释**：
    已扫描失败的主机数量
    **取值范围**：
    字符长度0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "description": "Vite存在访问控制错误漏洞可导致任意文件读取，该漏洞源于URL中的`?raw??`或`?import\u0026raw??`可以绕过文件访问限制，返回任意文件内容，攻击者可以利用该漏洞读取设备上任意文件内容，造成敏感信息泄露。",
      "failed_host_num": 111,
      "hosts_num": {
        "common": 0,
        "important": 0,
        "test": 0
      },
      "label_list": [
        "POC公开"
      ],
      "publish_time": 1742745600000,
      "scan_status": "finished",
      "scan_time": 1780472414527,
      "scanning_host_num": 111,
      "severity_level": "Critical",
      "solution_detail": "针对此漏洞，官方已经发布了漏洞修复版本，请立即更新到安全版本：\\r\\n\\r\\nKubernetes Ingress-Nginx \u003e= 1.12.1\\r\\n\\r\\nKubernetes Ingress-Nginx \u003e= 1.11.5\\r\\n\\r\\n下载链接：\\r\\n\\r\\n https://github.com/kubernetes/ingress-nginx/releases \\r\\n\\r\\n安装前，请确保备份所有关键数据，并按照官方指南进行操作。安装后，进行全面测试以验证漏洞已被彻底修复，并确保系统其他功能正常运行。",
      "success_host_num": 11,
      "vul_id": "URGENT-CVE-2025-1974",
      "vul_name": "Kubernetes Ingress-Nginx 设计缺陷漏洞 可导致远程代码执行"
    }
  ],
  "total_num": 46
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
