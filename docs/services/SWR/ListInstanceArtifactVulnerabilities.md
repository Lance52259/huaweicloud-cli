# ListInstanceArtifactVulnerabilities

获取制品扫描的漏洞信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --reference
    required    string    path    制品摘要
  --repository_name
    required    string    path    仓库名称
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceArtifactVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceArtifactVulnerabilities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  }
}
```

```bash
hcloud SWR ListInstanceArtifactVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.generated_at
    string    漏洞报告生成时间
  {*}.severity
    string    制品扫描报告的总体严重程度，None(无评分), Low(低危), Medium(中危), High(高危), Critical(严重), Security(安全)
  {*}.scanner.name
    string    扫描器的名称
  {*}.scanner.vendor
    string    扫描器的提供商
  {*}.scanner.version
    string    扫描器的版本号
  {*}.vulnerabilities.[N].id
    string    漏洞ID
  {*}.vulnerabilities.[N].package
    string    含有漏洞的软件包名称
  {*}.vulnerabilities.[N].version
    string    含有漏洞的软件包版本号
  {*}.vulnerabilities.[N].fix_version
    string    漏洞修复的软件包版本号
  {*}.vulnerabilities.[N].severity
    string    漏洞的严重程度，Low(低危), Medium(中危), High(高危), Critical(严重)
  {*}.vulnerabilities.[N].description
    string    漏洞的描述信息
  {*}.vulnerabilities.[N].links.[N]
    array<string>    漏洞的相关链接信息
  {*}.vulnerabilities.[N].artifact_digests.[N]
    array<string>    哪些镜像层包含此漏洞
  {*}.vulnerabilities.[N].preferred_cvss.score_v3
    number    漏洞的CVSS-3评分
  {*}.vulnerabilities.[N].preferred_cvss.score_v2
    number    漏洞的CVSS-2评分
  {*}.vulnerabilities.[N].preferred_cvss.vector_v3
    string    漏洞的CVSS-3攻击向量
  {*}.vulnerabilities.[N].preferred_cvss.vector_v2
    string    漏洞的CVSS-2攻击向量
  {*}.vulnerabilities.[N].cwe_ids.[N]
    array<string>    与此漏洞相关的CWE ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application/vnd.security.vulnerability.report; version=1.1": {
    "generated_at": "2025-09-12:06:44:31",
    "scanner": {
      "name": "HSS",
      "vendor": "HSS",
      "version": "v5"
    },
    "severity": "High",
    "vulnerabilities": [
      {
        "artifact_digests": [
          "sha256:a48d150ffd2faf9ea63217a7774a75cd3b4a252413810c2239d1ee257efc9e13"
        ],
        "cwe_ids": [
          ""
        ],
        "description": "Vulnerability in the Java SE, Java SE Embedded product of Oracle Java SE (component: Scripting). Supported versions that are affected are Java SE: 8u241, 11.0.6 and 14; Java SE Embedded: 8u241. Difficult to exploit vulnerability allows unauthenticated attacker with network access via multiple protocols to compromise Java SE, Java SE Embedded. Successful attacks of this vulnerability can result in unauthorized ability to cause a partial denial of service (partial DOS) of Java SE, Java SE Embedded. Note: Applies to client and server deployment of Java. This vulnerability can be exploited through sandboxed Java Web Start applications and sandboxed Java applets. It can also be exploited by supplying data to APIs in the specified Component without using sandboxed Java Web Start applications or sandboxed Java applets, such as through a web service. CVSS 3.0 Base Score 3.7 (Availability impacts). CVSS Vector: (CVSS:3.0/AV:N/AC:H/PR:N/UI:N/S:U/C:N/I:N/A:L).",
        "fix_version": "",
        "id": "CVE-2020-2755",
        "links": [
          "https://security-tracker.debian.org/tracker/DSA-4668-1"
        ],
        "package": "openjdk-8-jre",
        "preferred_cvss": {
          "score_v2": 3.7,
          "score_v3": 3.700000047683716,
          "vector_v2": "",
          "vector_v3": ""
        },
        "severity": "High",
        "version": "8u181-b13-2~deb9u1"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
