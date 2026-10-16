# ListFactoryScripts

此接口用来查询脚本列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数，范围[1,100]。
    默认值：10。
  --offset
    optional    integer    query    分页的起始页，默认值为0。取值范围大于等于0。
  --script_name
    optional    string    query    脚本名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryScripts --skeleton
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
    "script_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总的脚本个数
  scripts.[N].name
    string    脚本名称，只能包含五种字符：英文字母、数字、中文、中划线和点号，且长度小于等于128个字符。脚本名称不能重复。
  scripts.[N].type
    string    脚本类型
    - FlinkSQL: Flink SQL
    - DLISQL：DLI SQL
    - SparkSQL: MRS Spark SQL
    - HiveSQL: MRS Hive SQL
    - DWSSQL: DWS SQL
    - RDSSQL: RDS SQL
    - Shell: Shell 脚本
    - PYTHON：Python 脚本
    - PRESTO: MRS Presto SQL
    - ClickHouseSQL: MRS ClickHouse SQL
    - HetuEngineSQL: MRS HetuEngine SQL
    - ImpalaSQL: MRS Impala SQL
    - SparkPython: MRS Spark Python脚本
  scripts.[N].directory
    string    脚本所在目录路径
    通过DataArts Studio管理控制台 > 数据开发，左侧列表选择“数据开发 > 脚本开发”。在脚本的目录树上，可以查看到当前已经创建的目录，默认在根目录/。
  scripts.[N].id
    string    脚本id。
  scripts.[N].create_user
    string    脚本创建人
  scripts.[N].connection_name
    string    脚本关联的连接名称。当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、Shell、PRESTO、ClickHouseSQL、ImpalaSQL、HetuEngineSQL、RDSSQL其中之一时，这个参数是必选的。用户可以通过查询连接列表（待下线）接口获取当前系统中已经存在的连接。默认值为空。
  scripts.[N].database
    string    执行SQL语句所关联的数据库，当type参数值为DLISQL、SparkSQL、HiveSQL、DWSSQL、PRESTO、ClickHouseSQL、ImpalaSQL、HetuEngineSQL、RDSSQL其中之一时，才支持此参数。
    - type为DLISQL时，可以通过查看所有数据库接口获取数据库信息。
    - type为其他类型的时候，需要通过JDBC方式连上集群，查询数据库信息。默认值为空。
  scripts.[N].queue_name
    string    DLI资源队列名称，当type参数值为DLISQL时，才支持此参数。可以通过查询队列列表接口获取队列信息。默认值为空。
  scripts.[N].configuration
    object    用户定义适用于此作业的配置参数，当type参数值为DLISQL时存在。当前支持的配置项列表请参考DLI的conf参数说明。默认值为空。
  scripts.[N].description
    string    描述，长度不能超过255个字符。
  scripts.[N].owner
    string    责任人名称。
  scripts.[N].modify_time
    integer    脚本最后修改时间。
  scripts.[N].version
    integer    脚本最新提交版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scripts": [
    {
      "connection_name": "hive_test",
      "create_user": "test_user",
      "database": "default",
      "description": "",
      "directory": "/",
      "id": "ff8080819627db89019627ee57cb0007;",
      "modify_time": 1762156402586,
      "name": "hive_test_sql",
      "owner": "ei_dlf_l00341563",
      "type": "HiveSQL",
      "version": 4
    },
    {
      "connection_name": "hots_test_xie",
      "create_user": "test_user",
      "description": "",
      "directory": "/",
      "id": "ff8080819627db89019647ee57cb0007;",
      "modify_time": 1762853642305,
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
