# ListAccounts

查询多账号列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/setting/account/accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    **参数解释**:
    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-2048位
    **默认取值**:
    不涉及
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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

1. 执行 `hcloud HSS ListAccounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAccounts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].account_name
    string    **参数解释**:
    账号的唯一名称，用于标识账号身份；
    **取值范围**:
    字符长度1-64位，支持字母、数字、连字符、下划线，不能以特殊字符开头或结尾
  data_list.[N].account_id
    string    **参数解释**:
    账号的唯一标识ID，用于唯一确定某个账号；
    **取值范围**:
    字符长度1-64位，符合平台账号ID命名规范（如UUID或数字组合）
  data_list.[N].organization_id
    string    **参数解释**:
    账号所属组织的唯一标识ID；
    **取值范围**:
    字符长度1-64位，符合平台组织ID命名规范
  data_list.[N].project_id
    string    **参数解释**:
    账号所属项目的唯一标识ID；
    **取值范围**:
    字符长度1-64位，符合平台项目ID命名规范；
  data_list.[N].project_name
    string    **参数解释**:
    账号所属项目的名称，用于直观标识项目；
    **取值范围**:
    字符长度1-64位，支持字母、数字、连字符、下划线及中文，无复杂度额外要求
  data_list.[N].host_num
    integer    **参数解释**:
    当前账号下已关联的主机总数量；
    **取值范围**:
    非负整数，最小值0，最大值取决于平台资源配额；单位：台
  data_list.[N].vulnerability_num
    integer    **参数解释**:
    当前账号下主机存在的漏洞风险总数量；
    **取值范围**:
    非负整数，取值范围0-2147483647；单位：个
  data_list.[N].baseline_num
    integer    **参数解释**:
    当前账号下主机基线检测未通过的风险总数量；
    **取值范围**:
    非负整数，取值范围0-2147483647；单位：个
  data_list.[N].intrusion_num
    integer    **参数解释**:
    当前账号下主机发生的安全入侵告警总数量；
    **取值范围**:
    非负整数，取值范围0-2147483647；单位：条
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "account_id": "6a321faa6e6c4a18b5bf19dd954377b5",
      "account_name": "scc_cnfw",
      "baseline_num": 77,
      "host_num": 11,
      "intrusion_num": 0,
      "organization_id": "o-jbg8sokerqszi0zdo6vvaulwdsenonxz",
      "project_id": "2349ba469daf4b7daf268bb0261d18b0",
      "project_name": "cn-north-7",
      "vulnerability_num": 0
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
