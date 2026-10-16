# ListCustomRuleConfigs

查询自定义规则列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/custom/rule/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --rule_id
    optional    string    query    **参数解释**：
    规则ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-36位
    **默认取值**：
    不涉及
  --rule_name
    optional    string    query    **参数解释**：
    规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListCustomRuleConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCustomRuleConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "rule_id": "value",
    "rule_name": "value"
  }
}
```

```bash
hcloud HSS ListCustomRuleConfigs --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].rule_id
    string    **参数解释**：
    规则ID
    **取值范围**：
    字符长度1-36位
  data_list.[N].host_num
    integer    **参数解释**:
    防护主机数量。
    **取值范围**:
    最小值1，最大值2000000
  data_list.[N].rule_name
    string    **参数解释**：
    规则名称
    **取值范围**：
    字符长度1-64位
  data_list.[N].rule_status
    integer    **参数解释**：
    规则状态
    **取值范围**:
    - 0：停用
    - 1：启用
  data_list.[N].rule_type
    string    **参数解释**：
    规则类型
    **取值范围**：
    - black_hash：黑hash
  data_list.[N].auto_block
    integer    **参数解释**：
    是否自动阻断告警
    **取值范围**：
    - 0：不自动阻断告警
    - 1：自动阻断告警
  data_list.[N].hash_type
    string    **参数解释**：
    hash类型
    **取值范围**：
    - SHA-256：sha256sum
    - MD5：md5sum
    - SHA-1：sha1sum
  data_list.[N].is_all_host
    boolean    **参数解释**:
    是否选择所有主机
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].create_time
    integer    **参数解释**：
    创建时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].update_time
    integer    **参数解释**：
    创建时间
    **取值范围**：
    最小值0，最大值9223372036854775807
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "auto_block": 0,
      "create_time": 1764733845223,
      "hash_type": "SHA-256",
      "host_num": 1,
      "is_all_host": true,
      "rule_id": "102046220483495006208",
      "rule_name": "rule_name1",
      "rule_status": 0,
      "rule_type": "black_hash",
      "update_time": 1764733845223
    }
  ],
  "total_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
