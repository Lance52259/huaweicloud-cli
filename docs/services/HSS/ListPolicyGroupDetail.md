# ListPolicyGroupDetail

查询策略组详情

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/policy/group/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**：
    策略组ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --enabled
    optional    boolean    query    **参数解释**：
    策略开启状态
    **约束限制**：
    不涉及
    **取值范围**：
    - true：开启
    - false：关闭
    
    **默认取值**：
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
hcloud HSS ListPolicyGroupDetail --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    **参数解释**：
    策略组描述
    **取值范围**：
    字符长度1-64位
  group_id
    string    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度1-128位
  group_name
    string    **参数解释**：
    策略组名称
    **取值范围**：
    字符长度1-256位
  support_version
    string    **参数解释**：
    支持的版本
    **取值范围**：
    字符长度1-64位
  support_os
    string    **参数解释**：
    支持的操作系统
    **取值范围**：
    字符长度1-64位
  data_list.[N].category
    string    **参数解释**：
    功能类别
    **取值范围**：
    字符长度1-128位
  data_list.[N].content
    string    **参数解释**：
    策略内容
    **取值范围**：
    字符长度0-4096位
  data_list.[N].description
    string    **参数解释**：
    策略描述
    **取值范围**：
    字符长度0-1024位
  data_list.[N].enabled
    boolean    **参数解释**：
    策略是否开启
    **取值范围**：
    - true：开启
    - false：关闭
  data_list.[N].name
    string    **参数解释**：
    策略名
    **取值范围**：
    字符长度1-256位
  data_list.[N].support_os
    string    **参数解释**：
    策略支持的主机种类
    **取值范围**:
    - Linux：Linux操作系统
    - Windows：Windows操作系统
  data_list.[N].policy_id
    string    **参数解释**：
    策略Id
    **取值范围**：
    字符长度1-128位
  data_list.[N].feature_name
    string    **参数解释**：
    特性名
    **取值范围**：
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "category": "HID",
      "content": "{\"max_mem\":300,\"white_cmd\":[{\"full_path\":\"'‘,jh,jh,\",\"reg_cmd\":\"j,jh,\"},{\"full_path\":\"'‘,jh,jh,\",\"reg_cmd\":\"j,jh,\"},{\"full_path\":\"ping\",\"reg_cmd\":\"^ping test.com$\"}],\"write_log\":false,\"danger_cmd\":[\"strace\",\"rz\",\"tcpdump\",\"nmap\",\"nc\",\"ncat\",\"sz\",\"gcc\",\"make\",\"insmod\",\"ping\",\"curl\"],\"tenant_log\":false,\"get_netinfo\":true,\"report_full_task\":{\"task_condition\":{\"type\":\"fixed_interval\",\"interval\":3600}},\"container_enabled\":true,\"upload_process_die\":false,\"up_all_process_info\":10}",
      "description": "",
      "enabled": true,
      "feature_name": "proc_report_feature",
      "name": "实时进程",
      "policy_id": "9acf26d5-e94c-4065-9a1e-feab2e893849",
      "support_os": "Linux"
    },
    {
      "category": "HID",
      "content": "{\"sig_lib_url\":\"https://SERVICE_ADDRESS/package/rule/rootkit/rootkit.json\",\"sig_lib_hash\":\"babf228995354bb237a2aba16573c2e514a437deef42e893efc958c81c7c1998\",\"check_interval_s\":86400,\"kernel_white_list\":[\"pongfpdn\"],\"user_check_enable\":true,\"kernel_check_enable\":true}",
      "description": "",
      "enabled": true,
      "feature_name": "rootkit_detect",
      "name": "rootkit检测",
      "policy_id": "0b244ad2-0a52-4c62-95eb-c851f6adc69a",
      "support_os": "Linux"
    }
  ],
  "description": "",
  "group_id": "58f971b1-97d3-36bd-8181-56138dbf01fe",
  "group_name": "policytest",
  "support_os": "Linux",
  "support_version": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
