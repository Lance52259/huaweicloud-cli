# ListHandleAffectBaseline

查询基线检查执行操作时影响的范围。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/check-rule/handle-affect-baseline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --action
    required    string    body    **参数解释**
    基线检查执行的操作
    **约束限制**
    不涉及
    **取值范围**
    - add_to_whitelist: 加白名单
    - ignore          : 忽略
    - unignore        : 取消忽略
    - fix             : 修复
    - verify          : 验证
    **默认取值**
    不涉及
  --handle_status
    required    string    body    **参数解释**
    当前检查项的状态
    **约束限制**
    不涉及
    **取值范围**
    - unhandled : 未处理
    - fix-failed: 修复失败
    - fixing    : 修复中
    - verifying : 验证中
    - ignored   : 忽略
    - safe      : 安全
    **默认取值**
    不涉及
  --check_rule_list.[N].check_name
    optional    string    body    **参数解释**
    基线检查的名称
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
  --check_rule_list.[N].check_rule_id
    optional    string    body    **参数解释**
    检查项id
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
  --check_rule_list.[N].standard
    optional    string    body    **参数解释**
    基线检查标准类型
    **约束限制**
    不涉及
    **取值范围**
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard : 通用安全标准
    **默认取值**
    不涉及
  --host_id
    optional    string    body    **参数解释**
    主机id，没有该字段则代表该检查项影响的部分主机
    **约束限制**
    不涉及
    **取值范围**
    字符长度1-256位
    **默认取值**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListHandleAffectBaseline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHandleAffectBaseline --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "add_to_whitelist",
    "check_rule_list": [
      {
        "check_name": "SSH",
        "check_rule_id": "1.1",
        "standard": "cn_standard"
      }
    ],
    "handle_status": "unhandled",
    "host_id": "40371a5d-11df-30fc-80fb-a7b61715cd92"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListHandleAffectBaseline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_rule_num
    integer    **参数解释**
    该操作影响的范围的总数
    **取值范围**
    取值0-5000
  rule_num
    integer    **参数解释**
    该操作影响的检查项数
    **取值范围**
    取值0-5000
  host_num
    integer    **参数解释**
    该操作影响的主机数
    **取值范围**
    取值0-5000
  data_list.[N].host_id
    string    **参数解释**
    主机id
    **取值范围**
    字符长度1-256位
  data_list.[N].host_name
    string    **参数解释**
    服务器名称
    **取值范围**
    字符长度1-64位
  data_list.[N].public_ip
    string    **参数解释**
    服务器公网ip
    **取值范围**
    字符长度0-128位
  data_list.[N].private_ip
    string    **参数解释**
    服务器私网ip
    **取值范围**
    字符长度0-2048位
  data_list.[N].asset_value
    string    **参数解释**
    资产重要性，包含如下3种
    **取值范围**
    - important ：重要资产
    - common    ：一般资产
    - test      ：测试资产
  data_list.[N].check_type
    string    **参数解释**
    基线检查的基线名称
    **取值范围**
    字符长度0-255位
  data_list.[N].standard
    string    **参数解释**
    标准类型，包含如下3种
    **取值范围**
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard : 通用安全标准
  data_list.[N].tag
    string    **参数解释**
    基线检查中检查项的检查类型
    **取值范围**
    字符长度0-128位
  data_list.[N].check_rule_name
    string    **参数解释**
    基线检查中检查项的名称
    **取值范围**
    字符长度0-2048位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "check_rule_name": "规则：需限制/etc/ssh/sshd_config的访问权限",
      "check_type": "SSH",
      "host_id": "40371a5d-11df-30fc-80fb-a7b61715cd92",
      "host_name": "DESKTOP-Q3H4UP1",
      "private_ip": "192.168.10.5",
      "public_ip": "10.122.112.21",
      "standard": "hw_standard",
      "tag": "访问控制"
    }
  ],
  "host_num": 2,
  "rule_num": 2,
  "total_rule_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
