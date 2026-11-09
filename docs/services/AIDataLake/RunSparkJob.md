# RunSparkJob

启动Spark作业，此接口为异步接口。支持Spark Jar作业、Python作业和SQL Script作业。调用该接口后，作业将提交到队列等待执行，返回作业ID后需通过查询作业状态接口确认作业是否成功启动。查询作业状态请参见[查询Spark作业的状态](ShowSparkJobState.xml)。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/spark-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Client-Token
    optional    string    header    **参数解释**：服务事务ID，用于链路追踪和防止重复提交。
    **约束限制**：不涉及。
    **取值范围**：采用UUID格式，长度为36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：端点名称，用于指定Spark作业执行环境。
    **约束限制**：不涉及。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --job_config
    required    string    body    **参数解释**：作业配置参数，用于指定Spark作业的类型和执行参数。根据作业类型自动选择对应的参数结构：spark_jar_job对应SparkJarParameter，spark_python_job对应SparkPyParameter，spark_sql_scripting_job对应SparkSqlScriptParameter。
    **约束限制**：不涉及。
  --job_config.main_python_file
    required    string    body    **参数解释**：主Python文件路径，用于指定Python Spark作业的主文件OBS路径。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符，格式为OBS路径，例如：“obs://bucket/pyspark/pySpark_udf_python.py”。
    **默认取值**：不涉及。
  --job_config.sql_scripting_file
    required    string    body    **参数解释**：SQL脚本文件路径，用于指定Spark Script SQL作业的脚本文件OBS路径。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符，格式为OBS路径，例如：“obs://bucket/sparksqlscript/script.sql”。
    **默认取值**：不涉及。
  --job_config.type
    required    string    body    -
  --name
    required    string    body    **参数解释**：Spark作业名称，用于标识作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --catalog_name
    optional    string    body    **参数解释**：Catalog名称，用于指定作业使用的数据目录。
    **约束限制**：不涉及。
    **取值范围**：长度不超过128个字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：Spark作业描述信息，用于说明作业用途。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --image.image_id
    optional    string    body    **参数解释**：镜像ID，用于指定Spark作业运行所需的镜像。
    **约束限制**：不涉及。
    **取值范围**：长度为2~64个字符。
    **默认取值**：不涉及。
  --image.image_version_id
    optional    string    body    **参数解释**：镜像版本，用于指定Spark作业运行所需的镜像版本。
    **约束限制**：不涉及。
    **取值范围**：长度为2~64个字符。
    **默认取值**：不涉及。
  --job_agency
    optional    string    body    **参数解释**：自定义委托名称，用于作业操作OBS对象、转储日志、访问DLI元数据等。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64个字符。
    **默认取值**：不涉及。
  --job_config.dependency_archives.[N]
    optional    array<string>    body    **参数解释**：依赖归档包列表，用于指定Spark作业依赖的归档包OBS路径。
    **约束限制**：依赖归档包数量不能超过100个。
  --job_config.dependency_archives.[N]
    optional    array<string>    body    **参数解释**：依赖归档包列表，用于指定Spark作业依赖的归档包OBS路径。
    **约束限制**：依赖归档包数量不能超过100个。
  --job_config.dependency_files.[N]
    optional    array<string>    body    **参数解释**：依赖文件列表，用于指定Spark作业依赖的文件OBS路径。
    **约束限制**：依赖文件数量不能超过100个。
  --job_config.dependency_files.[N]
    optional    array<string>    body    **参数解释**：依赖文件列表，用于指定Spark作业依赖的文件OBS路径。
    **约束限制**：依赖文件数量不能超过100个。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
    **约束限制**：依赖Jar包数量不能超过100个。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
    **约束限制**：依赖Jar包数量不能超过100个。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
    **约束限制**：依赖Jar包数量不能超过100个。
  --job_config.dependency_py_files.[N]
    optional    array<string>    body    **参数解释**：依赖Python文件列表，用于指定Spark作业依赖的Python包OBS路径。
    **约束限制**：依赖Python文件数量不能超过100个。
  --job_config.dependency_py_files.[N]
    optional    array<string>    body    **参数解释**：依赖Python文件列表，用于指定Spark作业依赖的Python包OBS路径。
    **约束限制**：依赖Python文件数量不能超过100个。
  --job_config.main_args.[N]
    optional    array<string>    body    **参数解释**：主类参数列表，用于传递给Spark Jar作业入口类的参数。多个参数之间空格分隔。
    **约束限制**：参数数量不能超过100个。
  --job_config.main_args.[N]
    optional    array<string>    body    **参数解释**：主类参数列表，用于传递给Python Spark作业的参数。多个参数之间空格分隔。
    **约束限制**：参数数量不能超过100个。
  --job_config.main_class
    optional    string    body    **参数解释**：主类名称，用于指定Spark Jar作业的入口类。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --job_config.main_jar
    optional    string    body    **参数解释**：主Jar包路径，用于指定Spark Jar作业主类所在Jar包的OBS路径。当作业类型为“spark_jar_job”时，此参数必填。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符，格式为OBS路径，例如：“obs://bucket_name/path/to/jar.jar”。
    **默认取值**：不涉及。
  --job_config.sql_scripting_parameters.[N].key
    optional    string    body    **参数解释**：占位符的键，用于标识SQL脚本中的参数名称。
    **取值范围**：长度为1~128个字符。
  --job_config.sql_scripting_parameters.[N].value
    optional    string    body    **参数解释**：占位符的值，用于传递给SQL脚本的实际参数值。不同类型的数据格式如下：
    - STRING：字符串，例如：“xxx”。
    - DECIMAL：定点数，例如：“12.1”。
    - INTEGER：整数，例如：“13”。
    - DATE：日期时间戳，例如：“1779188276372”。
    - TIMESTAMP：时间戳，例如：“1779188276372”。
    **取值范围**：长度为1~512个字符。
  --job_config.sql_scripting_parameters.[N].value_type
    optional    string    body    **参数解释**：占位符类型，用于标识占位符值的数据类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STRING：字符串类型。
      - DECIMAL：定点数类型。
      - INTEGER：整型类型。
      - DATE：日期类型。
      - TIMESTAMP：时间类型。
    **默认取值**：STRING。
  --job_config.sql_scripting_result_to_obs
    optional    boolean    body    **参数解释**：结果写入OBS标识，用于控制SQL脚本作业的执行结果是否写入OBS。
    **约束限制**：不涉及。
    **取值范围**：
    - true：结果写入OBS。
    - false：结果不写入OBS。
    **默认取值**：不涉及。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 spark_python_job。
    **取值范围**：不涉及。
    **默认取值**：spark_python_job。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 spark_sql_scripting_job。
    **取值范围**：不涉及。
    **默认取值**：spark_sql_scripting_job。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 spark_jar_job。
    **取值范围**：不涉及。
    **默认取值**：spark_jar_job。
  --labels.[N].key
    optional    string    body    **参数解释**：标签键，用于标识标签的唯一键名。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --labels.[N].value
    optional    string    body    **参数解释**：标签值，用于标识标签的具体值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --logging_config.driver_loggers_level_of_class.[N].logger_level
    optional    string    body    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  --logging_config.driver_loggers_level_of_class.[N].logger_level
    optional    string    body    **参数解释**：日志级别，用于控制该类的日志输出详细程度。
    **约束限制**：不涉及。
  --logging_config.driver_loggers_level_of_class.[N].logger_name
    optional    string    body    **参数解释**：日志类名称，用于指定需要配置日志级别的类名。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --logging_config.driver_root_logger_level
    optional    string    body    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  --logging_config.driver_root_logger_level
    optional    string    body    **参数解释**：Driver根日志级别，用于控制Driver输出的整体日志级别。
    **约束限制**：不涉及。
  --logging_config.executor_loggers_level_of_class.[N].logger_level
    optional    string    body    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  --logging_config.executor_loggers_level_of_class.[N].logger_level
    optional    string    body    **参数解释**：日志级别，用于控制该类的日志输出详细程度。
    **约束限制**：不涉及。
  --logging_config.executor_loggers_level_of_class.[N].logger_name
    optional    string    body    **参数解释**：日志类名称，用于指定需要配置日志级别的类名。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --logging_config.executor_root_logger_level
    optional    string    body    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  --logging_config.executor_root_logger_level
    optional    string    body    **参数解释**：Executor根日志级别，用于控制Executor输出的整体日志级别。
    **约束限制**：不涉及。
  --resource_config.driver_resource_spec
    optional    string    body    **参数解释**：Driver资源规格，用于配置Driver的CPU、内存、磁盘等资源。
    **约束限制**：不涉及。
  --resource_config.driver_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU核数，单位为毫核，用于指定作业运行所需的CPU资源。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000，最大值为48000。
    **默认取值**：1000。
  --resource_config.driver_resource_spec.disk
    optional    integer    body    **参数解释**：本地磁盘大小，用于指定Spark作业Driver和Executor的本地磁盘资源。
    **约束限制**：不涉及。
    **取值范围**：单位为GB，最小值为0，最大值为994。
    **默认取值**：不涉及。
  --resource_config.driver_resource_spec.memory
    optional    integer    body    **参数解释**：内存大小，单位为MB，用于指定作业运行所需的内存资源。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024，最大值为393216。
    **默认取值**：4096。
  --resource_config.executor_number
    optional    integer    body    **参数解释**：Executor数量，用于指定Spark作业的最大Executor个数。如果配置此参数，则表示启用动态资源分配，动态资源分配最小Executor数为1，初始Executor数为1，最大Executor数为配置值。
    **约束限制**：不涉及。
    **取值范围**：0~65535。
    **默认取值**：不涉及。
  --resource_config.executor_resource_spec
    optional    string    body    **参数解释**：Executor资源规格，用于配置Executor的CPU、内存、磁盘等资源。
    **约束限制**：不涉及。
  --resource_config.executor_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU核数，单位为毫核，用于指定作业运行所需的CPU资源。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000，最大值为48000。
    **默认取值**：1000。
  --resource_config.executor_resource_spec.disk
    optional    integer    body    **参数解释**：本地磁盘大小，用于指定Spark作业Driver和Executor的本地磁盘资源。
    **约束限制**：不涉及。
    **取值范围**：单位为GB，最小值为0，最大值为994。
    **默认取值**：不涉及。
  --resource_config.executor_resource_spec.memory
    optional    integer    body    **参数解释**：内存大小，单位为MB，用于指定作业运行所需的内存资源。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024，最大值为393216。
    **默认取值**：4096。
  --restore_strategy.max_retry
    optional    integer    body    **参数解释**：最大重试次数，用于控制作业失败后的自动重试次数。如果配置的值大于0，则自动开启失败重试；如果不配置或者配置为0，则不开启作业失败重试。
    **约束限制**：不涉及。
    **取值范围**：0~65535。
    **默认取值**：0。
  --restore_strategy.queued_timeout
    optional    integer    body    **参数解释**：排队超时时间，用于指定作业提交后等待运行的最长时间，单位为分钟。如果超过此时间作业仍未运行，则作业失败。
    **约束限制**：不涉及。
    **取值范围**：10~180。
    **默认取值**：180。
  --restore_strategy.retry_delay
    optional    integer    body    **参数解释**：重试间隔时间，用于指定作业失败重试机制中每次重试的时间间隔，单位为秒。
    **约束限制**：不涉及。
    **取值范围**：1~3600。
    **默认取值**：30。
  --restore_strategy.running_timeout
    optional    integer    body    **参数解释**：运行超时时间，用于指定作业运行的最大时长，单位为分钟。如果超过此时间作业还未运行结束，则作业会取消运行并标记为运行超时。
    **约束限制**：不涉及。
    **取值范围**：10~525600。
    **默认取值**：不涉及。
  --spark_config.{*}
    optional    string    body    **参数解释**：用户自定义Spark参数配置，用于优化Spark作业性能。
    **约束限制**：最多支持100个参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake RunSparkJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake RunSparkJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "catalog_name": "string",
    "description": "string",
    "endpoint_name": "string",
    "image": {
      "image_id": "string",
      "image_version_id": "string"
    },
    "job_agency": "string",
    "job_config": {
      "dependency_archives": [
        {}
      ],
      "dependency_files": [
        {}
      ],
      "dependency_jars": [
        {}
      ],
      "dependency_py_files": [
        {}
      ],
      "main_args": [
        {}
      ],
      "main_class": "string",
      "main_jar": "string",
      "main_python_file": "string",
      "sql_scripting_file": "string",
      "sql_scripting_parameters": [
        {
          "key": "string",
          "value": "string",
          "value_type": "STRING"
        }
      ],
      "sql_scripting_result_to_obs": true,
      "type": "string"
    },
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "logging_config": {
      "driver_loggers_level_of_class": [
        {
          "logger_level": {},
          "logger_name": "com.aaa.bbb.ccc"
        }
      ],
      "driver_root_logger_level": {},
      "executor_loggers_level_of_class": [
        {
          "logger_level": {},
          "logger_name": "com.aaa.bbb.ccc"
        }
      ],
      "executor_root_logger_level": {}
    },
    "name": "string",
    "resource_config": {
      "driver_resource_spec": {
        "cpu": 0,
        "disk": 0,
        "memory": 4096
      },
      "executor_number": 0,
      "executor_resource_spec": {
        "cpu": 0,
        "disk": 0,
        "memory": 4096
      }
    },
    "restore_strategy": {
      "max_retry": 0,
      "queued_timeout": 0,
      "retry_delay": 0,
      "running_timeout": 0
    },
    "spark_config": {
      "{*}": "value"
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake RunSparkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    **参数解释**：Spark作业ID，用于唯一标识本次启动的Spark作业。
    **取值范围**：只能由十六进制字符、中划线及下划线组成，长度为1~64个字符，例如：1ee7d9db-90ec-4b71-89b8-0de936dade77。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "1ee7d9db-90ec-4b71-89b8-0de936dade77"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter main_jar",
  "solution_msg": "Please check the input parameters according to the documentation(main_jar for jar job)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
