# ListRaspPolicies

查询防护策略列表：查询创建的防护策略信息，包含防护策略名称、检测规则、关联服务器数量。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    region id
  --enterprise_project_id
    optional    string    query    企业项目ID，查询所有企业项目时填写：all_granted_eps
  --limit
    optional    integer    query    每页显示个数，默认10
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --os_type
    optional    string    query    操作系统类型，包含如下2种。
    - Linux
    - Windows
  --policy_name
    optional    string    query    策略名称
```

## 请求示例

1. 执行 `hcloud HSS ListRaspPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRaspPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_name": "value"
  }
}
```

```bash
hcloud HSS ListRaspPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].policy_id
    string    策略ID
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].os_type
    string    操作系统类型
  data_list.[N].host_num
    integer    关联服务器数
  data_list.[N].rule_name
    string    检测特性规则名称，中间以逗号隔开
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_num": 0,
      "os_type": "Windows",
      "policy_id": "f3eddd3f-****-4867-88d2-********",
      "policy_name": "test2",
      "rule_name": "CMDI,File********8,ExpressionInject"
    }
  ],
  "total_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
