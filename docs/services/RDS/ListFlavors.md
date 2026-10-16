# ListFlavors

查询数据库规格。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/flavors/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --database_name
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：
    MySQL
    PostgreSQL
    SQLServer
  --is_serverless
    optional    string    query    是否查询serverless规格。取值范围如下，区分大小写：
    true：查询serverless规格
    false：查询非serverless规格
    默认值 false。
  --spec_code
    optional    string    query    规格编码
  --version_name
    optional    string    query    数据库版本号，获取方法请参见5.1查询数据库引擎的版本。（可输入小版本号）
```

## 请求示例

1. 执行 `hcloud RDS ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "is_serverless": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

```bash
hcloud RDS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "az_desc": {
        "az1": "可用区1",
        "az2": "可用区2"
      },
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "id": "2988b9cc-2aac-3a94-898c-14666702f129",
      "instance_mode": "ha",
      "ram": 2,
      "spec_code": "rds.mysql.c2.medium.ha",
      "vcpus": "1",
      "version_name": [
        "5.6",
        "5.7",
        "8.0"
      ]
    },
    {
      "az_desc": {
        "az1": "可用区1",
        "az2": "可用区2"
      },
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "id": "2988b9cc-2aac-3a94-898c-14666702f130",
      "instance_mode": "replica",
      "ram": 2,
      "spec_code": "rds.mysql.c2.medium.rr",
      "vcpus": "1",
      "version_name": [
        "5.6",
        "5.7",
        "8.0"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
