# ShowInstanceArtifact

获取制品版本详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    required    string    path    制品名称
  --with_scan_overview
    optional    boolean    query    是否返回制品扫描摘要
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ShowInstanceArtifact --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ShowInstanceArtifact --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  },
  "query": {
    "with_scan_overview": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ShowInstanceArtifact --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  digest
    string    制品摘要
  id
    integer    制品ID
  repository_id
    integer    仓库ID
  repository_name
    string    仓库名称
  type
    string    制品类型
  namespace_id
    integer    命名空间ID
  media_type
    string    制品MIME类型
  manifest_media_type
    string    制品元数据MIME类型
  pull_time
    string    最近一次拉取时间
  push_time
    string    最近一次上传时间
  size
    integer    制品大小，单位：Byte
  tags.[N].id
    integer    Tag ID
  tags.[N].repository_id
    integer    制品仓库ID
  tags.[N].artifact_id
    integer    制品版本ID
  tags.[N].name
    string    tag名称
  tags.[N].push_time
    string    tag的上传时间
  tags.[N].pull_time
    string    tag的下载时间
  extra_attrs.{*}
    object    制品的一些额外属性，比如制品的构建时间(created)、支持的操作系统(os)、支持CPU架构(architecture)等信息。
  references.[N].parent_id
    integer    父制品的ID。
  references.[N].child_id
    integer    子制品的ID。
  references.[N].child_digest
    string    子制品的digest。
  references.[N].platform.architecture
    string    制品适用的CPU架构。
  references.[N].platform.os
    string    制品适用的操作系统。
  references.[N].platform.os.version
    string    制品适用的操作系统版本。
  references.[N].platform.os.features.[N]
    array<string>    制品适用的操作系统特性。
  references.[N].platform.variant
    string    同一系列 CPU 下的细分型号，例如 Intel i5-13400、i5-13600 属于同代不同 variant。
  scan_overview.{*}.report_id
    string    报告ID
  scan_overview.{*}.scan_status
    string    制品扫描状态，Pending(扫描等待中)、Running(扫描中)、Error(扫描失败)、Success(扫描成功)
  scan_overview.{*}.severity
    string    制品扫描报告的总体严重程度，None(无评分), Low(低危), Medium(中危), High(高危), Critical(严重), Security(安全)
  scan_overview.{*}.duration
    integer    生成报告所花费的秒数时间
  scan_overview.{*}.summary.total
    integer    发现的漏洞总数
  scan_overview.{*}.summary.fixable
    integer    可修复漏洞的数量
  scan_overview.{*}.summary.summary.{*}
    integer    不同级别的漏洞数量
  scan_overview.{*}.start_time
    string    生成报告的扫描进程的开始时间
  scan_overview.{*}.end_time
    string    生成报告的扫描进程的结束时间
  scan_overview.{*}.complete_percent
    integer    扫描的完成百分比，该值介于0和100之间
  scan_overview.{*}.scanner.name
    string    扫描器的名称
  scan_overview.{*}.scanner.vendor
    string    扫描器的提供商
  scan_overview.{*}.scanner.version
    string    扫描器的版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "digest": "sha256:d086845138397686ea70e11f069031370534dcc1617d02ae9b501504f91af50a",
  "id": 448,
  "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
  "media_type": "application/vnd.docker.container.image.v1+json",
  "namespace_id": 1,
  "pull_time": "2022-11-12T00:53:48.696Z",
  "push_time": "2022-11-03T10:20:23.753Z",
  "repository_id": 49,
  "repository_name": "namespace/repo-name",
  "scan_overview": {
    "application/vnd.security.vulnerability.report; version=1.1": {
      "duration": 10,
      "report_id": "12345",
      "scan_status": "Success",
      "severity": "High",
      "summary": {
        "fixable": 3,
        "total": 5
      }
    }
  },
  "size": 127999644,
  "tags": [
    {
      "artifact_id": 448,
      "id": 352,
      "name": "v1.0.3.test1",
      "pull_time": "2022-11-12T00:53:48.696Z",
      "push_time": "2022-11-03T10:20:23.870Z",
      "repository_id": 49
    }
  ],
  "type": "IMAGE"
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
