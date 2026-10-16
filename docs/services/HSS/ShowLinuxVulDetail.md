# ShowLinuxVulDetail

查询linux漏洞基本信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/linux-detail`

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
  --vul_id
    required    string    query    **参数解释**:
    漏洞补丁编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
  --cve_id
    optional    string    query    **参数解释**:
    漏洞编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-32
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
  --handle_status
    optional    string    query    **参数解释**:
    漏洞处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowLinuxVulDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowLinuxVulDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cve_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ShowLinuxVulDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    记录总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].cve_id
    string    **参数解释**:
    漏洞编号
    **取值范围**:
    字符长度0-255
  data_list.[N].cve_name
    string    **参数解释**:
    cve漏洞名称
    **取值范围**:
    字符长度0-512
  data_list.[N].cvss_vector
    string    **参数解释**:
    攻击矢量
    **取值范围**:
    字符长度0-255
  data_list.[N].cve_solution
    string    **参数解释**:
    cve修复建议
    **取值范围**:
    字符长度0-4096
  data_list.[N].cve_affect
    string    **参数解释**:
    cve漏洞危害
    **取值范围**:
    字符长度0-128
  data_list.[N].cve_affect_description
    string    **参数解释**:
    cve漏洞危害的描述信息
    **取值范围**:
    字符长度0-4096
  data_list.[N].cve_type
    string    **参数解释**:
    cve漏洞类型
    **取值范围**:
    字符长度0-128
  data_list.[N].cve_type_description
    string    **参数解释**:
    cve漏洞类型的描述信息
    **取值范围**:
    字符长度0-4096
  data_list.[N].cve_level
    string    **参数解释**:
    cve危险程度
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
  data_list.[N].cvss
    number    **参数解释**:
    漏洞分值
    **取值范围**:
    最小值0，最大值10
  data_list.[N].cvss_version
    string    **参数解释**:
    cvss评分版本
    **取值范围**:
    字符长度0-32
  data_list.[N].description
    string    **参数解释**:
    漏洞描述
    **取值范围**:
    字符长度0-1024
  data_list.[N].public_time
    integer    **参数解释**:
    披露时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].cnvd_id
    string    **参数解释**:
    cnvd编号
    **取值范围**:
    字符长度0-32
  data_list.[N].cnnvd_id
    string    **参数解释**:
    cnnvd编号
    **取值范围**:
    字符长度0-32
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cnnvd_id": "CNNVD-202304-1201",
      "cve_id": "CVE-2023-2004",
      "cve_level": "Medium",
      "cve_name": "FreeType 安全缺陷漏洞",
      "cve_solution": "正式修复方案:\n1. 修复步骤：\n   由于该CVE编号已撤回，具体漏洞细节和修复方案可能不可用。建议定期检查FreeType官方网站和相关安全公告，以获取最新的安全更新和补丁信息。如果FreeType发布了针对该漏洞的补丁，请按照以下步骤进行修复：\n\n   a. 访问FreeType官方网站或安全公告页面，下载最新的补丁或更新。\n   b. 按照官方提供的安装说明，应用补丁或更新到您的FreeType库。\n   c. 重新编译和部署相关应用程序，确保使用了修补后的FreeType库。\n\n2. 预防措施：\n   为了防止类似漏洞在未来发生，建议采取以下最佳实践：\n\n   a. 定期监控FreeType和其他依赖库的安全公告，及时应用安全补丁。\n   b. 使用自动化工具定期扫描项目依赖库中的已知漏洞。\n   c. 在开发过程中严格遵循安全编码规范，避免引入常见的安全漏洞。\n   d. 对于关键系统，考虑使用多层防御策略，如入侵检测系统和应用防火墙，以增加额外的安全层。\n\n重启服务，重启系统，无需重启\n\n",
      "cve_type": "安全缺陷",
      "cve_type_description": "安全缺陷即因编码缺陷或者配置问题导致引发软件程序或者硬件设备出现安全风险问题。安全缺陷是所有漏洞类型的统称，即所有的漏洞类型都可以叫安全缺陷。",
      "cvss": 4.4,
      "cvss_vector": "CVSS:3.0/AV:L/AC:L/PR:L/UI:N/S:U/C:N/I:L/A:L",
      "cvss_version": "3.0",
      "description": "FreeType是一款使用C语言编写的开源字体渲染库。\r\n该CVE编号已撤回。",
      "hosts_num": {
        "common": 1,
        "important": 0,
        "test": 0
      },
      "public_time": 1681476566000
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
