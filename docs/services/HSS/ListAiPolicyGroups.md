# ListAiPolicyGroups

查询策略组列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/policy/groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    **参数解释**:
    策略组ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-20位
    **默认取值**:
    不涉及
  --group_name
    optional    string    query    **参数解释**：
    策略组名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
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
  --object_type
    optional    integer    query    **参数解释**:
    对象类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：云服务
    - 1：三方
    
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --protection_object
    optional    string    query    **参数解释**：
    防护对象
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListAiPolicyGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAiPolicyGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "object_type": 1,
    "offset": 1,
    "protection_object": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListAiPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].group_id
    string    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度1-20位
  data_list.[N].group_name
    string    **参数解释**:
    策略组名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].group_type
    integer    **参数解释**：
    策略组类型
    **取值范围**：
    - 0：Agent运行时防护-OfficeAce
    - 1：Agent行为轨迹检测-OfficeAce
    - 2：Agent角色限定
    - 3：Agent运行时防护-AgentArts
    - 4：Agent行为轨迹检测-AgentArts
    - 5：Agent运行时防护-OpenClaw
    - 6：Agent运行时防护-其他三方Claw
  data_list.[N].project_id
    string    项目ID
  data_list.[N].protection_object
    string    **参数解释**：
    防护对象
    **取值范围**：
    字符长度1-128位
  data_list.[N].object_type
    integer    **参数解释**:
    防护对象类型
    **取值范围**:
    - 0：云服务
    - 1：三方
  data_list.[N].object_num
    integer    **参数解释**:
    防护对象个数
    **取值范围**:
    取值0-100000
  data_list.[N].is_default
    boolean    **参数解释**:
    是否是默认策略
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].is_exclusive
    boolean    **参数解释**:
    是否是默认策略
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].enabled
    boolean    **参数解释**:
    是否启用
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].detail_is_used
    boolean    **参数解释**:
    是否启用
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].description
    string    **参数解释**:
    描述
    **取值范围**:
    字符长度0-256位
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
  data_list.[N].policy_list.[N].policy_id
    string    **参数解释**:
    策略ID
    **取值范围**:
    字符长度1-20位
  data_list.[N].policy_list.[N].policy_name
    string    **参数解释**:
    策略名称
    **取值范围**：
    - 0: 意图行为一致性检测
    - 1: 命令执行控制
    - 2: 文件访问控制
    - 3: 敏感信息检测
    - 4: 角色限定
  data_list.[N].policy_list.[N].enabled
    boolean    **参数解释**:
    是否启用
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].agent_id_list.[N]
    array<string>    智能体ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "create_time": 1778874953990,
      "description": "1111",
      "enabled": true,
      "group_id": "2058116443399700480",
      "group_name": "xxxx",
      "is_default": true,
      "object_num": 1,
      "object_type": 0,
      "policy_list": null,
      "project_id": "84b5266c14ae489fa6549827f032dc62",
      "protection_object": "OfficeClaw",
      "update_time": 1779604792737
    }
  ],
  "total_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
