# BatchDeleteServiceSets

批量删除服务组

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service-sets/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object_id
    required    string    body    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，注意type为0的为互联网边界防护对象id，type为1的为VPC边界防护对象id。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --set_ids.[N]
    required    array<string>    body    **参数解释**：
    服务组ID，可以通过调用[获取服务组列表接口]获得，通过返回值中的data.records.set_id获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW BatchDeleteServiceSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchDeleteServiceSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "object_id": "value",
    "set_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW BatchDeleteServiceSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].name
    string    **参数解释**：
    服务组名称
    **取值范围**：
    不涉及
  data.[N].id
    string    **参数解释**：
    服务组ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "6d09fd06-cfb6-4c08-94b1-a7cfe3ef9413",
      "name": "test"
    },
    {
      "id": "9fb75958-aab1-48b6-a281-d029345cc9a4",
      "name": "test2"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
