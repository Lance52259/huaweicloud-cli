# CreateRetryPolicy

创建重试应急策略

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Secmaster-Version
    required    string    header    服务版本，例如25.5.0
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action_type
    required    string    query    操作类型：create创建，retry重试
  --data_object.account_scope
    optional    string    body    账号范围
  --data_object.block_age.block_ageing
    optional    string    body    老化时间，毫秒级时间戳
  --data_object.block_age.is_block_ageing
    optional    boolean    body    是否阻断老化
  --data_object.block_target
    optional    string    body    策略对象
  --data_object.defense_policy_list.[N].defense_connection_id
    optional    string    body    操作连接ID
  --data_object.defense_policy_list.[N].defense_connection_name
    optional    string    body    操作连接名称
  --data_object.defense_policy_list.[N].defense_connection_region_id
    optional    string    body    防线策略归属区域ID
  --data_object.defense_policy_list.[N].defense_connection_region_name
    optional    string    body    防线策略归属区域名称
  --data_object.defense_policy_list.[N].defense_type
    optional    string    body    防线服务
  --data_object.defense_policy_list.[N].target_enterprise_id
    optional    string    body    企业项目ID
  --data_object.defense_policy_list.[N].target_enterprise_name
    optional    string    body    企业项目名称
  --data_object.defense_policy_list.[N].target_project_id
    optional    string    body    防线策略归属项目ID
  --data_object.defense_policy_list.[N].target_project_name
    optional    string    body    防线策略归属项目名称
  --data_object.description
    optional    string    body    描述信息
  --data_object.eps_scope
    optional    string    body    企业项目范围
  --data_object.labels
    optional    string    body    标签
  --data_object.policy_category
    optional    string    body    类型,WHITE/BLOCK,WHITE代表加白(将ip等对象加入白名单),BLOCK代表阻断(将ip等对象加入黑名单)
  --data_object.policy_direction
    optional    string    body    出入方向
  --data_object.policy_type.policy_type
    optional    string    body    阻断类型：User Name/Source Ip/Domain Name
  --data_object.region_id
    optional    string    body    区域ID
  --data_object.region_scope
    optional    string    body    region范围
  --data_object.retry_list.[N]
    optional    array<string>    body    重试策略ID
```

## 请求示例

1. 执行 `hcloud SecMaster CreateRetryPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateRetryPolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_object": {
      "account_scope": "value",
      "block_age": {
        "block_ageing": "value",
        "is_block_ageing": true
      },
      "block_target": "value",
      "defense_policy_list": [
        {
          "defense_connection_id": "value",
          "defense_connection_name": "value",
          "defense_connection_region_id": "value",
          "defense_connection_region_name": "value",
          "defense_type": "value",
          "target_enterprise_id": "value",
          "target_enterprise_name": "value",
          "target_project_id": "value",
          "target_project_name": "value"
        }
      ],
      "description": "value",
      "eps_scope": "value",
      "labels": "value",
      "policy_category": "value",
      "policy_direction": "value",
      "policy_type": {
        "policy_type": "value"
      },
      "region_id": "value",
      "region_scope": "value",
      "retry_list": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "action_type": "value"
  }
}
```

```bash
hcloud SecMaster CreateRetryPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    状态码
  data
    string    下发任务id
  message
    string    状态信息
  request_id
    string    请求id
  success
    boolean    请求状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": "b724da59-81db-4dc9-b059-d519869e9a41",
  "message": "",
  "request_id": "",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
