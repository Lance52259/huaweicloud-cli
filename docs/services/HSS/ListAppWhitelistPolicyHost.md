# ListAppWhitelistPolicyHost

查询进程白名单策略关联主机列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/host`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --apply_status
    optional    boolean    query    **策略学习状态**：
    策略应用状态
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**：
    资产重要性
    **约束限制**：
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    **默认取值**：
    无
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --learning_status
    optional    string    query    **策略学习状态**：
    策略学习状态
    **约束限制**:
    不涉及
    **取值范围**:
    - effecting：学习完成，策略生效
    - learned：学习完成，待确认
    - learning：学习中
    - pause：暂停
    - abnormal：学习异常
    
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
  --policy_id
    optional    string    query    策略ID
  --policy_name
    optional    string    query    策略名称
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
```

## 请求示例

1. 执行 `hcloud HSS ListAppWhitelistPolicyHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAppWhitelistPolicyHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apply_status": true,
    "asset_value": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "learning_status": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "policy_name": "value",
    "private_ip": "value",
    "public_ip": "value"
  }
}
```

```bash
hcloud HSS ListAppWhitelistPolicyHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].event_num
    integer    **参数解释**:
    主机发生事件数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].learning_status
    string    **参数解释**：
    学习状态
    **约束限制**:
    不涉及
    **取值范围**:
    - effecting：学习完成，策略生效
    - learned：学习完成，待确认
    - learning：学习中
    - pause：暂停
    - abnormal：学习异常
    **默认取值**:
    不涉及
  data_list.[N].apply_status
    boolean    **参数解释**：
    是否应用
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].intercept
    boolean    是否开启阻断
  data_list.[N].policy_id
    string    策略ID
  data_list.[N].policy_type
    string    策略类型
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
      "apply_status": true,
      "asset_value": "important",
      "event_num": 10,
      "host_id": "bdcb6303b37c613427****73e0024864019eaf982f30c9384db",
      "host_name": "host name",
      "intercept": true,
      "learning_status": "effecting",
      "os_type": "Linux",
      "policy_id": "policy id",
      "policy_name": "policy name",
      "policy_type": "block",
      "private_ip": "127.0.0.1",
      "public_ip": "127.0.0.1"
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
