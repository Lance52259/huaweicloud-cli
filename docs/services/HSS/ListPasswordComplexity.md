# ListPasswordComplexity

查询口令复杂度策略检测报告。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/password-complexity`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --host_id
    optional    string    query    **参数解释**:
    主机id，不赋值时，查租户所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    0
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    0
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    0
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
  --result_type
    optional    string    query    **参数解释**:
    结果类型
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled : 未处理
    - ignored   : 已忽略
    
    **默认取值**:
    unhandled
```

## 请求示例

1. 执行 `hcloud HSS ListPasswordComplexity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPasswordComplexity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "result_type": "value"
  }
}
```

```bash
hcloud HSS ListPasswordComplexity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    记录总数
    **取值范围**:
    不涉及
  data_list.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    不涉及
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    不涉及
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP（私有IP），为兼容用户使用，不删除此字段
    **取值范围**:
    不涉及
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私有IP
    **取值范围**:
    不涉及
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    不涉及
  data_list.[N].min_length
    boolean    **参数解释**:
    口令最小长度的设置是否符合要求
    **取值范围**:
    - true：符合要求
    - false：不符合要求
  data_list.[N].uppercase_letter
    boolean    **参数解释**:
    大写字母的设置是否符合要求
    **取值范围**:
    - true：符合要求
    - false：不符合要求
  data_list.[N].lowercase_letter
    boolean    **参数解释**:
    小写字母的设置是否符合要求
    **取值范围**:
    - true：符合要求
    - false：不符合要求
  data_list.[N].number
    boolean    **参数解释**:
    数字的设置是否符合要求，符合为true，不符合为false
    **取值范围**:
    - true：符合要求
    - false：不符合要求
  data_list.[N].special_character
    boolean    **参数解释**:
    特殊字符的设置是否符合要求，符合为true，不符合为false
    **取值范围**:
    - true：符合要求
    - false：不符合要求
  data_list.[N].min_length_num
    integer    **参数解释**:
    复杂口令策略中定义的口令最小长度
    **取值范围**:
    8 - 26
  data_list.[N].min_uppercase_letter
    integer    **参数解释**:
    复杂口令策略中定义的最少包含的大写字母数
    **取值范围**:
    0 - 10
  data_list.[N].min_lowercase_letter
    integer    **参数解释**:
    复杂口令策略中定义的最少包含的小写字母数
    **取值范围**:
    0 - 10
  data_list.[N].min_number
    integer    **参数解释**:
    复杂口令策略中定义的最少包含的数字数
    **取值范围**:
    0 - 10
  data_list.[N].min_special_character
    integer    **参数解释**:
    复杂口令策略中定义的最少包含的特殊字母数
    **取值范围**:
    0 - 10
  data_list.[N].update_time
    integer    **参数解释**:
    最近扫描时间
    **取值范围**:
    不涉及
  data_list.[N].suggestion
    string    **参数解释**:
    修改建议
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_id": "76fa440a-5a08-43fa-ac11-d12183ab3a14",
      "host_ip": "192.168.0.59",
      "host_name": "ecs-6b96",
      "lowercase_letter": false,
      "min_length": true,
      "min_length_num": 8,
      "min_lowercase_letter": 1,
      "min_number": 1,
      "min_special_character": 1,
      "min_uppercase_letter": 1,
      "number": false,
      "private_ip": "192.168.0.8",
      "public_ip": "100.85.85.85",
      "special_character": false,
      "suggestion": "The password should contain at least 3 of the following character types: uppercase letters, lowercase letters, digits, and special characters. ",
      "update_time": 0,
      "uppercase_letter": false
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
