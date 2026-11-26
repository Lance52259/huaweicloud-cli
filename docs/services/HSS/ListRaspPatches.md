# ListRaspPatches

查询虚拟补丁列表：查询已导入的虚拟补丁信息，包含补丁名称、漏洞ID、CVE编号、目标组件、影响版本、补丁版本、漏洞说明等。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/patches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chk_feature_id
    optional    integer    query    **参数解释**:
    特征检查项ID
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值999999999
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
  --patch_name
    optional    string    query    **参数解释**:
    补丁名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListRaspPatches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRaspPatches --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "chk_feature_id": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "patch_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListRaspPatches --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].chk_feature_id
    integer    **参数解释**:
    特征检查项ID
    **取值范围**:
    最小值0，最大值2097152
  data_list.[N].patch_name
    string    **参数解释**:
    补丁名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-512位
  data_list.[N].cve_list.[N].cve_id
    string    **参数解释**:
    CVE编号
    **取值范围**:
    字符长度0-64位
  data_list.[N].cve_list.[N].cvss
    number    **参数解释**:
    CVSS评分
    **取值范围**:
    最小值0，最大值10
  data_list.[N].artifact
    string    **参数解释**:
    目标组件
    **取值范围**:
    字符长度0-128位
  data_list.[N].vuln_version
    string    **参数解释**:
    影响版本
    **取值范围**:
    字符长度0-128位
  data_list.[N].plugin_version
    string    **参数解释**:
    补丁版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].description
    string    **参数解释**:
    漏洞说明
    **取值范围**:
    字符长度0-512位
  data_list.[N].optional_protective_action
    integer    **参数解释**:
    可选防护动作
    **取值范围**:
    最小值1，最大值3
  data_list.[N].protective_action
    integer    **参数解释**:
    防护动作
    **取值范围**:
    最小值1，最大值2
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "artifact": "test-component",
      "chk_feature_id": 1001,
      "cve_list": [
        {
          "cve_id": "CVE-2026-0001",
          "cvss": 7.5
        }
      ],
      "description": "测试补丁描述",
      "optional_protective_action": 1,
      "patch_name": "VR-2026",
      "plugin_version": 1,
      "protective_action": 1,
      "vul_id": "VR-2026",
      "vul_name": "测试漏洞",
      "vuln_version": "1.0.0"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
