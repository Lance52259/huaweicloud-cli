# CreateRestoreTables

表级时间点恢复。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --restore_tables.[N].database
    required    string    body    数据库名称。
  --restore_tables.[N].tables.[N].new_name
    required    string    body    恢复后表名。
  --restore_tables.[N].tables.[N].old_name
    required    string    body    恢复前表名。
  --restore_time
    required    string    body    备份时间点，时间戳格式。
  --last_table_info
    optional    string    body    是否是最新库表。默认为false。
    - true：是最新库表。
    - false：是恢复时间点库表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateRestoreTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateRestoreTables --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "last_table_info": "value",
    "restore_tables": [
      {
        "database": "value",
        "tables": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ]
      }
    ],
    "restore_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "9c77973c-9332-4fbe-bb4d-b76760dbc9b2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
