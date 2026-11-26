# ShowVulIndividualStatistics

根据统计类型列表查询漏洞的指定统计数据，支持查询多种漏洞统计指标。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/individual-statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --statistics_types
    required    array<string>    query    **参数解释**:
    需要查询的漏洞统计数据类型列表，多个类型以逗号分隔。
    **约束限制**:
    必填
    **取值范围**:
    - need_urgent_repair_num：需要紧急修复的漏洞数量
    - unhandled_num：未完成修复的漏洞数量
    - existed_vul_host_num：存在漏洞的服务器数量
    - today_handled_num：今日处理的漏洞数量
    - all_handled_num：累计处理的漏洞数量
    - vul_library_info：漏洞库统计数据
    - linux_vul_unhandled_num：未处置的Linux漏洞数量
    - windows_vul_unhandled_num：未处置的Windows漏洞数量
    - web_cms_vul_unhandled_num：未处置的Web CMS漏洞数量
    - app_vul_unhandled_num：未处置的应用漏洞数量
    - urgent_vul_unhandled_num：未处置的应急漏洞数量
    - max_vul_handle_num：单次最大可处置的漏洞数量
    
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowVulIndividualStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowVulIndividualStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "statistics_types": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowVulIndividualStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  need_urgent_repair_num
    integer    **参数解释**:
    需要紧急修复的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  unhandled_num
    integer    **参数解释**:
    未完成修复的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  existed_vul_host_num
    integer    **参数解释**:
    存在漏洞的服务器数量
    **取值范围**:
    最小值0，最大值2147483647
  today_handled_num
    integer    **参数解释**:
    今日处理的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  all_handled_num
    integer    **参数解释**:
    累计处理的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  vul_library_supported_num
    integer    **参数解释**:
    漏洞库已支持漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  vul_library_update_time
    integer    **参数解释**:
    漏洞库更新时间，Unix时间戳格式，单位为毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  linux_vul_unhandled_num
    integer    **参数解释**:
    未处置的Linux漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  windows_vul_unhandled_num
    integer    **参数解释**:
    未处置的Windows漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  web_cms_vul_unhandled_num
    integer    **参数解释**:
    未处置的Web CMS漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  app_vul_unhandled_num
    integer    **参数解释**:
    未处置的应用漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  urgent_vul_unhandled_num
    integer    **参数解释**:
    未处置的应急漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  need_reboot_host_num
    integer    **参数解释**:
    修复成功待重启的主机数量
    **取值范围**:
    最小值0，最大值2147483647
  max_vul_handle_num
    integer    **参数解释**:
    单次最大可处置的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_handled_num": 100,
  "app_vul_unhandled_num": 0,
  "existed_vul_host_num": 8,
  "linux_vul_unhandled_num": 15,
  "max_vul_handle_num": 2000,
  "need_reboot_host_num": 1,
  "need_urgent_repair_num": 5,
  "today_handled_num": 3,
  "unhandled_num": 20,
  "urgent_vul_unhandled_num": 2,
  "vul_library_supported_num": 50000,
  "vul_library_update_time": 1730880418578,
  "web_cms_vul_unhandled_num": 0,
  "windows_vul_unhandled_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
