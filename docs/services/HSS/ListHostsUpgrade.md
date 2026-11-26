# ListHostsUpgrade

获取主机的升级状态，支持按主机ID列表批量查询Agent 1.0到2.0的升级状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/upgrade/agent-upgrade`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list
    required    array<string>    query    **参数解释**:
    主机ID列表，用于指定需要查询升级状态的主机。
    **约束限制**:
    必填
    **取值范围**:
    1-50个主机ID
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

执行 `hcloud HSS ListHostsUpgrade --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostsUpgrade --skeleton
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
    "host_id_list": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListHostsUpgrade --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2097152
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度0-128位
  data_list.[N].upgrade_status
    string    **参数解释**:
    升级状态
    **取值范围**:
    - not_upgrade：未升级，默认状态，客户还没有给这台机器下发过升级
    - upgrading：正在升级到2.0中
    - upgrade_failed：升级到2.0失败
    - upgrade_succeed：已经成功升级到2.0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_id": "1640b7f9-7ac9-44a3-b265-b96ed88e61fe",
      "upgrade_status": "upgrade_succeed"
    },
    {
      "host_id": "2640b7f9-7ac9-44a3-b265-b96ed88e61fe",
      "upgrade_status": "upgrading"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
