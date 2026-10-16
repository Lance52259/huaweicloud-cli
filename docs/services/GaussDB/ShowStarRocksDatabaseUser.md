# ShowStarRocksDatabaseUser

查询StarRocks数据库账户。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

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
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --limit
    required    integer    query    查询记录数，不能为负数，最小值为1，最大值为100。
  --offset
    required    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --user_name
    optional    string    query    数据库账户。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowStarRocksDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowStarRocksDatabaseUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowStarRocksDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_details.[N].user_name
    string    数据库账户名。
  user_details.[N].data_bases.[N]
    array<string>    已授权数据库。
  user_details.[N].dml
    integer    DML授权。
    - 0：读写权限
    - 1：只读权限
    - 2：只读和设置权限
    - 3：读写和设置权限
  user_details.[N].ddl
    integer    DDL授权。
    - 0：无DDL权限
    - 1：有DDL权限
  total_count
    integer    数据库账户数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "user_details": [
    {
      "databases": [
        "*"
      ],
      "ddl": 0,
      "dml": 2,
      "user_name": "root"
    },
    {
      "databases": [
        "*"
      ],
      "ddl": 0,
      "dml": 2,
      "user_name": "user_test"
    }
  ]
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
