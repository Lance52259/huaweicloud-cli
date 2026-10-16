# CreateStarRocksDataReplication

创建StarRocks数据同步。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --source_database
    required    string    body    源数据库。
  --source_instance_id
    required    string    body    TaurusDB实例ID。
  --target_database
    required    string    body    目标数据库。
    字符长度限制3~128位，仅支持英文大小写字母、数字以及下划线_。
  --task_name
    required    string    body    同步任务名。
    字符长度限制3~128位，仅支持英文大小写字母、数字以及下划线_。
  --source_node_id
    optional    string    body    TaurusDB只读节点ID。如为空，则取TaurusDB主节点ID
```

## 请求示例

1. 执行 `hcloud GaussDB CreateStarRocksDataReplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateStarRocksDataReplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source_database": "value",
    "source_instance_id": "value",
    "source_node_id": "value",
    "target_database": "value",
    "task_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateStarRocksDataReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建数据同步的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "123"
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
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
