# ListSecurityCheckHostResult

查询安全体检主机结果列表，支持按主机名称、主机IP、操作系统类型、风险级别等条件筛选

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/host-results`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --os_type
    optional    string    query    **参数解释**:
    操作系统类型
    **约束限制**:
    不涉及
    **取值范围**:
    - Linux：Linux操作系统
    - Windows：Windows操作系统
    
    **默认取值**:
    不涉及
  --severity
    optional    string    query    **参数解释**:
    风险级别
    **约束限制**:
    不涉及
    **取值范围**:
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListSecurityCheckHostResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityCheckHostResult --skeleton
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
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "severity": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListSecurityCheckHostResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    服务器总数
    **取值范围**:
    最小值0，最大值2000000
  data_list.[N].host_info.host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    不涉及
  data_list.[N].host_info.host_id
    string    **参数解释**：
    服务器ID
    **取值范围**：
    不涉及
  data_list.[N].host_info.private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  data_list.[N].host_info.public_ip
    string    **参数解释**：
    公网IP地址
    **取值范围**：
    不涉及
  data_list.[N].host_info.os_type
    string    **参数解释**：
    系统类型
    **取值范围**：
    不涉及
  data_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - high：高危
    - medium：中危
    - low：低危
    - safe：安全，无风险
  data_list.[N].risk_rating
    integer    **参数解释**：
    风险评分
    **取值范围**：
    不涉及
  data_list.[N].risk_num
    integer    **参数解释**：
    风险数量
    **取值范围**：
    不涉及
  data_list.[N].scan_time
    integer    **参数解释**：
    最新检测时间
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_info": {
        "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
        "host_name": "host_name_test",
        "os_type": "Linux",
        "private_ip": "192.168.1.1",
        "public_ip": "1.1.1.1"
      },
      "risk_num": 7,
      "risk_rating": 85,
      "scan_time": 1715564800000,
      "severity": "High"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
