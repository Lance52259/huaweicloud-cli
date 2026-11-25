# ListSecurityCheckPolicyGroupHosts

查询配置检测策略组关联的主机信息列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/security-checks/policy-groups/hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    query    **参数解释**
    策略组ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度1-128位
    **默认取值**
    不涉及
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListSecurityCheckPolicyGroupHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityCheckPolicyGroupHosts --skeleton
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
    "group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListSecurityCheckPolicyGroupHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    基线策略关联主机总数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].agent_id
    string    **参数解释**:
    agent id
    **取值范围**:
    字符长度1-64位，支持字母、数字、连字符、下划线，不能以特殊字符开头或结尾
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-128
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-128位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].agent_version
    string    **参数解释**：
    agent版本
    **取值范围**:
    字符长度1-64位
  data_list.[N].version
    string    **参数解释**：
    防护版本
    **取值范围**:
    字符长度1-256位
  data_list.[N].group_name
    string    **参数解释**：
    服务器组名称
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "e81815556e60f6e949f998f56173e07ed59e74bbf7a97e38da39561c6c7f3388",
      "agent_version": "3.2.31",
      "group_name": 1,
      "host_id": "00bd5209-d8df-43af-bf91-5c0cfc965a1a",
      "host_name": "bms-test",
      "private_ip": "192.168.53.242",
      "public_ip": "10.1.1.1",
      "version": "hss.version.enterprise"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
