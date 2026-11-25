# ListLocalImageVul

查询本地镜像的漏洞信息

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/local/vuls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    optional    string    query    **参数解释**:
    软件名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
    包含如下:
      - unhandled：未处理
      - handled：已处理
    
    **默认取值**:
    不涉及
  --image_id
    optional    string    query    **参数解释**:
    镜像ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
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
    修复紧急度
    **约束限制**:
    不涉及
    **取值范围**:
    - immediate_repair：紧急修复
    - delay_repair：延迟修复
    - not_needed_repair：无需修复
    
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
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListLocalImageVul --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListLocalImageVul --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "image_id": "value",
    "limit": 1,
    "offset": 1,
    "repair_necessity": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListLocalImageVul --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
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
      "app_name": "test",
      "app_path": "/usr/bin/test",
      "data_list": [
        {
          "cve_id": "CVE-2021-12345",
          "cvss_score": 7.5,
          "description": "CVE描述",
          "publish_time": 1615564800000
        }
      ],
      "description": "漏洞描述",
      "position": "/usr/bin/test",
      "repair_necessity": "immediate_repair",
      "severity_level": "High",
      "solution": "升级到最新版本",
      "status": "unhandled",
      "version": 1,
      "vul_id": "CVE-2021-12345",
      "vul_name": "漏洞名称"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
