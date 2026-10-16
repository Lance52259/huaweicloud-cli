# UpdateScript

修改脚本内容

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/scripts/{{script_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --script_name
    required    string    path    -
  --content
    required    string    body    脚本内容。最大支持4M。
  --name
    required    string    body    脚本名称。
  --type
    required    string    body    脚本类型：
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
  --approvers.[N].approverName
    optional    string    body    审批人名称
  --configuration.{*}
    optional    object    body    脚本的配置项参数。当type参数值为DLISQL时，才支持此参数。当前支持的配置项列表请参考 conf参数说明。默认值为空。
  --connectionName
    optional    string    body    脚本关联的连接名称。当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、Shell、PRESTO、ClickHouseSQL、HetuEngineSQL、RDSSQL、ImpalaSQL、PYTHON、SparkPython其中之一时，这个参数是必选的。用户可以通过查询连接列表（待下线）接口获取当前系统中已经存在的连接。默认值为空。
  --database
    optional    string    body    脚本执行所在的数据库。当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、PRESTO、ClickHouseSQL、ImpalaSQL、HetuEngineSQL、RDSSQL其中之一时，才支持此参数。type为DLI SQL时，可以通过查看所有数据库接口获取数据库信息。type为其他类型的时候，必选。
  --description
    optional    string    body    脚本描述，长度不能超过255个字符
  --directory
    optional    string    body    脚本关联的目录。通过DataArts Studio管理控制台 > 数据开发，左侧列表选择“数据开发 > 脚本开发”。在脚本的目录树上，可以查看到当前已经创建的目录，默认在根目录/。
  --id
    optional    string    body    脚本ID
  --modifyTime
    optional    string    body    脚本最后修改时间
  --owner
    optional    string    body    责任人名称
  --queueName
    optional    string    body    脚本关联的DLI队列名称。当type参数值为DLI SQL时，才支持此参数。可以通过查询队列列表接口获取队列信息。默认值为空。
  --targetStatus
    optional    string    body    在开启审批开关后，需要填写该字段。表示创建脚本的目标状态，有三种状态：SAVED、SUBMITTED和PRODUCTION，分别表示脚本创建后是保存态，提交态，生产态:
    - 保存态表示脚本仅保存，无法调度运行，需要提交并审核通过后才能运行。
    - 提交态表示脚本保存后会自动提交，需要审核通过才能运行。
    - 生产态表示脚本跳过审批环节，创建后可以直接运行。注意：只有工作空间的管理员用户才能创建生产态的脚本。
  --version
    optional    integer    body    脚本最新提交版本
```

## 请求示例

1. 执行 `hcloud DGC UpdateScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC UpdateScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approvers": [
      {
        "approverName": "value"
      }
    ],
    "configuration": {
      "{*}": "value"
    },
    "connectionName": "value",
    "content": "value",
    "database": "value",
    "description": "value",
    "directory": "value",
    "id": "value",
    "modifyTime": "value",
    "name": "value",
    "owner": "value",
    "queueName": "value",
    "targetStatus": "value",
    "type": "value",
    "version": 1
  },
  "path": {
    "project_id": "value",
    "script_name": "value"
  }
}
```

```bash
hcloud DGC UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
