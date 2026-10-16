# CreateBack

创建手动备份。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --description
    required    string    body    **参数解释：**
    手动备份描述。
    **约束限制：**
    长度不超过256位，且不能包含>!<"&'=特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    手动备份名称。
    **约束限制：**
    长度为4~64位，必须以字母开头（A~Z或a~z），区分大小写，可以包含字母、数字（0~9）、中划线（-）或者下划线（_），不能包含其他特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --database_tables.[N].database_name
    optional    string    body    **参数解释：**
    数据库名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --database_tables.[N].table_names.[N]
    optional    array<string>    body    **参数解释：**
    数据表名称列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    - table_names为空的时候，表示库级别备份。
    - table_names非空的时候，表示表级别备份。
    
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CreateBack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateBack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_tables": [
      {
        "database_name": "value",
        "table_names": [
          {}
        ]
      }
    ],
    "description": "value",
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释：**
    任务ID。
    **取值范围：**
    不涉及。
  backup_id
    string    **参数解释：**
    备份ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_id": "646d88d0b03f4fd2ae944ae2a33bcb6ain06",
  "database_tables": [
    {
      "database_name": "databaseNameA",
      "table_names": [
        "table_A",
        "table_B"
      ]
    },
    {
      "database_name": "databaseNameB",
      "table_names": null
    }
  ],
  "job_id": "8061ceaf-b319-4315-9338-7f3de8e26f05"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
