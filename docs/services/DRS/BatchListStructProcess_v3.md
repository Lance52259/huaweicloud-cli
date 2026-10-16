# BatchListStructProcess

根据任务ID批量查询灾备初始化进度，虚拟id不支持查询。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-struct-process`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N]
    required    array<string>    body    查询任务请求体
```

## 请求示例

1. 执行 `hcloud DRS BatchListStructProcess/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchListStructProcess/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchListStructProcess/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].job_id
    string    任务ID
  results.[N].error_code
    string    错误码
  results.[N].error_message
    string    错误信息
  results.[N].struct_process.create_time
    string    数据生成时间
  results.[N].struct_process.result.[N].type
    string    对象类型
    DATABASE：数据库
    SCHEMA：SCHEMA
    PACKAGE：package
    TABLE：数据表
    COLUMN：列
    VIEW：视图
    FUNCTION：函数
    PROCEDURE：存储过程
    ROUTINE：routine
    TRIGGER：触发器
    INDEX：索引
    TABLE_INDEX：普通索引，根据表汇聚
    TABLE_RENAME_OR_COPY：表重命名或复制
    TABLE_STRUCTURE：表结构
    EVENT：事件
    SYNONYM：同义词,sqlserver特有
    TYPE：自定义类型,sqlserver特有
    RULE：规则,sqlserver特有
    DEFAULT：缺省值,sqlserver特有
    PLAN_GUIDE：执行计划,sqlserver特有
    FILE_GROUP：文件组,sqlserver特有
    PARTITION_FUNCTION：分区函数,sqlserver特有
    SHARD_KEY：mongo特有
    VALIDATOR：mongo特有
    SEQUENCE：序列
    MATVIEW：物化视图
    PARTITION_SCHEME：分区方案,sqlserver特有
    ACCOUNT：账户
    EXTENSION：PG 特有的一些对象:插件
    AGGREGATE：PG 特有的一些对象:聚合函数
    MATERIALIZED_VIEW：PG 特有的一些对象:物化视图
    TEXT_SEARCH_DICTIONARY：PG 特有的一些对象:文本搜索字典
    CONVERSION：PG 特有的一些对象:类型转换
    DATA_TYPE：PG 特有的一些对象:数据类型
    TEXT_SEARCH_CONFIGURATION：PG 特有的一些对象:文本搜索配置
    STATISTICS_EXTENSION：PG 特有的一些对象:插件统计
    MEMBERSHIP：PG 特有的一些对象:用户成员关系
    EVENT_TRIGGER：PG 特有的一些对象:事件触发器
    COLLATION：PG 特有的一些对象:排序规则
    TEXT_SEARCH_PARSER：PG 特有的一些对象:文本搜索解析器
    PRIVILEGES：PG 特有的一些对象:权限
    FOREIGN_KEY：PG 特有的一些对象:外键
    ROLE：权限
  results.[N].struct_process.result.[N].status
    integer    状态
    1：正在对比中，2：对比完成
  results.[N].struct_process.result.[N].src_count
    integer    源对象数量
  results.[N].struct_process.result.[N].dst_count
    integer    目标对象数量
  results.[N].struct_process.result.[N].start_time
    integer    开始时间
  results.[N].struct_process.result.[N].end_time
    integer    结束时间
  results.[N].database_info
    object    灾备数据库信息。
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "struct_process": {
        "create_time": "1608429670521",
        "result": [
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "view"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table_structure"
          },
          {
            "dst_count": 1,
            "end_time": 1608097600000,
            "src_count": 1,
            "start_time": 1608097599000,
            "status": 2,
            "type": "database"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "function"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "procedure"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table_indexs"
          }
        ]
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
