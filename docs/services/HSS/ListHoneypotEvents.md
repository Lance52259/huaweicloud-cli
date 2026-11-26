# ListHoneypotEvents

查询蜜罐事件列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/honeypot/events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --begin_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    需小于等于end_time，未传end_time时默认查询至当前时间
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
    **默认取值**:
    不涉及
  --end_time
    optional    integer    query    **参数解释**:
    结束时间，13位时间戳
    **约束限制**:
    需大于等于begin_time，未传begin_time时默认从时间戳0开始查询
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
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
  --host_id
    optional    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --last_days
    optional    integer    query    **参数解释**:
    查询时间范围天数
    **约束限制**:
    与begin_time、end_time互斥，不可同时传参，优先按last_days筛选
    **取值范围**:
    最小值1，最大值90（支持查询近90天内任务）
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
  --severity
    optional    string    query    威胁等级，包含如下:
      - Security：安全
      - Low：低危
      - Medium：中危
      - High：高危
      - Critical：危急
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListHoneypotEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHoneypotEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severity": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListHoneypotEvents --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_id
    string    **参数解释**:
    服务器的唯一标识ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **取值范围**:
    字符长度1-64位
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私有IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**:
    服务器弹性IP地址
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
  data_list.[N].severity
    string    **参数解释**：
    威胁等级
    **取值范围**：
    - Security：安全
    - Low: 低危
    - Medium: 中危
    - High: 高危
    - Critical: 危急
  data_list.[N].attack_ip
    string    **参数解释**:
    攻击源IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].attack_num
    integer    **参数解释**:
    攻击次数
    **取值范围**:
    最小值0，最大值2147483547
  data_list.[N].attack_last_time
    integer    **参数解释**:
    最近攻击时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].attack_start_time
    integer    **参数解释**:
    攻击开始时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].device_fingerprint
    string    **参数解释**:
    设备指纹
    **取值范围**:
    字符长度1-512位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
      "attack_ip": "203.0.113.1",
      "attack_last_time": 1615564800000,
      "attack_num": 10,
      "attack_start_time": 1615478400000,
      "device_fingerprint": "xxx",
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "test-host",
      "private_ip": "192.168.1.1",
      "public_ip": "10.1.1.1",
      "severity": "High"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
