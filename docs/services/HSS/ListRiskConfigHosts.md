# ListRiskConfigHosts

查询指定安全配置项的受影响服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/risk-config/{{check_name}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    required    string    path    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --standard
    required    string    query    **参数解释**:
    标准类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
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
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
```

## 请求示例

1. 执行 `hcloud HSS ListRiskConfigHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRiskConfigHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "standard": "value"
  }
}
```

```bash
hcloud HSS ListRiskConfigHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    受配置检测影响的服务器数据总量
    **取值范围**:
    不涉及
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    不涉及
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    不涉及
  data_list.[N].host_public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    不涉及
  data_list.[N].host_private_ip
    string    **参数解释**:
    服务器私网IP
    **取值范围**:
    不涉及
  data_list.[N].scan_time
    integer    **参数解释**:
    扫描时间(ms)
    **取值范围**:
    不涉及
  data_list.[N].failed_num
    integer    **参数解释**:
    风险项数量
    **取值范围**:
    不涉及
  data_list.[N].passed_num
    integer    **参数解释**:
    通过项数量
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "failed_num": 6,
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "zhangxiaodong2",
      "host_private_ip": "192.168.0.129",
      "host_public_ip": "*.*.*.10",
      "passed_num": 10,
      "scan_time": 1661716860935
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
