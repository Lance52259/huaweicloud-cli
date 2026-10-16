# ListSpecs

查询项目支持的网关规格列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/specs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud NAT ListSpecs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  specs.[N].name
    string    规格名称。
  specs.[N].code
    string    规格编号。
  specs.[N].cbc_code
    string    规格cbc编码。
  specs.[N].rule_max
    integer    最大规则数。
  specs.[N].sess_max
    integer    最大连接数。
  specs.[N].bps_max
    integer    最大bps。
  specs.[N].pps_max
    integer    最大pps。
  specs.[N].qps_max
    integer    最大qps。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "specs": [
    {
      "bps_max": 233,
      "cbc_code": "privatenat_small",
      "code": "1",
      "name": "Small",
      "pps_max": 20000,
      "qps_max": 6000,
      "rule_max": 20,
      "sess_max": 2000
    },
    {
      "bps_max": 584,
      "cbc_code": "privatenat_medium",
      "code": "2",
      "name": "Medium",
      "pps_max": 50000,
      "qps_max": 9000,
      "rule_max": 50,
      "sess_max": 5000
    },
    {
      "bps_max": 2336,
      "cbc_code": "privatenat_large",
      "code": "3",
      "name": "Large",
      "pps_max": 200000,
      "qps_max": 10000,
      "rule_max": 200,
      "sess_max": 20000
    },
    {
      "bps_max": 5840,
      "cbc_code": "privatenat_xlarge",
      "code": "4",
      "name": "Extra-large",
      "pps_max": 500000,
      "qps_max": 10000,
      "rule_max": 500,
      "sess_max": 50000
    },
    {
      "bps_max": 58400,
      "cbc_code": "privatenat_xxlarge",
      "code": "5",
      "name": "Extra-xlarge",
      "pps_max": 5000000,
      "qps_max": 100000,
      "rule_max": 5000,
      "sess_max": 500000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
