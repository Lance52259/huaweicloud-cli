# BatchDeleteBlackWhiteLists

批量删除黑白名单列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/black-white-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --list_ids.[N]
    required    array<string>    body    **参数解释**：
    黑白名单列表ID
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --list_type
    required    integer    body    **参数解释**：
    黑白名单列表类型
    **约束限制**：
    不涉及
    **取值范围**：
    4：黑名单
    5：白名单
    **默认取值**：
    不涉及
  --object_id
    required    string    body    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用查询防火墙实例接口获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW BatchDeleteBlackWhiteLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchDeleteBlackWhiteLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "list_ids": [
      {}
    ],
    "list_type": 1,
    "object_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW BatchDeleteBlackWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    **参数解释**：
    批量删除黑白名单列表id
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "1662d45b-8a39-4119-b905-c429ad038cf0"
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
