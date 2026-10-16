# ShowCmsVulDetail

查询webcms漏洞基本信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/cms-detail`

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

1. 执行 `hcloud HSS ShowCmsVulDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowCmsVulDetail --skeleton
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
hcloud HSS ShowCmsVulDetail --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞补丁编号
    **取值范围**:
    字符长度0-256
  data_list.[N].app
    string    **参数解释**:
    软件名称
    **取值范围**:
    字符长度0-32
  data_list.[N].name_zh
    string    **参数解释**:
    中文名称
    **取值范围**:
    字符长度0-128
  data_list.[N].name_en
    string    **参数解释**:
    英文名称
    **取值范围**:
    字符长度0-128
  data_list.[N].public_time
    integer    **参数解释**:
    披露时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].vulLabel_zh
    string    **参数解释**:
    漏洞标签中文名称
    **取值范围**:
    字符长度0-64
  data_list.[N].vulLabel_en
    string    **参数解释**:
    漏洞标签英文名称
    **取值范围**:
    字符长度0-64
  data_list.[N].repair_necessity
    integer    **参数解释**:
    修复必要性
    **取值范围**:
    - 1：高
    - 2：中
    - 3：低
  data_list.[N].severity_level
    string    **参数解释**:
    修复必要性
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：紧急
  data_list.[N].description_zh
    string    **参数解释**:
    cve漏洞中文描述
    **取值范围**:
    字符长度0-1024
  data_list.[N].description_en
    string    **参数解释**:
    cve漏洞英文描述
    **取值范围**:
    字符长度0-1024
  data_list.[N].solution_zh
    string    **参数解释**:
    cve漏洞中文修复建议
    **取值范围**:
    字符长度0-1024
  data_list.[N].solution_en
    string    **参数解释**:
    cve漏洞英文修复建议
    **取值范围**:
    字符长度0-1024
  data_list.[N].cve_id
    string    **参数解释**:
    漏洞编号
    **取值范围**:
    字符长度0-255
  data_list.[N].cve_score
    number    **参数解释**:
    cve分数
    **取值范围**:
    最小值0，最大值10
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
  data_list.[N].bugtraq_id
    string    **参数解释**:
    bugtraq编号
    **取值范围**:
    字符长度0-32
  data_list.[N].suffix_path
    string    **参数解释**:
    后缀路径
    **取值范围**:
    字符长度0-128
  data_list.[N].md5
    string    **参数解释**:
    md5
    **取值范围**:
    字符长度0-32
  data_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].update_time
    integer    **参数解释**:
    更新时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].tags_zh
    string    **参数解释**:
    漏洞标签中文名称
    **取值范围**:
    字符长度0-64
  data_list.[N].tags_en
    string    **参数解释**:
    漏洞标签英文名称
    **取值范围**:
    字符长度0-64
  data_list.[N].patch_url
    string    **参数解释**:
    补丁地址
    **取值范围**:
    字符长度0-512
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app": "drupal",
      "bugtraq_id": "12345",
      "cnnvd_id": "CNNVD-202011-1691",
      "cnvd_id": "",
      "create_time": 1648437102326,
      "cve_affect": "GetShell",
      "cve_affect_description": "GetShell即攻击者通过上传可执行木马文件，可以完全控制主机系统。",
      "cve_id": "CVE-2020-28948",
      "cve_level": "Medium",
      "cve_name": "Php Archive Tar 未授权 反序列化漏洞",
      "cve_score": 6.8,
      "cve_solution": "正式修复方案:\\n针对此安全漏洞，官方已发布了一个修复补丁。请立即访问链接 [https://github.com/pear/Archive_Tar/issues/33] 进行下载和安装。此补丁旨在解决特定的安全问题，确保系统的安全性和稳定性。安装前，请确保备份所有关键数据，并按照官方指南进行操作。安装后，进行全面测试以验证漏洞已被彻底修复，并确保系统其他功能正常运行。\\n\\n临时修复方案:\\n\\n设置Drupal禁止用户上传如.tar、.tar.gz、.bz2、.tlz等格式的压缩包，强烈建议升级到最新版本的Drupal。参考正式防护方案。\\n",
      "cve_type": "反序列化",
      "cve_type_description": "程序在未充分验证所反序列化的数据是否为信任的、安全的对象的情况下，反序列化了不受信任的数据，导致产生意外的结果。",
      "cvss": 7.8,
      "cvss_vector": "CVSS:3.1/AV:L/AC:L/PR:N/UI:R/S:U/C:H/I:H/A:H",
      "cvss_version": "3.1",
      "description": "Pear Archive_Tar是Pear（PEAR）团队的一个基于Php的可以对tar包进行创建、提取等操作的软件。\\nArchive_Tar 1.4.10版本及之前版本存在安全漏洞，该漏洞允许反序列化攻击，因为phar：被阻塞而phar：没有被阻塞。",
      "description_en": "Archive_Tar through 1.4.10 allows an unserialization attack because phar, is blocked but PHAR, is not blocked.",
      "description_zh": "Pear Archive_Tar是Pear（PEAR）团队的一个基于Php的可以对tar包进行创建、提取等操作的软件。Archive_Tar 1.4.10版本及之前版本存在安全漏洞，该漏洞允许反序列化攻击，因为phar:被阻塞而phar:没有被阻塞。",
      "hosts_num": {
        "common": 1,
        "important": 0,
        "test": 0
      },
      "md5": "d41d8cd98f00b204e9800998ecf8427e",
      "name_en": "Deserialization of Untrusted Data vulnerability in drupal",
      "name_zh": "drupal反序列化不受信任的数据漏洞",
      "patch_url": "https://example.com/patch",
      "public_time": 1745311451000,
      "repair_necessity": 2,
      "severity_level": "Medium",
      "solution_en": "Install the latest version, If you are using Drupal 9.0, update to Drupal 9.0.9 If you are using Drupal 8.9, update to Drupa 8.9.10 If you are using Drupal 8.8 or earlier, update to Drupal 8.8.12 If you are using Drupal 7, update to Drupal 7.75 Downloa link, https://www.drupal.org/project/drupal/releases",
      "solution_zh": "安装最新版本： 如果使用的是Drupal 9.0，请升级至9.0.9或以上版本； 如果使用的是Drupal 8.9，请升级至8.9.10或以上版本； 如果使用的是Drupal 8.8，请升级至8.8.12或以上版本； 如果使用的是Drupal 7，请升级至7.75或以上版本。 下载链接：https://www.drupal.org/project/drupal/releases",
      "suffix_path": "/abc/abc.txt",
      "tags_en": "Exploited In The Wild,Exploit Disclosed,POC Disclosed",
      "tags_zh": "在野利用,EXP公开,POC公开",
      "update_time": 1648437102326,
      "vulLabel_en": "label",
      "vulLabel_zh": "标签",
      "vul_id": "HCVD-WEBCMS-2025-111111"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
