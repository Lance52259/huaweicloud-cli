# ListImageVulnerabilities

查询镜像的漏洞信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{image_id}}/vulnerabilities`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_name
    required    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：私有镜像仓库
    - shared_image：共享镜像仓库
    - instance_image：企业镜像
    - cicd：cicd镜像
    - harbor：Harbor仓库镜像
    - jfrog：Jfrog仓库镜像
    
    **默认取值**:
    不涉及
  --namespace
    required    string    query    **参数解释**：
    组织名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --tag_name
    required    string    query    **参数解释**:
    镜像版本名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --app_name
    optional    string    query    **参数解释**:
    软件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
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
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --instance_id
    optional    string    query    **参数解释**：
    企业仓库实例ID，SWR企业版可以使用该参数
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-128位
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
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --repair_necessity
    optional    string    query    **参数解释**:
    危险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - immediate_repair：高危
    - delay_repair：中危
    - not_needed_repair：低危
    
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - app_vul：应用漏洞
    
    **默认取值**:
    不涉及
  --vul_id
    optional    string    query    **参数解释**:
    漏洞ID（支持模糊查询）
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListImageVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageVulnerabilities --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "image_name": "value",
    "image_type": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "repair_necessity": "value",
    "tag_name": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListImageVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    漏洞ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].repair_necessity
    string    **参数解释**:
    修复紧急度
    **取值范围**:
    - immediate_repair：紧急修复
    - delay_repair：延迟修复
    - not_needed_repair：无需修复
  data_list.[N].description
    string    **参数解释**:
    漏洞描述
    **取值范围**:
    字符长度0-4096位
  data_list.[N].position
    string    **参数解释**:
    漏洞位置
    **取值范围**:
    字符长度0-512位
  data_list.[N].app_name
    string    **参数解释**:
    软件名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].app_path
    string    **参数解释**:
    软件路径
    **取值范围**:
    字符长度0-512位
  data_list.[N].version
    string    **参数解释**:
    软件版本
    **取值范围**:
    字符长度0-128位
  data_list.[N].solution
    string    **参数解释**:
    修复建议
    **取值范围**:
    字符长度0-4096位
  data_list.[N].url
    string    **参数解释**:
    URL
    **取值范围**:
    字符长度0-2048位
  data_list.[N].data_list.[N].cve_id
    string    **参数解释**:
    CVE id
    **取值范围**:
    字符长度0-64位
  data_list.[N].data_list.[N].cvss_score
    number    **参数解释**:
    CVSS分数
    **取值范围**:
    最小值0，最大值10
  data_list.[N].data_list.[N].publish_time
    integer    **参数解释**:
    CVE公布时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].data_list.[N].description
    string    **参数解释**:
    CVE描述
    **取值范围**:
    字符长度0-4096位
  data_list.[N].status
    string    **参数解释**:
    漏洞状态
    **取值范围**:
    字符长度0-64位
  data_list.[N].severity_level
    string    **参数解释**:
    危险程度
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：危急
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "xz-lib",
      "description": "online",
      "position": "sha256:74ddd0ec08fa43dXXXX",
      "repair_necessity": "delay_repair",
      "solution": "To upgrade the affected software",
      "url": "https://access.redhat.com/errata/RHSAXXX",
      "version": "5.2.4-3.el8",
      "vul_id": "RHSA-2022:49XX"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
