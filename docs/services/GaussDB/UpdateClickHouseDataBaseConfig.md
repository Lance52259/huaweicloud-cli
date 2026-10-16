# UpdateClickHouseDataBaseConfig

修改数据同步。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/databases/replication/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
  --database
    required    string    body    数据库名。
  --source_instance_id
    required    string    body    源实例ID，严格匹配UUID规则。
  --value
    required    string    body    配置值。仅支持修改同步范围，不支持修改白名单或黑名单类型。
    
    例如：创建了白名单数据同步，调用本接口修改时，
    支持 "value"："{\"white_list\":\"test1,test2,test3\"}"
    不支持 "value"："{\"black_list\":\"test1,test2,test3\"}"
  --source_node_id
    optional    string    body    源实例节点ID。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateClickHouseDataBaseConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateClickHouseDataBaseConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": "value",
    "source_instance_id": "value",
    "source_node_id": "value",
    "value": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateClickHouseDataBaseConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3077fd46-2924-4513-ae07-82bac7886a9c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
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
