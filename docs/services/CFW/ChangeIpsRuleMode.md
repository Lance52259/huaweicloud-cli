# ChangeIpsRuleMode

改变IPS规则模式

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ips-rule/mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --ips_ids.[N]
    required    array<string>    body    ips的id列表，Ips规则id，为必填参数，可通过[获取ips规则列表](
    ListIpsRules.xml)查询获得，通过返回值中的data.records.ips_id（.表示各对象之间层级的区分）获得。
  --object_id
    required    string    body    防护对象id
  --status
    required    string    body    ips规则状态，包含观察：OBSERVE、拦截：ENABLE、禁用：CLOSE、恢复默认：DEFAULT、全局恢复默认：ALL_DEFAULT
```

## 请求示例

1. 执行 `hcloud CFW ChangeIpsRuleMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ChangeIpsRuleMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ips_ids": [
      {}
    ],
    "object_id": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CFW ChangeIpsRuleMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.error_code
    string    错误代码
  data.error_msg
    string    错误信息
  data.group_id
    string    分组id
  data.id
    string    防火墙ID
  data.ips_ids.[N]
    array<string>    ips的id列表
  data.result
    boolean    修改结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "group_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "ips_ids": [
      "340724"
    ],
    "result": true
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
