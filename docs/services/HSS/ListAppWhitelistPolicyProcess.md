# ListAppWhitelistPolicyProcess

查询进程白名单策略识别进程。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/{{policy_id}}/process`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**：
    策略ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --enterprise_project_id
    required    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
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
  --file_signer
    optional    string    query    **参数解释**：
    文件签名
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --handle_status
    optional    string    query    **参数解释**：
    确认状态
    **约束限制**:
    不涉及
    **取值范围**:
    - confirmed：已确认
    - unconfirmed：未确认
    
    **默认取值**:
    不涉及
  --os_type
    optional    string    query    **参数解释**:
    操作系统类型。
    **约束限制**:
    不涉及
    **取值范围**:
    - Linux：Linux操作系统。
    - Windows：Windows操作系统。
    
    **默认取值**:
    无
  --process_hash
    optional    string    query    **参数解释**：
    进程hash
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --process_name
    optional    string    query    **参数解释**：
    进程名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --process_path
    optional    string    query    **参数解释**：
    进程路径
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --process_status
    optional    string    query    **参数解释**：
    信任状态
    **约束限制**:
    不涉及
    **取值范围**:
    - trust：可信
    - suspicious：可疑
    - malicious：未知
    - unknown：未知
    
    **默认取值**:
    不涉及
  --process_type
    optional    string    query    **参数解释**：
    进程类型
    **约束限制**:
    不涉及
    **取值范围**:
    - system：系统程序
    - interpretive：解释类程序
    - normal：普通可执行程序
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAppWhitelistPolicyProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAppWhitelistPolicyProcess --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_signer": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "process_hash": "value",
    "process_name": "value",
    "process_path": "value",
    "process_status": "value",
    "process_type": "value"
  }
}
```

```bash
hcloud HSS ListAppWhitelistPolicyProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].process_name
    string    **参数解释**：
    进程名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_path
    string    **参数解释**：
    进程路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_hash
    string    进程hash
  data_list.[N].handle_status
    string    **参数解释**：
    处理方式
    **取值范围**:
    - confirmed：已确认
    - unconfirmed：未确认
  data_list.[N].specified_path
    string    **参数解释**：
    指定目录
    **取值范围**：
    字符长度1-512位
  data_list.[N].cmdline
    string    **参数解释**：
    进程命令行
    **约束限制**：
    不涉及
  data_list.[N].file_size
    integer    **参数解释**:
    文件大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  data_list.[N].file_signer
    string    **参数解释**：
    文件签名
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_type
    integer    **参数解释**：
    进程类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 1：系统程序
    - 2：解释类程序
    - 3：普通可执行程序
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].app_type
    string    **参数解释**：
    应用类型
    **约束限制**：
    不涉及
  data_list.[N].whitelist_count
    integer    **参数解释**:
    白名单确认次数
    **约束限制**:
    不涉及
  data_list.[N].blacklist_count
    integer    **参数解释**:
    黑名单确认次数
    **约束限制**:
    不涉及
  data_list.[N].trust_status_source
    integer    **参数解释**：
    进程可信状态
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：情报
    - 1：恶意软件
    - 2：人工确认
    - 3：自学习
    
    **默认取值**:
    不涉及
  data_list.[N].process_status
    string    **参数解释**：
    进程可信状态
    **约束限制**:
    不涉及
    **取值范围**:
    - trust：可信
    - suspicious：可疑
    - malicious：恶意
    - unknown：未知
    
    **默认取值**:
    不涉及
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_type": "",
      "blacklist_count": 2147483647,
      "cmdline": "",
      "file_signer": "222",
      "file_size": 2147483647,
      "handle_status": "confirmed",
      "os_type": "Linux",
      "process_hash": "",
      "process_name": "ssh",
      "process_path": "/bin/ssh",
      "process_status": "trust",
      "process_type": 1,
      "specified_path": "ssh",
      "trust_status_source": 1,
      "whitelist_count": 2147483647
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
