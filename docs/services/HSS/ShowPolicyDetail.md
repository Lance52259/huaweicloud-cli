# ShowPolicyDetail

查询策略详情

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/policy/{{policy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**:
    策略ID
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-64位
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

```bash
hcloud HSS ShowPolicyDetail --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    **参数解释**：
    功能类别
    **取值范围**：
    字符长度1-128位
  content
    string    **参数解释**：
    策略内容
    **取值范围**：
    字符长度0-4096位
  description
    string    **参数解释**：
    策略描述
    **取值范围**：
    字符长度0-1024位
  enabled
    boolean    **参数解释**：
    策略是否开启
    **取值范围**：
    - true：开启
    - false：关闭
  name
    string    **参数解释**：
    策略名
    **取值范围**：
    字符长度1-256位
  support_os
    string    **参数解释**：
    策略支持的主机种类
    **取值范围**:
    - Linux：Linux操作系统
    - Windows：Windows操作系统
  policy_id
    string    **参数解释**：
    策略Id
    **取值范围**：
    字符长度1-128位
  feature_name
    string    **参数解释**：
    特性名
    **取值范围**：
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "Asset",
  "content": "{\"max_mem\":300,\"white_cmd\":[{\"full_path\":\"''‘,jh,jh,\",\"reg_cmd\":\"j,jh,\"},{\"full_path\":\"''‘,jh,jh,\",\"reg_cmd\":\"j,jh,\"},{\"full_path\":\"ping\",\"reg_cmd\":\"^ping test.com$\"}],\"write_log\":false,\"danger_cmd\":[\"strace\",\"rz\",\"tcpdump\",\"nmap\",\"nc\",\"ncat\",\"sz\",\"gcc\",\"make\",\"insmod\",\"ping\",\"curl\"],\"tenant_log\":false,\"get_netinfo\":true,\"report_full_task\":{\"task_condition\":{\"type\":\"fixed_interval\",\"interval\":3600}},\"container_enabled\":true,\"upload_process_die\":false,\"up_all_process_info\":10}",
  "description": "",
  "enabled": false,
  "feature_name": "assetmanage_collect",
  "name": "资产发现",
  "policy_id": "99886720-a375-49f7-9292-c7bcf3938ad4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
