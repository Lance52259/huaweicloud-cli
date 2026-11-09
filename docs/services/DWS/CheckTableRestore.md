# CheckTableRestore

该接口用于用户恢复表名检测。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/snapshots/{{snapshot_id}}/table-restore-check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    **参数解释**：
    快照ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --case_sensitive
    required    boolean    body    **参数解释**：
    名称是否区分大小写。
    **取值范围**：
    不涉及。
  --database
    required    string    body    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  --restore_table_list.[N].schema_name
    required    string    body    **参数解释**：
    Schema名称。
    **取值范围**：
    不涉及。
  --restore_table_list.[N].table_name
    required    string    body    **参数解释**：
    表名称。
    **取值范围**：
    不涉及。
  --target_table_list.[N].schema_name
    required    string    body    **参数解释**：
    Schema名称。
    **取值范围**：
    不涉及。
  --target_table_list.[N].table_name
    required    string    body    **参数解释**：
    表名称。
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CheckTableRestore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CheckTableRestore --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "case_sensitive": true,
    "database": "string",
    "restore_table_list": [
      {
        "schema_name": "string",
        "table_name": "string"
      }
    ],
    "target_table_list": [
      {
        "schema_name": "string",
        "table_name": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS CheckTableRestore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  check_table_name_result.database
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  check_table_name_result.restore_table_list.[N]
    array<string>    **参数解释**：
    恢复源表信息。
    **取值范围**：
    不涉及。
  check_table_name_result.target_table_list.[N]
    array<string>    **参数解释**：
    恢复目的表信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_table_name_result": {
    "database": "postgres",
    "restore_table_list": [
      "public"
    ],
    "target_table_list": [
      "public"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
