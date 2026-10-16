# ListHostResults

获取主机漏洞扫描结果

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/hostscan/hosts/{{host_id}}/sys-vulns`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    主机ID
  --scan_id
    required    string    query    扫描ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector ListHostResults/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector ListHostResults/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "scan_id": "value"
  }
}
```

```bash
hcloud CodeArtsInspector ListHostResults/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    主机漏洞总数
  items.[N].type
    string    漏洞类型
  items.[N].port
    string    扫描端口号
  items.[N].title
    string    漏洞标题
  items.[N].sa_id
    string    漏洞公告ID
  items.[N].vuln_id
    string    漏洞ID
  items.[N].severity
    string    漏洞风险等级:
      * high - 高风险
      * medium - 中风险
      * low - 低风险
      * hint - 提示
  items.[N].topic
    string    漏洞摘要
  items.[N].description
    string    漏洞描述
  items.[N].solution
    string    漏洞提示建议
  items.[N].fix_advisory
    string    漏洞修复建议
  items.[N].fix_cmd
    string    漏洞修复指令
  items.[N].cve_list.[N].id
    string    CVE漏洞ID
  items.[N].cve_list.[N].link
    string    CVE漏洞链接
  items.[N].ref_link_list.[N]
    array<string>    参考信息链接列表
  items.[N].component_list.[N].componentName
    string    内容名称
  items.[N].component_list.[N].componentInstallVersion
    string    安装版本
  items.[N].component_list.[N].componentFixedVersion
    string    已经修复版本
  items.[N].vul_detect_result
    string    检查结果
  items.[N].cvss_score
    string    CVSS分数信息
  items.[N].cvss_version
    string    CVSS版本信息
  items.[N].cvss_vector
    string    CVSS向量信息
  items.[N].is_ignore
    boolean    是否误报
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "cve_list": [
        {
          "id": "CVE-2021-44228",
          "link": ""
        }
      ],
      "cvss_score": "9.3",
      "cvss_vector": "AV:N/AC:M/Au:N/C:C/I:C/A:C",
      "cvss_version": "",
      "description": "Apache Log4j2 2.0-beta9 through 2.15.0 (excluding security releases 2.12.2, 2.12.3) JNDI features used in configuration, log messages, and parameters do not protect against attacker controlled LDAP and other JNDI related endpoints. \\nAn attacker who can control log messages or log message parameters can execute arbitrary code loaded from LDAP servers when message lookup substitution is enabled.\\nhttps://www.huaweicloud.com/notice/2021/20211210001621800.html\\n",
      "fix_advisory": "Update log4j to 2.12.2, 2.16.0 or later. Ask application vendor for a fix.\\nPlease refer to https://www.huaweicloud.com/notice/2021/20211210001621800.html",
      "is_ignore": false,
      "port": "general-tcp",
      "ref_link_list": [
        ""
      ],
      "sa_id": "Apache Log4j2 Remote Code Execution Vulnerability",
      "severity": "high",
      "title": "Apache Log4j2 Remote Code Execution Vulnerability",
      "topic": "Apache Log4j2 Remote Code Execution Vulnerability",
      "type": "protocolvuln",
      "vul_detect_result": "/var/lib/docker/overlay2/54e1e225d711d77afc0e8cf6fa3dda0274c56659b21d214715ee53f18565789f/diff/root/sdkrend/log4j-core-2.8.2.jar\\n",
      "vuln_id": "1.3.6.1.4.1.25623.1.0.301012-general-tcp"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
