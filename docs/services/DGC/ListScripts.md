# ListScripts

查询脚本列表

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --limit
    optional    integer    query    分页参数:每页限定数量
  --offset
    optional    integer    query    分页参数：页数
  --scriptName
    optional    string    query    脚本名称
```

## 请求示例

1. 执行 `hcloud DGC ListScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ListScripts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "scriptName": "value"
  }
}
```

```bash
hcloud DGC ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    -
  scripts.[N].name
    string    脚本名称。
  scripts.[N].id
    string    脚本ID
  scripts.[N].type
    string    脚本类型：
    - FlinkSQL
    - DLISQL
    - SparkSQL
    - HiveSQL
    - DWSSQL
    - RDSSQL
    - Shell
    - PRESTO
    - ClickHouseSQL
    - HetuEngineSQL
    - PYTHON
    - ImpalaSQL
    - SparkPython
  scripts.[N].directory
    string    脚本关联的目录。通过DataArts Studio管理控制台 > 数据开发，左侧列表选择“数据开发 > 脚本开发”。在脚本的目录树上，可以查看到当前已经创建的目录，默认在根目录/。
  scripts.[N].content
    string    脚本内容。最大支持4M。
  scripts.[N].connectionName
    string    脚本关联的连接名称。当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、Shell、PRESTO、ClickHouseSQL、HetuEngineSQL、RDSSQL、ImpalaSQL、PYTHON、SparkPython其中之一时，这个参数是必选的。用户可以通过查询连接列表（待下线）接口获取当前系统中已经存在的连接。默认值为空。
  scripts.[N].database
    string    脚本执行所在的数据库。当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、PRESTO、ClickHouseSQL、ImpalaSQL、HetuEngineSQL、RDSSQL其中之一时，才支持此参数。type为DLI SQL时，可以通过查看所有数据库接口获取数据库信息。type为其他类型的时候，必选。
  scripts.[N].queueName
    string    脚本关联的DLI队列名称。当type参数值为DLI SQL时，才支持此参数。可以通过查询队列列表接口获取队列信息。默认值为空。
  scripts.[N].configuration.{*}
    object    脚本的配置项参数。当type参数值为DLISQL时，才支持此参数。当前支持的配置项列表请参考 conf参数说明。默认值为空。
  scripts.[N].description
    string    脚本描述，长度不能超过255个字符
  scripts.[N].owner
    string    责任人名称
  scripts.[N].modifyTime
        脚本最后修改时间
  scripts.[N].version
    integer    脚本最新提交版本
  scripts.[N].targetStatus
    string    在开启审批开关后，需要填写该字段。表示创建脚本的目标状态，有三种状态：SAVED、SUBMITTED和PRODUCTION，分别表示脚本创建后是保存态，提交态，生产态:
    - 保存态表示脚本仅保存，无法调度运行，需要提交并审核通过后才能运行。
    - 提交态表示脚本保存后会自动提交，需要审核通过才能运行。
    - 生产态表示脚本跳过审批环节，创建后可以直接运行。注意：只有工作空间的管理员用户才能创建生产态的脚本。
  scripts.[N].approvers.[N].approverName
    string    审批人名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scripts": [
    {
      "configuration": {},
      "connection_name": "dli_test",
      "content": "SELECT 1;",
      "create_user": "test_user",
      "database": "default",
      "description": "",
      "directory": "/",
      "modifyTime": 1762853642305,
      "name": "dli_test_sql",
      "owner": "ei_dlf_l00341563",
      "type": "DLISQL",
      "version": 4
    },
    {
      "connection_name": "hots_test_xie",
      "content": "echo \"hello world!\";",
      "create_user": "test_user",
      "description": "",
      "directory": "/",
      "modifyTime": 1762853642406,
      "name": "test_shell",
      "owner": "ei_dlf_l00341563",
      "type": "Shell",
      "version": 7
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
