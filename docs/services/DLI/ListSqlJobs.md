# ListSqlJobs

该API用于查询当前工程下面的所有作业的信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --current-page
    optional    integer    query    参数解释:  当前页码，默认为第一页 示例: 55
    约束限制:  无
    取值范围: 大于1的整数
    默认取值: 1
  --db_name
    optional    string    query    参数解释:  数据库名称 示例: UQuery
    约束限制:  长度小于等于16
    取值范围: 无
    默认取值: 无
  --end
    optional    integer    query    参数解释:  用于查询开始时间在该时间点之前的作业。时间格式为unix时间戳，单位：毫秒 示例: 156789546456
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --engine-type
    optional    string    query    参数解释:  引擎类型。支持配置spark引擎或hetuEngine引擎 示例: spark
    约束限制:  无
    取值范围: spark、hetuEngine
    默认取值: 无
  --job-id
    optional    string    query    参数解释:  作业id 示例: bac76d9b-2891-4c50-a920-b98d8634fd0f
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --job-status
    optional    string    query    参数解释:  指定查询的作业状态 示例: FINISHED
    约束限制:  长度小于等于16
    取值范围: LAUNCHING RUNNING FAILED CANCELLED COMPUTED SUSPENDED ACTIVE DELETED CREATING FINISHED SCALING
    默认取值: 无
  --job-type
    optional    string    query    参数解释:  指定查询的作业类型，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE，若要查询所有类型的作业，则传入ALL。 示例: QUERY
    约束限制:  无
    取值范围: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    默认取值: 无
  --job_types
    optional    array<string>    query    参数解释:  指定查询的作业类型列表，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE，若要查询所有类型的作业，则传入ALL。 示例: QUERY
    约束限制:  无
    取值范围: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    默认取值: 无
  --order
    optional    string    query    参数解释:  指定作业排序方式 示例: duration_desc
    约束限制:  无
    取值范围: start_time_desc（作业提交时间降序） start_time_asc（作业提交时间升序） duration_desc（作业运行时长降序） duration_asc（作业运行时长升序）
    默认取值: start_time_desc
  --owner
    optional    string    query    参数解释:  提交作业的用户名称 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --page-size
    optional    integer    query    参数解释:  每页显示的最大作业个数 示例: 5
    约束限制:  无
    取值范围: [1, 100]
    默认取值: 50
  --queue_name
    optional    string    query    参数解释:  指定queue_name作为作业过滤条件，查询在指定queue上运行的作业 示例: q1
    约束限制:  匹配正则表达式^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$且长度在[1, 128]范围内的字符串
    取值范围: 无
    默认取值: 无
  --sql_pattern
    optional    string    query    参数解释:  指定sql片段作为作业过滤条件，不区分大小写 示例: .*?
    约束限制:  长度在[0, 1024]范围内的字符串
    取值范围: 无
    默认取值: 无
  --start
    optional    integer    query    参数解释:  用于查询开始时间在该时间点之后的作业。时间格式为unix时间戳，单位：毫秒 示例: 156456784655
    约束限制:  无
    取值范围: 大于等于1的整数
    默认取值: 无
  --table_name
    optional    string    query    参数解释:  记录其操作的表名称。类型为Import和Export作业才有“table_name”属性 示例: CS_JOB
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --tags
    optional    string    query    参数解释:  指定作业标签作为过滤条件，支持多标签过滤。格式为“key=value”，如：GET /v1.0/{project_id}/jobs?tags=k1%3Dv1，“=”需要转义为“%3D”，“k1”为标签键，“v1”为标签值 示例: key=value
    约束限制:  格式为“key=value”的字符串
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListSqlJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListSqlJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "current-page": 1,
    "db_name": "value",
    "end": 1,
    "engine-type": "value",
    "job-id": "value",
    "job-status": "value",
    "job-type": "value",
    "job_types": [
      "value1"
    ],
    "order": "value",
    "owner": "value",
    "page-size": 1,
    "queue_name": "value",
    "sql_pattern": "value",
    "start": 1,
    "table_name": "value",
    "tags": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListSqlJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    参数解释:  请求发送是否成功。“true”表示请求发送成功 示例: true
    约束限制:  无
    取值范围: true, false
    默认取值: 无
  job_count
    integer    参数解释:  作业总个数 示例: 7
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].bad_row_count
    integer    Insert作业执行过程中扫描到的错误记录数 示例: 666
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].cpu_cost
    string    作业的CPU累计使用量 示例: 15376
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].database_name
    string    记录其操作的表所在的数据库名称。类型为Import和Export作业才有“database_name”属性 示例: db2
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].detail
    string    SQL查询的相关列信息的Json字符串 示例: {\"type\":\"struct\",\"fields\":[{\"name\":\"name\",\"type\":\"string\",\"nullable\":true,\"metadata\":{}},{\"name\":\"age\",\"type\":\"integer\",\"nullable\":true,\"metadata\":{}}]}
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  jobs.[N].duration
    integer    作业运行时长，单位毫秒 示例: 30000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].end_time
    integer    作业结束的时间。是单位为“毫秒”的时间戳 示例: 1502349803729
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].engine_type
    string    引擎类型 示例: spark
    约束限制:  无
    取值范围: spark, hetuEngine
    默认取值: 无
  jobs.[N].execution_details_path
    string    作业执行计划的存储路径。
  jobs.[N].input_row_count
    integer    Insert作业执行过程中扫描的记录条数 示例: 66
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].input_size
    integer    作业执行过程中扫描文件的大小 示例: 5
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].job_id
    string    参数解释:  作业ID 示例: 6d2146a0-c2d5-41bd-8ca0-ca9694ada992
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].job_type
    string    参数解释:  指定查询的作业类型，包含DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE，若要查询所有类型的作业，则传入ALL。 示例: QUERY
    约束限制:  无
    取值范围: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    默认取值: 无
  jobs.[N].message
    string    系统提示信息 示例: Navicat Data Modeler enables you to build high-quality conceptual, logical and physical data models for a wide variety of audiences. Navicat 15 has added support for the system-wide dark mode. Creativity is intelligence having fun. The On Startup feature allows you to control what tabs appear when you launch Navicat. In the Objects tab, you can use the List List, Detail Detail and ER Diagram ER Diagram buttons to change the object view. If your Internet Service Provider (ISP) does not provide direct access to its server, Secure Tunneling Protocol (SSH) / HTTP is another solution. A man’s best friends are his ten fingers. Export Wizard allows you to export data from tables, collections, views, or query results to any available formats. Navicat 15 has added support for the system-wide dark mode. Secure Sockets Layer(SSL) is a protocol for transmitting private documents via the Internet. A man’s best friends are his ten fingers. Navicat Monitor is a safe, simple and agentless remote server monitoring tool that is packed with powerful features to make your monitoring effective as possible. The past has no power over the present moment. Such sessions are also susceptible to session hijacking, where a malicious user takes over your session once you have authenticated. A man is not old until regrets take the place of dreams. Secure SHell (SSH) is a program to log in into another computer over a network, execute commands on a remote server, and move files from one machine to another. Secure SHell (SSH) is a program to log in into another computer over a network, execute commands on a remote server, and move files from one machine to another. Champions keep playing until they get it right. All journeys have secret destinations of which the traveler is unaware. Flexible settings enable you to set up a custom key for comparison and synchronization. Navicat authorizes you to make connection to remote servers running on different platforms (i.e. Windows, macOS, Linux and UNIX), and supports PAM and GSSAPI authentication. To successfully establish a new connection to local/remote server - no matter via SSL, SSH or HTTP, set the database login information in the General tab. It can also manage cloud databases such as Amazon Redshift, Amazon RDS, Alibaba Cloud. Features in Navicat are sophisticated enough to provide professional developers for all their specific needs, yet easy to learn for users who are new to database server. After logged in the Navicat Cloud feature, the Navigation pane will be divided into Navicat Cloud and My Connections sections.
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].output_byte
    string    作业的输出字节数 示例: 35
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].owner
    string    提交作业的用户 示例: tenant1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].queue_name
    string    作业提交的对列 示例: ci_sql
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].result_count
    integer    当前作业返回的结果总条数或insert作业插入的总条数 示例: 55
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].result_format
    string    作业结果的存储格式，当前只支持csv
  jobs.[N].result_path
    string    作业结果的存储路径。
  jobs.[N].start_time
    integer    作业开始的时间。是单位为“毫秒”的时间戳 示例: 1502349803729
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  jobs.[N].statement
    string    作业执行的SQL语句 示例: select * from t_json_002
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].status
    string    此作业的当前状态 示例: CANCELLED
    约束限制:  无
    取值范围: LAUNCHING（提交中） RUNNING（运行中） FINISHED（完成） FAILED（失败） CANCELLED（取消）
    默认取值: 无
  jobs.[N].table_name
    string    记录其操作的表名称。类型为Import和Export作业才有“table_name”属性 示例: t2
    约束限制:  无
    取值范围: 无
    默认取值: 无
  jobs.[N].tags.[N].key
    string    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  jobs.[N].tags.[N].value
    string    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
  jobs.[N].with_column_header
    boolean    Import类型的作业，记录其导入的数据是否包括列名 示例: true
    约束限制:  无
    取值范围: true, false
    默认取值: 无
  message
    string    参数解释:  系统提示信息，执行成功时，信息可能为空 示例: import data to table t2 started
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_count": 7,
  "jobs": [
    {
      "bad_row_count": 666,
      "cpu_cost": "15376",
      "database_name": "db2",
      "detail": "{\\\"type\\\":\\\"struct\\\",\\\"fields\\\":[{\\\"name\\\":\\\"name\\\",\\\"type\\\":\\\"string\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}},{\\\"name\\\":\\\"age\\\",\\\"type\\\":\\\"integer\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}}]}",
      "duration": 30000,
      "end_time": 1502349803729,
      "engine_type": "spark",
      "execution_details_path": "obs://bucketName/jobs/execution_details/xxx/2023/11/10/xxx",
      "input_row_count": 66,
      "input_size": 5,
      "job_id": "6d2146a0-c2d5-41bd-8ca0-ca9694ada992",
      "job_type": "QUERY",
      "message": "Navicat Data Modeler enables you to build high-quality conceptual, logical and physical data models for a wide variety of audiences. Navicat 15 has added support for the system-wide dark mode. Creativity is intelligence having fun. The On Startup feature allows you to control what tabs appear when you launch Navicat. In the Objects tab, you can use the List List, Detail Detail and ER Diagram ER Diagram buttons to change the object view. If your Internet Service Provider (ISP) does not provide direct access to its server, Secure Tunneling Protocol (SSH) / HTTP is another solution. A man’s best friends are his ten fingers. Export Wizard allows you to export data from tables, collections, views, or query results to any available formats. Navicat 15 has added support for the system-wide dark mode. Secure Sockets Layer(SSL) is a protocol for transmitting private documents via the Internet. A man’s best friends are his ten fingers. Navicat Monitor is a safe, simple and agentless remote server monitoring tool that is packed with powerful features to make your monitoring effective as possible. The past has no power over the present moment. Such sessions are also susceptible to session hijacking, where a malicious user takes over your session once you have authenticated. A man is not old until regrets take the place of dreams. Secure SHell (SSH) is a program to log in into another computer over a network, execute commands on a remote server, and move files from one machine to another. Secure SHell (SSH) is a program to log in into another computer over a network, execute commands on a remote server, and move files from one machine to another. Champions keep playing until they get it right. All journeys have secret destinations of which the traveler is unaware. Flexible settings enable you to set up a custom key for comparison and synchronization. Navicat authorizes you to make connection to remote servers running on different platforms (i.e. Windows, macOS, Linux and UNIX), and supports PAM and GSSAPI authentication. To successfully establish a new connection to local/remote server - no matter via SSL, SSH or HTTP, set the database login information in the General tab. It can also manage cloud databases such as Amazon Redshift, Amazon RDS, Alibaba Cloud. Features in Navicat are sophisticated enough to provide professional developers for all their specific needs, yet easy to learn for users who are new to database server. After logged in the Navicat Cloud feature, the Navigation pane will be divided into Navicat Cloud and My Connections sections.",
      "output_byte": "35",
      "owner": "tenant1",
      "queue_name": "ci_sql",
      "result_count": 55,
      "result_format": "csv",
      "result_path": "obs://bucketName/jobs/result/xxx/2023/11/10/xxx",
      "start_time": 1502349803729,
      "statement": "select * from t_json_002",
      "status": "CANCELLED",
      "table_name": "t2",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "with_column_header": true
    }
  ],
  "message": "import data to table t2 started"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
